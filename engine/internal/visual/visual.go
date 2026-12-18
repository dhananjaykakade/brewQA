// Package visual compares fixed-size Chromium screenshots without retaining
// raw protocol bytes, metadata or a copy of the operator's baseline.
package visual

// A screenshot comparison asks whether the page still looks like a reviewed earlier picture. It
// counts changed pixels at the same size and location.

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
	// Width sets the reference image width in pixels.
	Width = 1280
	// Height sets the reference image height in pixels.
	Height = 900
	// MaxBytes bounds the size of a PNG file before decoding.
	MaxBytes = 5 << 20
	// MaxTolerance limits an approved difference to one tenth of the picture.
	MaxTolerance = Width * Height / 10
)

var (
	// digest recognizes the fingerprint of the approved reference image.
	digest = regexp.MustCompile(`^[0-9a-f]{64}$`)
	// run recognizes the ID of the earlier run that supplied the image.
	run = regexp.MustCompile(`^[0-9a-f]{32}$`)
	// ErrInvalid indicates a picture or comparison that cannot be safely interpreted.
	ErrInvalid = errors.New("SCREENSHOT_INVALID")
)

// Spec chooses between taking a picture and comparing one to an earlier run, with a specific
// allowance for changed pixels.
type Spec struct {
	// Mode chooses capture for a new picture or compare to check an earlier one.
	Mode string `json:"mode"`
	// BaselineRun points to the saved run containing the approved reference picture.
	BaselineRun string `json:"baselineRun,omitempty"`
	// SHA256 identifies the exact reference image so a different file is rejected.
	SHA256 string `json:"sha256,omitempty"`
	// MaxChangedPixels sets the allowed difference. Zero requires an exact match.
	MaxChangedPixels *int `json:"maxChangedPixels,omitempty"`
}

// Valid requires an identified reference picture and a limit for comparisons. A simple capture
// cannot carry a comparison limit.
func (s Spec) Valid() bool {
	switch s.Mode {
	case "capture":
		return s.BaselineRun == "" && s.SHA256 == "" && s.MaxChangedPixels == nil
	case "compare":
		return run.MatchString(s.BaselineRun) && digest.MatchString(s.SHA256) && s.MaxChangedPixels != nil && *s.MaxChangedPixels >= 0 && *s.MaxChangedPixels <= MaxTolerance
	}
	return false
}

// Issue groups repeated page findings by code, such as three instances of one labeling problem.
type Issue struct {
	// Code identifies a known problem such as UNLABELED_FIELD.
	Code string `json:"code"`
	// Count shows how many times the problem appeared in this check.
	Count int `json:"count"`
}

// Result records fingerprints of the saved images and, for comparisons, the number of changed
// pixels and the permitted limit.
type Result struct {
	// SHA256 identifies the new picture saved with this result.
	SHA256 string `json:"sha256"`
	// DiffSHA256 identifies the difference map produced when pixels change.
	DiffSHA256 string `json:"diffSha256,omitempty"`
	// ChangedPixels counts points that differ. A value of zero means an identical picture.
	ChangedPixels *int `json:"changedPixels,omitempty"`
	// MaxChangedPixels records the threshold approved for this comparison.
	MaxChangedPixels *int `json:"maxChangedPixels,omitempty"`
}

// Mismatch reports a change only above the limit. If one pixel is allowed, the second changed
// pixel causes a failure.
func (r Result) Mismatch() bool {
	return r.ChangedPixels != nil && r.MaxChangedPixels != nil && *r.ChangedPixels > *r.MaxChangedPixels
}

// Digest makes a SHA-256 fingerprint of the image bytes so a replaced file can be detected
// later.
func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Decode checks for a bounded, opaque 1280 by 900 PNG. A different size cannot be compared
// point for point.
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

// encode writes just the image pixels to a new PNG so extra data attached to the input is left
// out.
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
//
// For example, two changes produce a map with two highlighted points. Identical images need no
// difference map.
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
