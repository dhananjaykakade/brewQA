package discovery

// Read literal route declarations without executing the project. Computed addresses need
// separate review because their real values depend on the running app.

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
)

// Match literal, rooted candidates while consuming comments and unrelated strings.
// Dynamic expressions, nested prefixes and runtime router options require review.
var (
	token        = regexp.MustCompile("(?s)//[^\\n]*|/\\*.*?\\*/|\"(?:\\\\.|[^\"\\\\])*\"|'(?:\\\\.|[^'\\\\])*'|`(?:\\\\.|[^`\\\\])*`")
	clientPrefix = regexp.MustCompile(`(?:<Route\b[^<>]{0,400}\bpath\s*=\s*\{?\s*|[,{]\s*path\s*:\s*)$`)
	nodePrefix   = regexp.MustCompile(`\b(?:req|request)\s*\.\s*(?:url|path)\s*===?\s*$`)
	serverPrefix = regexp.MustCompile(`\b(?:app|router|server|fastify)\s*\.\s*(?:get|post|put|patch|delete|options|head|all|route)\s*\(\s*$`)
	literalPath  = regexp.MustCompile(`^/[A-Za-z0-9_.~*:/-]{0,240}$`)
)

// literalRoutes distinguishes a real route declaration from text inside a comment. A literal
// /menu can be a candidate while a path assembled from variables stays uncertain.
func (p *Project) literalRoutes(source string, client bool) error {
	for _, idx := range token.FindAllStringIndex(source, -1) {
		i, j := idx[0], idx[1]
		if j-i < 3 || source[i] == '/' || source[i+1] != '/' {
			continue
		}
		prefix := source[max(0, i-512):i]
		kind := "api"
		if client && clientPrefix.MatchString(prefix) {
			kind = "page"
		} else if client || (!serverPrefix.MatchString(prefix) && !nodePrefix.MatchString(prefix)) {
			continue
		}
		candidate := source[i+1 : j-1]
		tail := strings.TrimLeft(source[j:], " \n\t\r")
		if !literalPath.MatchString(candidate) || strings.Contains(candidate, "//") || strings.Contains(candidate, "..") || strings.HasPrefix(tail, "+") || strings.HasPrefix(tail, ".") {
			p.gap("ROUTE_EXPRESSION_SKIPPED")
			continue
		}
		if len(p.Routes) >= 512 {
			return ErrLimit
		}
		p.Routes = append(p.Routes, Route{Path: candidate, Kind: kind, Dynamic: strings.ContainsAny(candidate, ":*")})
	}
	return nil
}

// sourceRoutes looks in supported source directories within a shared reading budget. Test
// fixtures and nested packages must not be counted as pages of the current app.
func (p *Project) sourceRoutes(ctx context.Context, root *os.Root, remaining *int, client bool) error {
	budget := 4 << 20
	var walk func(string, int) error
	// Visit one directory at a time and track the depth to bound the search.
	walk = func(dir string, depth int) error {
		if depth > maxDepth {
			return ErrLimit
		}
		entries, err := listEntries(root, dir, remaining)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			name := entry.Name()
			file := path.Join(dir, name)
			if entry.Type()&fs.ModeSymlink != 0 {
				p.gap("LINK_SKIPPED")
				continue
			}
			if entry.IsDir() {
				if !eligibleDir(name) || name == "test" || name == "tests" || name == "__tests__" || name == "fixtures" {
					continue
				}
				if depth == 0 && name != "src" && name != "server" && name != "routes" && name != "app" && name != "api" && name != "pages" {
					continue
				}
				if _, err := root.Lstat(path.Join(file, "package.json")); !errors.Is(err, fs.ErrNotExist) {
					p.gap("NESTED_PACKAGE_SKIPPED")
					continue
				}
				if err := walk(file, depth+1); err != nil {
					return err
				}
				continue
			}
			if !entry.Type().IsRegular() || strings.HasPrefix(name, ".") || strings.Contains(name, ".test.") || strings.Contains(name, ".spec.") || strings.HasSuffix(name, ".d.ts") {
				continue
			}
			switch path.Ext(name) {
			case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".mts", ".cts":
			default:
				continue
			}
			data, err := readFile(root, file, int64(min(budget, 256<<10)))
			if err != nil {
				return err
			}
			budget -= len(data)
			if err := p.literalRoutes(string(data), client); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(".", 0); err != nil {
		return err
	}
	p.sortRoutes()
	return nil
}
