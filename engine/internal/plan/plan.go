// Package plan reviews bounded HTTP and browser plans and executes approved snapshots.
package plan

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dhananjaykakade/brewQA/engine/internal/browser"
	"github.com/dhananjaykakade/brewQA/engine/internal/evidence"
	"github.com/dhananjaykakade/brewQA/engine/internal/httpcheck"
	"github.com/dhananjaykakade/brewQA/engine/internal/lifecycle"
	"github.com/dhananjaykakade/brewQA/engine/internal/visual"
)

const (
	maxPlanBytes = 64 << 10
	maxTasks     = 16
	maxTimeoutMS = 5000
)

var (
	errInput   = errors.New("PLAN_UNREADABLE")
	errInvalid = errors.New("PLAN_INVALID")
	errLimit   = errors.New("PLAN_LIMIT")
	errGraph   = errors.New("INVALID_DEPENDENCIES")
	identifier = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$`)
)

type Document struct {
	SchemaVersion string `json:"schemaVersion"`
	ID            string `json:"planId"`
	Target        string `json:"target"`
	Profile       string `json:"profile"`
	Tasks         []Task `json:"tasks"`
}

type Task struct {
	ID        string                `json:"id"`
	Kind      string                `json:"kind"`
	Method    string                `json:"method,omitempty"`
	Path      string                `json:"path,omitempty"`
	Expect    httpcheck.Expectation `json:"expect"`
	TimeoutMS int                   `json:"timeoutMs"`
	DependsOn []string              `json:"dependsOn"`
	Required  *bool                 `json:"required"`
	Assets    []string              `json:"assets,omitempty"`
	Steps     []browser.Step        `json:"steps,omitempty"`
	Command   *lifecycle.Command    `json:"command,omitempty"`
	Body      []httpcheck.Field     `json:"body,omitempty"`
	Session   string                `json:"session,omitempty"`
	Cookie    string                `json:"cookie,omitempty"`
	Audit     bool                  `json:"audit,omitempty"`
	Visual    *visual.Spec          `json:"visual,omitempty"`
}

// Review describes the checks in the file. It never grants permission to execute.
type Review struct {
	Plan  Document `json:"plan"`
	Hash  string   `json:"sha256"`
	Order []string `json:"executionOrder"`
}

func readFile(root *os.Root, name string) ([]byte, error) {
	if !filepath.IsLocal(name) || !fs.ValidPath(filepath.ToSlash(name)) || filepath.Ext(name) != ".json" {
		return nil, errors.New("PLAN_PATH_DENIED")
	}
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxPlanBytes {
		if err == nil && info.Size() > maxPlanBytes {
			return nil, errLimit
		}
		return nil, errInput
	}
	file, err := root.Open(name)
	if err != nil {
		return nil, errInput
	}
	data, readErr := io.ReadAll(io.LimitReader(file, maxPlanBytes+1))
	closeErr := file.Close()
	if readErr != nil || closeErr != nil {
		return nil, errInput
	}
	if len(data) > maxPlanBytes {
		return nil, errLimit
	}
	return data, nil
}

// Load normalizes the typed plan, retaining array order and every assertion.
func Load(dir, name string) (Review, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return Review{}, errInput
	}
	review, err := LoadRoot(root, name)
	if closeErr := root.Close(); closeErr != nil {
		return Review{}, errInput
	}
	return review, err
}

// LoadRoot pins the caller's pre-opened workspace across a local MCP session.
func LoadRoot(root *os.Root, name string) (Review, error) {
	data, err := readFile(root, name)
	if err != nil {
		return Review{}, err
	}
	review, err := parse(data)
	if err != nil {
		return Review{}, err
	}
	for _, task := range review.Plan.Tasks {
		if task.Visual != nil && task.Visual.Mode == "compare" {
			if _, err := evidence.Baseline(root, review.Plan.ID, task.ID, "", *task.Visual); err != nil {
				return Review{}, err
			}
		}
		if task.Command != nil {
			if err := lifecycle.Check(root, *task.Command); err != nil {
				return Review{}, err
			}
		}
	}
	return review, nil
}

func parse(data []byte) (Review, error) {
	if !utf8.Valid(data) || !validKeys(json.NewDecoder(bytes.NewReader(data)), 0, "") {
		return Review{}, errInvalid
	}
	var p Document
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		return Review{}, errInvalid
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return Review{}, errInvalid
	}
	interactive := (p.SchemaVersion == "1.1" || p.SchemaVersion == "1.2") && p.Profile == "americano"
	suite := (p.SchemaVersion == "1.3" || p.SchemaVersion == "1.4") && p.Profile == "americano"
	if !suite && !interactive && (p.SchemaVersion != "1.0" || p.Profile != "espresso") {
		return Review{}, errors.New("UNSUPPORTED_PLAN")
	}
	if len(p.Tasks) > maxTasks || (interactive && len(p.Tasks) > 4) {
		return Review{}, errLimit
	}
	if !identifier.MatchString(p.ID) || len(p.Tasks) == 0 {
		return Review{}, errInvalid
	}
	for _, t := range p.Tasks {
		if !identifier.MatchString(t.ID) || t.Required == nil || t.DependsOn == nil {
			return Review{}, errInvalid
		}
		if t.Visual != nil || t.Audit {
			if p.SchemaVersion != "1.4" || t.Kind != "browser" || t.Visual != nil && !t.Visual.Valid() {
				return Review{}, errInvalid
			}
		}
		if suite {
			if err := validateSuite(p.Target, t); err != nil {
				return Review{}, err
			}
			continue
		}
		if t.Command != nil || t.Body != nil || t.Session != "" || t.Cookie != "" || !t.Expect.Plain() || t.Method != "GET" || t.Expect.Status < 200 || t.Expect.Status > 599 {
			return Review{}, errInvalid
		}
		limit := maxTimeoutMS
		if interactive {
			limit = 15000
			if (p.SchemaVersion == "1.1" && !browser.ValidLegacy(t.Steps)) || t.Kind != "browser" || t.Expect.Status != 200 || !browser.Valid(p.Target, t.Path, t.Assets, t.Steps) {
				return Review{}, errInvalid
			}
		} else if t.Kind != "http" || t.Assets != nil || t.Steps != nil {
			return Review{}, errInvalid
		}
		if t.TimeoutMS < 1 || t.TimeoutMS > limit {
			return Review{}, errLimit
		}
		if !strings.HasPrefix(p.Target, "http://") || !httpcheck.Allowed(p.Target, t.Path) {
			return Review{}, errors.New("TARGET_DENIED")
		}
	}
	order, err := schedule(p.Tasks)
	if err != nil {
		return Review{}, err
	}
	if suite {
		if err := validateOrder(p.Tasks, order); err != nil {
			return Review{}, err
		}
	}
	normalized, err := json.Marshal(p)
	if err != nil {
		return Review{}, errInvalid
	}
	sum := sha256.Sum256(normalized)
	return Review{Plan: p, Order: order, Hash: hex.EncodeToString(sum[:])}, nil
}

// encoding/json accepts duplicates and case-insensitive aliases. Reject both before
// decoding the strict typed document. Response assertions are the deepest leaves.
func validKeys(d *json.Decoder, depth int, key string) bool {
	if depth > 6 {
		return false
	}
	tok, err := d.Token()
	if err != nil || tok == nil {
		return false
	}
	// An explicitly empty optional field must not disappear from the reviewed hash.
	switch key {
	case "audit", "capture":
		if tok != true {
			return false
		}
	case "method", "path", "session", "cookie", "mediaType", "baselineRun", "sha256":
		if tok == "" {
			return false
		}
	case "status":
		if tok == float64(0) {
			return false
		}
	}
	switch tok {
	case json.Delim('{'):
		seen := map[string]bool{}
		for d.More() {
			k, err := d.Token()
			name, ok := k.(string)
			if err != nil || !ok || seen[name] {
				return false
			}
			switch name {
			case "schemaVersion", "planId", "target", "profile", "tasks", "id", "kind", "method", "path", "expect", "status", "timeoutMs", "dependsOn", "required",
				"steps", "action", "testId", "value", "assets", "command", "entry", "sha256", "args", "body", "session", "cookie", "exitCode", "mediaType", "headers", "json", "name", "pointer", "equals", "audit", "capture", "visual", "mode", "baselineRun", "maxChangedPixels":
			default:
				return false
			}
			seen[name] = true
			if !validKeys(d, depth+1, name) {
				return false
			}
		}
	case json.Delim('['):
		for d.More() {
			if !validKeys(d, depth+1, "") {
				return false
			}
		}
	default:
		return true
	}
	_, err = d.Token()
	return err == nil
}

// Pick the earliest ready task in file order. Inputs are bounded to maxTasks.
func schedule(tasks []Task) ([]string, error) {
	ids := map[string]bool{}
	for _, t := range tasks {
		if ids[t.ID] {
			return nil, errGraph
		}
		ids[t.ID] = true
	}
	for _, t := range tasks {
		seen := map[string]bool{}
		for _, dep := range t.DependsOn {
			if dep == t.ID || !ids[dep] || seen[dep] {
				return nil, errGraph
			}
			seen[dep] = true
		}
	}
	done := map[string]bool{}
	order := make([]string, 0, len(tasks))
	for len(order) < len(tasks) {
		before := len(order)
	next:
		for _, t := range tasks {
			if done[t.ID] {
				continue
			}
			for _, dep := range t.DependsOn {
				if !done[dep] {
					continue next
				}
			}
			done[t.ID] = true
			order = append(order, t.ID)
			break
		}
		if len(order) == before {
			return nil, errGraph
		}
	}
	return order, nil
}
