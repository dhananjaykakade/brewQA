package evidence

// Treat every previous screenshot as input that must be checked again.

import (
	"bytes"
	"image"
	"image/draw"
	"image/png"
	"strings"
	"testing"

	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

// TestReadPinnedBaseline checks that a valid reference opens and an altered or mismatched image
// is refused. This protects the meaning of a visual comparison.
func TestReadPinnedBaseline(t *testing.T) {
	root := project(t)
	hash := strings.Repeat("b", 64)
	w, err := Begin(root, hash, "")
	if err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, visual.Width, visual.Height))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	var pngFile bytes.Buffer
	if err := png.Encode(&pngFile, img); err != nil {
		t.Fatal(err)
	}
	shot := pngFile.Bytes()
	digest := visual.Digest(shot)
	if err := w.Images(shot, nil); err != nil {
		t.Fatal(err)
	}
	row := TaskResult{ID: "receipt", Kind: "browser", Browser: "chrome", Required: true, Capture: true, Visual: &visual.Result{SHA256: digest}, Result: httpcheck.Result{Outcome: "PASS", Expected: 200, Actual: 200}}
	r := Report{PlanID: "test", Hash: hash, TotalTasks: 1, Results: []TaskResult{row}, Verdict: "PASSED CHECKED SCOPE"}
	if err := w.Record(row); err != nil {
		t.Fatal(err)
	}
	if err := w.Finish(&r, "0.1.0"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	limit := 0
	spec := visual.Spec{Mode: "compare", SHA256: digest, BaselineRun: r.RunID, MaxChangedPixels: &limit}
	if _, err := Baseline(root, "test", "receipt", "chrome", spec); err != nil {
		t.Fatal(err)
	}
	for _, parts := range [][3]string{{"wrong", "receipt", "chrome"}, {"test", "wrong", "chrome"}, {"test", "receipt", "edge"}} {
		if _, err := Baseline(root, parts[0], parts[1], parts[2], spec); err != errBaseline {
			t.Fatal(parts, err)
		}
	}
	altered := spec
	altered.SHA256 = hash
	if _, err := Baseline(root, "test", "receipt", "chrome", altered); err != errBaseline {
		t.Fatal(err)
	}
	if err := root.WriteFile(".brewqa/runs/"+r.RunID+"/shot-"+digest+".png", []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Baseline(root, "test", "receipt", "chrome", spec); err != errBaseline {
		t.Fatal(err)
	}
}
