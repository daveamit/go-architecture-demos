package app_test

import (
	"bytes"
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

const modulePath = "example.com/modmono"

// forbidden maps a domain package to the domain packages it must never
// import. Domain packages may import platform packages, never each other.
var forbidden = map[string][]string{
	"billing": {"orders"},
	"orders":  {"billing"},
}

func ignoredDir(name string) bool {
	return name == "testdata" || strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")
}

// transitiveViolations asks the go command for the full dependency graph
// (including test dependencies) of each restricted package and reports any
// forbidden package that appears, however indirectly. Needs no network: the
// module has no external dependencies and the toolchain is pinned to local.
func transitiveViolations(root, module string, rules map[string][]string) ([]string, error) {
	var found []string
	for pkg, banned := range rules {
		cmd := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "./internal/"+pkg+"/...")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local", "GOPROXY=off", "GOFLAGS=-mod=mod")
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("go list for %s: %v\n%s", pkg, err, stderr.String())
		}
		for _, line := range strings.Fields(string(out)) {
			// test variants look like "path [path.test]"; Fields already dropped the suffix
			for _, b := range banned {
				target := module + "/internal/" + b
				if line == target || strings.HasPrefix(line, target+"/") {
					found = append(found, "internal/"+pkg+" depends (transitively) on "+line)
				}
			}
		}
	}
	sort.Strings(found)
	return dedupe(found), nil
}

func dedupe(in []string) []string {
	var out []string
	for i, v := range in {
		if i == 0 || v != in[i-1] {
			out = append(out, v)
		}
	}
	return out
}

// boundaryViolations parses every .go file under root/internal/<pkg>
// (including _test.go files, files behind any //go:build tag, and
// subdirectories) and reports imports of a forbidden package. Imports are
// read with go/parser, so build tags and test files cannot hide anything.
// Matching is by whole path segment: internal/ordersx is not internal/orders.
func boundaryViolations(root, module string, rules map[string][]string) ([]string, error) {
	var found []string
	for pkg, banned := range rules {
		dir := filepath.Join(root, "internal", pkg)
		err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				if os.IsNotExist(err) && path == dir {
					return nil
				}
				return err
			}
			if d.IsDir() {
				// Like the go command: ignore testdata and dirs starting with _ or .
				if path != dir && ignoredDir(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, spec := range f.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return err
				}
				for _, b := range banned {
					target := module + "/internal/" + b
					if imp == target || strings.HasPrefix(imp, target+"/") {
						rel, _ := filepath.Rel(root, path)
						found = append(found, rel+" imports "+imp)
					}
				}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(found)
	return found, nil
}

// The compiler will not enforce this; this test does.
func TestModuleBoundaries(t *testing.T) {
	found, err := boundaryViolations("../..", modulePath, forbidden)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range found {
		t.Errorf("package boundary violated: %s", v)
	}
	trans, err := transitiveViolations("../..", modulePath, forbidden)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range trans {
		t.Errorf("package boundary violated: %s", v)
	}
}

// The checker itself must catch what it claims to catch, using a throwaway
// fixture tree rather than a committed violation.
func TestBoundaryCheckerCatchesViolations(t *testing.T) {
	write := func(root, rel, src string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	imp := func(pkg, path string) string {
		return "package " + pkg + "\n\nimport _ \"" + path + "\"\n"
	}
	orders := modulePath + "/internal/orders"

	cases := []struct {
		name string
		rel  string
		src  string
		want int
	}{
		{"plain file", "internal/billing/a.go", imp("billing", orders), 1},
		{"test file", "internal/billing/a_test.go", imp("billing", orders), 1},
		{"build-tagged file", "internal/billing/a.go", "//go:build ignore\n\n" + imp("billing", orders), 1},
		{"subpackage of orders", "internal/billing/a.go", imp("billing", orders+"/internal/store"), 1},
		{"nested directory", "internal/billing/sub/a.go", imp("sub", orders), 1},
		{"testdata is ignored", "internal/billing/testdata/a.go", imp("a", orders), 0},
		{"underscore dir is ignored", "internal/billing/_x/a.go", imp("a", orders), 0},
		{"dot dir is ignored", "internal/billing/.x/a.go", imp("a", orders), 0},
		{"sibling name prefix is not a match", "internal/billing/a.go", imp("billing", modulePath+"/internal/ordersx"), 0},
		{"platform import is fine", "internal/billing/a.go", imp("billing", modulePath+"/internal/platform/bus"), 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write(root, tc.rel, tc.src)
			got, err := boundaryViolations(root, modulePath, forbidden)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != tc.want {
				t.Fatalf("want %d violations, got %d: %v", tc.want, len(got), got)
			}
		})
	}
}

// billing -> platform/leak -> orders: no direct import, but a real dependency.
func TestTransitiveLeakIsCaught(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":                         "module " + modulePath + "\n\ngo 1.21\n",
		"internal/orders/o.go":           "package orders\n\nconst X = 1\n",
		"internal/platform/leak/leak.go": "package leak\n\nimport \"" + modulePath + "/internal/orders\"\n\nvar _ = orders.X\n",
		"internal/billing/v.go":          "package billing\n\nimport _ \"" + modulePath + "/internal/platform/leak\"\n",
	}
	for rel, src := range files {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	direct, err := boundaryViolations(root, modulePath, forbidden)
	if err != nil || len(direct) != 0 {
		t.Fatalf("direct check should see nothing: %v %v", direct, err)
	}
	got, err := transitiveViolations(root, modulePath, forbidden)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !strings.Contains(got[0], "internal/billing depends (transitively) on "+modulePath+"/internal/orders") {
		t.Fatalf("transitive leak not caught: %v", got)
	}
}
