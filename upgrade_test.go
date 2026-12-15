package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/version"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const wantGo = "go1.27.5"

// goModLines returns the fields of each non-comment, non-blank go.mod line.
func goModLines(t *testing.T) [][]string {
	t.Helper()
	b, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "//") {
			continue
		}
		out = append(out, strings.Fields(l))
	}
	return out
}

func runtimeGo() string {
	return strings.Fields(runtime.Version())[0]
}

func TestUpgradeAC1GoDirectiveRequires1275(t *testing.T) {
	var dirs []string
	for _, f := range goModLines(t) {
		if f[0] == "go" && len(f) == 2 {
			dirs = append(dirs, f[1])
		}
	}
	if len(dirs) != 1 {
		t.Fatalf("want exactly one go directive, got %v", dirs)
	}
	if version.Compare("go"+dirs[0], wantGo) < 0 {
		t.Fatalf("go directive %q is older than %s", dirs[0], wantGo)
	}
	t.Logf("qa: go.mod go directive %s >= %s", dirs[0], wantGo)
}

func TestUpgradeAC2ToolchainIsAtLeast1275(t *testing.T) {
	rv := runtimeGo()
	if version.Compare(rv, wantGo) < 0 {
		t.Fatalf("runtime %s is older than %s", rv, wantGo)
	}
	for _, f := range goModLines(t) {
		if f[0] == "toolchain" {
			t.Fatalf("go.mod has a toolchain directive: %v", f)
		}
	}
	t.Logf("qa: runtime %s >= %s, no toolchain directive", rv, wantGo)
}

// The fixed versions come from vuln.go.dev. The govulncheck scan itself is run
// by hand, because govulncheck in CI is out of scope.
func TestUpgradeAC3ToolchainFixesAllSixAdvisories(t *testing.T) {
	advisories := []struct{ id, fixed string }{
		{"GO-2026-7037", "go1.27.5"},
		{"GO-2026-7038", "go1.27.5"},
		{"GO-2026-7039", "go1.27.5"},
		{"GO-2026-7049", "go1.27.5"},
		{"GO-2026-7051", "go1.27.5"},
		{"GO-2026-7052", "go1.27.5"},
	}
	rv := runtimeGo()
	for _, a := range advisories {
		if version.Compare(rv, a.fixed) < 0 {
			t.Errorf("%s: runtime %s is older than fixed %s", a.id, rv, a.fixed)
		}
	}
	t.Logf("qa: runtime %s covers fixes for %d advisories", rv, len(advisories))
}

func TestUpgradeAC4CIReadsGoVersionFromGoMod(t *testing.T) {
	b, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "go-version-file: go.mod" {
			found = true
		}
		if strings.HasPrefix(l, "go-version:") {
			t.Fatalf("ci.yml pins go-version: %q", l)
		}
	}
	if !found {
		t.Fatal("ci.yml lacks go-version-file: go.mod")
	}
	t.Logf("qa: ci.yml uses go-version-file: go.mod and no go-version pin")
}

func TestUpgradeAC5CIRunsEveryTestUnfiltered(t *testing.T) {
	b, err := os.ReadFile("ci/test.sh")
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		have[l] = true
	}
	for _, want := range []string{"set -euo pipefail", "go vet ./...", "go test -v ./..."} {
		if !have[want] {
			t.Errorf("ci/test.sh lacks line %q", want)
		}
	}
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if c, ok := n.(*ast.CallExpr); ok {
				if s, ok := c.Fun.(*ast.SelectorExpr); ok {
					switch s.Sel.Name {
					case "Skip", "Skipf", "SkipNow":
						t.Errorf("%s calls %s", name, s.Sel.Name)
					}
				}
			}
			return true
		})
	}
	t.Logf("qa: ci/test.sh runs vet and unfiltered tests; %d test files have no Skip calls", len(files))
}

func TestUpgradeAC6NoThirdPartyModuleChanged(t *testing.T) {
	var others []string
	for _, f := range goModLines(t) {
		if f[0] != "module" && f[0] != "go" {
			others = append(others, strings.Join(f, " "))
		}
	}
	if len(others) != 1 || others[0] != "require github.com/rivo/uniseg v0.4.7" {
		t.Fatalf("unexpected go.mod directives: %q", others)
	}
	b, err := os.ReadFile("go.sum")
	if err != nil {
		t.Fatal(err)
	}
	want := "github.com/rivo/uniseg v0.4.7 h1:WUdvkW8uEhrYfLC4ZzdpI2ztxP1I582+49Oc5Mq64VQ=\n" +
		"github.com/rivo/uniseg v0.4.7/go.mod h1:FN3SvrM+Zdj16jyLfmOkMNblXMcoc8DfTHruCPUcx88=\n"
	if string(b) != want {
		t.Fatalf("go.sum changed: %q", b)
	}
	t.Logf("qa: only require %s; go.sum has its 2 original lines", "github.com/rivo/uniseg v0.4.7")
}
