// Package architecture holds the dependency-rule test. It has no production
// code: its only job is to fail the build when a package imports something its
// layer does not allow.
package architecture

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/ekamal22/Calculator/backend/"

// allowed lists, for every package directory (relative to the backend module),
// the internal packages it may import. Standard library imports are always
// allowed. A package that is not listed here fails the test, so a new package
// must be added to this table and to ARCHITECTURE.md section 4.1.
var allowed = map[string][]string{
	"internal/apperr":   {},
	"internal/config":   {},
	"internal/calc":     {"internal/apperr"},
	"internal/expr":     {"internal/calc", "internal/apperr"},
	"internal/currency": {"internal/calc", "internal/apperr"},
	"internal/httpapi":  {"internal/apperr", "internal/calc", "internal/expr", "internal/currency"},
	"cmd/server": {
		"internal/apperr", "internal/calc", "internal/expr", "internal/currency",
		"internal/httpapi", "internal/config",
	},
}

// forbiddenPairs are dependencies that must never exist in either direction
// even if a table edit were to allow them: sibling domain packages stay
// independent so modes can be built in parallel.
var forbiddenPairs = [][2]string{
	{"internal/expr", "internal/currency"},
	{"internal/currency", "internal/expr"},
}

func TestDependencyRules(t *testing.T) {
	root := moduleRoot(t)
	found := packageImports(t, root)

	var dirs []string
	for dir := range found {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		if dir == "internal/architecture" {
			continue
		}
		allow, known := allowed[dir]
		if !known {
			t.Errorf("package %s is not listed in the dependency table", dir)
			continue
		}
		for _, imp := range found[dir] {
			if !contains(allow, imp) {
				t.Errorf("package %s must not import %s (allowed: %v)", dir, imp, allow)
			}
		}
	}
	for _, pair := range forbiddenPairs {
		if contains(found[pair[0]], pair[1]) {
			t.Errorf("%s must never import %s", pair[0], pair[1])
		}
	}
}

// The test itself must be able to fail: check the rule engine on a bad import.
func TestRuleEngineDetectsViolations(t *testing.T) {
	dir := t.TempDir()
	src := "package bad\nimport _ \"" + module + "internal/httpapi\"\n"
	if err := os.WriteFile(filepath.Join(dir, "bad.go"), []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	imps := importsOf(t, dir)
	if len(imps) != 1 || imps[0] != "internal/httpapi" {
		t.Fatalf("importsOf = %v", imps)
	}
	if contains(allowed["internal/calc"], imps[0]) {
		t.Fatalf("calc must not be allowed to import httpapi")
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("go.mod not found at %s: %v", root, err)
	}
	return root
}

// packageImports returns, for every directory with Go files, the internal
// packages imported by any of its files (tests included).
func packageImports(t *testing.T, root string) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		if d.Name() == "node_modules" || strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		entries, _ := os.ReadDir(path)
		hasGo := false
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".go") {
				hasGo = true
			}
		}
		if !hasGo {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		out[filepath.ToSlash(rel)] = importsOf(t, path)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func importsOf(t *testing.T, dir string) []string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, pkg := range pkgs {
		for _, f := range pkg.Files {
			for _, spec := range f.Imports {
				p, _ := strconv.Unquote(spec.Path.Value)
				if rest, ok := strings.CutPrefix(p, module); ok {
					seen[rest] = true
				}
			}
		}
	}
	var imps []string
	for p := range seen {
		imps = append(imps, p)
	}
	sort.Strings(imps)
	return imps
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
