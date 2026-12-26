package browser

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// TestWindowsProfileCleanup holds a real file open while a simulated clock
// advances. A brief lock must clear, while a lasting lock must be reported.
func TestWindowsProfileCleanup(t *testing.T) {
	for _, name := range []string{"released", "locked"} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				dir := t.TempDir()
				file, err := os.Create(filepath.Join(dir, "sample.lock"))
				if err != nil {
					t.Fatal(err)
				}
				closeFile := func() {
					if err := file.Close(); err != nil {
						t.Error(err)
					}
				}
				if name == "released" {
					time.AfterFunc(2200*time.Millisecond, closeFile)
				} else {
					defer closeFile()
				}
				start := time.Now()
				time.Sleep(300 * time.Millisecond) // Chrome exits before the helper.
				err = removeProfile(dir, start)
				if name == "locked" {
					if !errors.Is(err, errProfileCleanup) || time.Since(start) != 3*time.Second {
						t.Fatal("expected bounded cleanup failure")
					}
					return
				}
				if _, statErr := os.Stat(dir); err != nil || !errors.Is(statErr, os.ErrNotExist) {
					t.Fatal("temporary profile remained after the file was released")
				}
			})
		})
	}
}
