package main

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestSecurityAC11NoSuppressionComments(t *testing.T) {
	// Concatenated so that this file does not hold the words itself. Only whole
	// words match, so longer names that contain one are allowed.
	words := regexp.MustCompile(`(?i)\b(` + "no" + "sec" + `|` + "nosem" + "grep" + `)\b`)
	checked := 0
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && strings.HasPrefix(d.Name(), ".") {
				return fs.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".go" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		checked++
		for _, word := range words.FindAllString(string(src), -1) {
			t.Errorf("%s contains %q", path, word)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if checked == 0 {
		t.Fatal("no *.go files found")
	}
	t.Logf("qa: checked %d Go files for suppression comments", checked)
}

func TestSecurityAC15CIScriptReportsFailures(t *testing.T) {
	if _, err := os.Stat(".github/workflows"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat .github/workflows: got error %v, want %v", err, fs.ErrNotExist)
	}
	script, err := os.ReadFile("ci/test.sh")
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name     string
		testFile string
		wantPass bool
		want     string   // text the output must hold
		lacks    []string // texts the output must not hold
	}{
		{
			name: "passing test",
			testFile: `package scratch

import "testing"

func TestScratch(t *testing.T) {}
`,
			wantPass: true,
			want:     "--- PASS: TestScratch",
		},
		{
			name: "failing test",
			testFile: `package scratch

import "testing"

func TestScratch(t *testing.T) { t.Fatal("broken") }
`,
			want: "--- FAIL: TestScratch",
		},
		{
			name: "vet error",
			testFile: `package scratch

import (
	"fmt"
	"testing"
)

func TestScratch(t *testing.T) { fmt.Printf("%d", "x") }
`,
			want: "fmt.Printf format %d",
			// go test has its own vet step, so "=== RUN" alone would not show
			// that the script stopped before go test.
			lacks: []string{"=== RUN", "+ go test"},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "ci"), 0o755); err != nil {
				t.Fatal(err)
			}
			scriptPath := filepath.Join(dir, "ci", "test.sh")
			for _, f := range []struct {
				path    string
				content string
				mode    os.FileMode
			}{
				{filepath.Join(dir, "go.mod"), "module scratch\n\ngo 1.27.5\n", 0o644},
				{filepath.Join(dir, "scratch_test.go"), tt.testFile, 0o644},
				{scriptPath, string(script), 0o755},
			} {
				if err := os.WriteFile(f.path, []byte(f.content), f.mode); err != nil {
					t.Fatal(err)
				}
			}

			// The script moves to its own parent directory, which is dir.
			cmd := exec.Command(scriptPath)
			// Go settings of the caller must not reach the scratch module.
			cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=")
			b, err := cmd.CombinedOutput()
			out := string(b)
			var exitErr *exec.ExitError
			if err != nil && !errors.As(err, &exitErr) {
				t.Fatalf("ci/test.sh did not run: %v", err)
			}
			if passed := err == nil; passed != tt.wantPass {
				t.Errorf("ci/test.sh passed = %v (%v), want %v\n%s", passed, err, tt.wantPass, out)
			}
			if !strings.Contains(out, tt.want) {
				t.Errorf("output lacks %q:\n%s", tt.want, out)
			}
			for _, text := range tt.lacks {
				if strings.Contains(out, text) {
					t.Errorf("output holds %q:\n%s", text, out)
				}
			}
			t.Logf("qa: ci/test.sh with a %s: passed = %v", tt.name, err == nil)
		})
	}
}

func TestSecurityAC16OnlyKnownDependencies(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	imports := 0
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			imports++
			first, _, _ := strings.Cut(path, "/")
			if strings.Contains(first, ".") && path != "github.com/rivo/uniseg" {
				t.Errorf("%s imports %s", name, path)
			}
		}
	}
	if imports == 0 {
		t.Fatal("no imports found")
	}
	t.Logf("qa: checked %d imports", imports)
}

// testFuncs returns the functions in *_test.go whose name starts with prefix.
func testFuncs(t *testing.T, prefix string) []*ast.FuncDecl {
	t.Helper()
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	var fns []*ast.FuncDecl
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if ok && fn.Recv == nil && fn.Body != nil && strings.HasPrefix(fn.Name.Name, prefix) {
				fns = append(fns, fn)
			}
		}
	}
	return fns
}

// calledNames returns the names body calls: plain ones as in f(), and selected
// ones as in x.f().
func calledNames(body *ast.BlockStmt) (plain, selected map[string]bool) {
	plain, selected = map[string]bool{}, map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				plain[fun.Name] = true
			case *ast.SelectorExpr:
				selected[fun.Sel.Name] = true
			}
		}
		return true
	})
	return plain, selected
}

func TestSecurityAC17EachChangedFileHasItsOwnTest(t *testing.T) {
	var mainTests, serverTests []string
	for _, fn := range testFuncs(t, "TestSecurityAC") {
		name := fn.Name.Name
		plain, _ := calledNames(fn.Body)
		if plain["newServer"] {
			mainTests = append(mainTests, name)
		}
		if plain["writeJSON"] {
			serverTests = append(serverTests, name)
		}
		if plain["newServer"] && plain["writeJSON"] {
			t.Errorf("%s calls both newServer and writeJSON", name)
		}
	}
	if len(mainTests) == 0 {
		t.Error("no TestSecurityAC test calls newServer")
	}
	if len(serverTests) == 0 {
		t.Error("no TestSecurityAC test calls writeJSON")
	}
	t.Logf("qa: newServer: %s; writeJSON: %s",
		strings.Join(mainTests, ", "), strings.Join(serverTests, ", "))
}

func TestSecurityAC18EveryNewTestLogsQAAndNeverSkips(t *testing.T) {
	nameFormat := regexp.MustCompile(`^TestSecurityAC\d+`)
	fns := testFuncs(t, "TestSecurity")
	if len(fns) == 0 {
		t.Fatal("no TestSecurity functions found")
	}
	for _, fn := range fns {
		name := fn.Name.Name
		if !nameFormat.MatchString(name) {
			t.Errorf("%s does not name its AC", name)
		}
		if !logsQA(fn.Body) {
			t.Errorf("%s has no doRequest call or t.Logf(\"qa:...\")", name)
		}
		_, selected := calledNames(fn.Body)
		for _, skip := range []string{"Skip", "Skipf", "SkipNow"} {
			if selected[skip] {
				t.Errorf("%s calls %s", name, skip)
			}
		}
	}
	t.Logf("qa: checked %d TestSecurity functions", len(fns))
}
