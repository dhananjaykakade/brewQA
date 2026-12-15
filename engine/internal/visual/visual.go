// Package visual compares fixed-size Chromium screenshots without retaining
// raw protocol bytes, metadata or a copy of the operator's baseline.
package visual

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"regexp"
)

const (
	Width        = 1280
	Height       = 900
	MaxBytes     = 5 << 20
	MaxTolerance = Width * Height / 10
)

var (
	digest     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	run        = regexp.MustCompile(`^[0-9a-f]{32}$`)
	ErrInvalid = errors.New("SCREENSHOT_INVALID")
)

type Spec struct {
	Mode             string `json:"mode"`
	BaselineRun      string `json:"baselineRun,omitempty"`
	SHA256           string `json:"sha256,omitempty"`
	MaxChangedPixels *int   `json:"maxChangedPixels,omitempty"`
}

func (s Spec) Valid() bool {
	switch s.Mode {
	case "capture":
		return s.BaselineRun == "" && s.SHA256 == "" && s.MaxChangedPixels == nil
	case "compare":
		return run.MatchString(s.BaselineRun) && digest.MatchString(s.SHA256) && s.MaxChangedPixels != nil && *s.MaxChangedPixels >= 0 && *s.MaxChangedPixels <= MaxTolerance
	}
	return false
}

type Issue struct {
	Code  string `json:"code"`
	Count int    `json:"count"`
}

type Result struct {
	SHA256           string `json:"sha256"`
	DiffSHA256       string `json:"diffSha256,omitempty"`
	ChangedPixels    *int   `json:"changedPixels,omitempty"`
	MaxChangedPixels *int   `json:"maxChangedPixels,omitempty"`
}

func (r Result) Mismatch() bool {
	return r.ChangedPixels != nil && r.MaxChangedPixels != nil && *r.ChangedPixels > *r.MaxChangedPixels
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Validate dimensions before decoding any untrusted pixels. Only opaque
// captures are supported so hidden RGB under alpha cannot affect the oracle.
func Decode(raw []byte) (*image.RGBA, error) {
	if len(raw) > MaxBytes {
		return nil, ErrInvalid
	}
	config, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || config.Width != Width || config.Height != Height {
		return nil, ErrInvalid
	}
	src, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, ErrInvalid
	}
	dst := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(dst, dst.Bounds(), src, image.Point{}, draw.Src)
	if !dst.Opaque() {
		return nil, ErrInvalid
	}
	return dst, nil
}

func encode(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buf, img); err != nil || buf.Len() > MaxBytes {
		return nil, ErrInvalid
	}
	return buf.Bytes(), nil
}

// Render returns the stripped PNG and an optional two-color map. A changed
// pixel counts exactly once, regardless of how many channels changed.
func Render(ctx context.Context, raw []byte, baseline *image.RGBA, spec Spec) (Result, []byte, []byte, error) {
	if !spec.Valid() || (baseline != nil) != (spec.Mode == "compare") {
		return Result{}, nil, nil, ErrInvalid
	}
	if ctx.Err() != nil {
		return Result{}, nil, nil, ctx.Err()
	}
	current, err := Decode(raw)
	if err != nil {
		return Result{}, nil, nil, err
	}
	clean, err := encode(current)
	if err != nil {
		return Result{}, nil, nil, err
	}
	meta := Result{SHA256: Digest(clean)}
	if baseline == nil {
		return meta, clean, nil, ctx.Err()
	}
	if baseline.Bounds() != current.Bounds() {
		return Result{}, nil, nil, ErrInvalid
	}
	mask := image.NewPaletted(current.Bounds(), color.Palette{color.RGBA{27, 31, 41, 255}, color.RGBA{255, 96, 90, 255}})
	changed := 0
	for y := range Height {
		if ctx.Err() != nil {
			return Result{}, nil, nil, ctx.Err()
		}
		for x := range Width {
			if baseline.RGBAAt(x, y) != current.RGBAAt(x, y) {
				changed++
				mask.SetColorIndex(x, y, 1)
			}
		}
	}
	meta.ChangedPixels = &changed
	meta.MaxChangedPixels = spec.MaxChangedPixels
	if changed == 0 {
		return meta, clean, nil, nil
	}
	diff, err := encode(mask)
	if err != nil {
		return Result{}, nil, nil, err
	}
	meta.DiffSHA256 = Digest(diff)
	return meta, clean, diff, ctx.Err()
}
