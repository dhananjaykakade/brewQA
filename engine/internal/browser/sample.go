package browser

import (
	"math"
	"os"
	"regexp"
	"time"
)

// Process is transient and only available while the owned browser is running.
type Process struct {
	PID int
	CPU time.Duration
}

// Sampler receives a single snapshot after successful actions, before shutdown.
// Only the measurement worker supplies this callback. Never persist process IDs.
type Sampler func(product string, root Process, children []Process) error

var productVersion = regexp.MustCompile(`^(Chrome|Chromium|HeadlessChrome|Edg)/[0-9]{1,6}(\.[0-9]{1,6}){3}$`)

func (c *client) sample(collect Sampler) error {
	var version struct{ Product string }
	var result struct {
		ProcessInfo []struct {
			Type    string
			ID      int
			CPUTime *float64
		}
	}
	if err := c.call("Browser.getVersion", nil, &version); err != nil {
		return err
	}
	if !productVersion.MatchString(version.Product) {
		return errProtocol
	}
	if err := c.call("SystemInfo.getProcessInfo", nil, &result); err != nil {
		return err
	}
	if len(result.ProcessInfo) < 2 || len(result.ProcessInfo) > 64 {
		return errProtocol
	}
	var root Process
	var children []Process
	seen := map[int]bool{os.Getpid(): true}
	for _, p := range result.ProcessInfo {
		if p.ID <= 0 || p.ID > math.MaxInt32 || seen[p.ID] || p.Type == "" ||
			p.CPUTime == nil || *p.CPUTime < 0 || *p.CPUTime > 86400 {
			return errProtocol
		}
		seen[p.ID] = true
		process := Process{PID: p.ID, CPU: time.Duration(math.Round(*p.CPUTime * float64(time.Second)))}
		if p.Type == "browser" {
			if p.ID != c.browserPID {
				return errProtocol
			}
			root = process
		} else {
			children = append(children, process)
		}
	}
	if root.PID == 0 {
		return errProtocol
	}
	return collect(version.Product, root, children)
}
