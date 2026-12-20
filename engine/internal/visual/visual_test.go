package visual

// The picture in this test is made in memory, so the exact number of changes is known without
// using a real customer screenshot.

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"strings"
	"testing"
)

// TestPixelOracle changes zero, one and then two pixels with a limit of one. Only the final
// case should fail the comparison.
func TestPixelOracle(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	raw, err := encode(img)
	if err != nil {
		t.Fatal(err)
	}
	shot, clean, diff, err := Render(t.Context(), append(raw, []byte("private-input")...), nil, Spec{Mode: "capture"})
	if err != nil || shot.SHA256 != Digest(clean) || diff != nil || bytes.Contains(clean, []byte("private-input")) {
		t.Fatal(shot, err)
	}
	baseline, err := Decode(clean)
	if err != nil {
		t.Fatal(err)
	}
	limit := 1
	spec := Spec{Mode: "compare", BaselineRun: strings.Repeat("a", 32), SHA256: shot.SHA256, MaxChangedPixels: &limit}
	for count := 0; count < 3; count++ {
		if count > 0 {
			img.SetRGBA(count-1, 0, color.RGBA{254, 254, 254, 255})
		}
		data, err := encode(img)
		if err != nil {
			t.Fatal(err)
		}
		result, _, mask, err := Render(t.Context(), data, baseline, spec)
		if err != nil || *result.ChangedPixels != count || result.Mismatch() != (count > limit) || (mask == nil) != (count == 0) {
			t.Fatal(result, err)
		}
		if count > 0 {
			decoded, err := png.Decode(bytes.NewReader(mask))
			if err != nil || Digest(mask) != result.DiffSHA256 || decoded.At(0, 0) == decoded.At(5, 0) {
				t.Fatal("invalid diff", err)
			}
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, _, err := Render(ctx, raw, baseline, spec); err != context.Canceled {
		t.Fatal(err)
	}
	for _, n := range []int{-1, MaxTolerance + 1} {
		spec.MaxChangedPixels = &n
		if spec.Valid() {
			t.Fatal(n)
		}
	}
	small, err := encode(image.NewRGBA(image.Rect(0, 0, 1, 1)))
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range [][]byte{small, raw[:50], nil, make([]byte, MaxBytes+1)} {
		if _, err := Decode(input); err == nil {
			t.Fatal("unsafe PNG accepted")
		}
	}
}
