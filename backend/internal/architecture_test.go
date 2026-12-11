// Package internal_test enforces the dependency rules of the modular Clean Architecture
// (.agents/rules/architecture.md). Test files are exempt.
package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/sahdoio/folego/backend/internal/"

// place is where a file or an import lives: "shared/domain", "shared/infra",
// "module" (a module's facade), "domain", "app" or "infra"; owner is the module's name.
type place struct {
	layer, owner string
}

// locate maps a path relative to internal/ to its place.
func locate(rel string) (place, bool) {
	parts := strings.Split(rel, "/")
	switch {
	case len(parts) >= 2 && parts[0] == "shared":
		return place{layer: "shared/" + parts[1]}, true
	case len(parts) >= 3 && parts[0] == "modules":
		switch parts[2] {
		case "domain", "app", "infra":
			return place{layer: parts[2], owner: parts[1]}, true
		}
		return place{layer: "module", owner: parts[1]}, true
	case len(parts) == 2 && parts[0] == "modules":
		return place{layer: "module", owner: parts[1]}, true
	}

	return place{}, false
}

// violation explains why from may not import path, or returns "".
func violation(from place, path string) string {
	standard := !strings.Contains(strings.SplitN(path, "/", 2)[0], ".")
	if !strings.HasPrefix(path, module) {
		switch {
		case standard:
			return ""
		case from.layer == "shared/domain" || from.layer == "domain" || from.layer == "app":
			return "the domain and app layers use no third-party library or driver"
		default:
			return ""
		}
	}

	to, ok := locate(strings.TrimPrefix(path, module))
	if !ok {
		return ""
	}
	sameModule := to.owner == from.owner

	switch from.layer {
	case "shared/domain":
		if to.layer != "shared/domain" {
			return "the shared domain depends on nothing but itself"
		}
	case "shared/infra":
		if to.owner != "" {
			return "shared code never depends on a module"
		}
	case "domain":
		if to.layer != "shared/domain" && to.layer != "domain" {
			return "a domain depends only on the shared domain and on module domains"
		}
	case "app":
		if to.layer != "shared/domain" && to.layer != "domain" && !(to.layer == "app" && sameModule) {
			return "use cases depend only on domains (theirs, other modules', shared), never on infra or another module's use cases"
		}
	case "infra":
		if to.owner != "" && !sameModule && to.layer != "domain" {
			return "an adapter may reach another module only through its domain"
		}
		if sameModule && to.layer == "module" {
			return "an adapter never imports its own module's facade"
		}
	}

	return ""
}

func TestDependencyRules(t *testing.T) {
	for _, root := range []string{"shared", "modules"} {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			from, ok := locate(filepath.ToSlash(filepath.Dir(path)))
			if !ok {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range file.Imports {
				imported, _ := strconv.Unquote(spec.Path.Value)
				if reason := violation(from, imported); reason != "" {
					t.Errorf("%s imports %s: %s", path, imported, reason)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
