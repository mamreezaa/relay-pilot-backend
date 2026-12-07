package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

func TestAC18CIRunsVetAndVerboseTests(t *testing.T) {
	sh, err := os.ReadFile("ci/test.sh")
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat("ci/test.sh")
	s := string(sh)
	if !strings.HasPrefix(s, "#!") || !strings.Contains(s, "go vet ./...") || !strings.Contains(s, "go test -v ./...") {
		t.Fatalf("ci/test.sh missing shebang, go vet ./... or go test -v ./...")
	}
	if st.Mode()&0o111 == 0 {
		t.Fatalf("ci/test.sh is not executable: %v", st.Mode())
	}
	t.Logf("qa: ci/test.sh has shebang, go vet ./..., go test -v ./..., mode %v", st.Mode())

	yml, err := os.ReadFile(".github/workflows/ci.yml")
	if err != nil {
		t.Fatal(err)
	}
	y := string(yml)
	for _, want := range []string{"pull_request", "runs-on: ubuntu-latest", "actions/setup-go", "go-version-file: go.mod", "ci/test.sh"} {
		if !strings.Contains(y, want) {
			t.Errorf("ci.yml missing %q", want)
		}
	}
	if strings.Contains(y, "no packages yet") {
		t.Errorf("ci.yml still has the no-packages early exit")
	}
	t.Logf("qa: .github/workflows/ci.yml runs ci/test.sh on ubuntu-latest with setup-go for pull_request")
}

func TestAC19EveryAPIACHasANamedTestThatLogsQA(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`^TestAC(\d+)`)
	byAC := map[int][]string{}
	fset := token.NewFileSet()
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil {
				continue
			}
			m := re.FindStringSubmatch(fn.Name.Name)
			if m == nil {
				continue
			}
			n, _ := strconv.Atoi(m[1])
			byAC[n] = append(byAC[n], fn.Name.Name)
			if !logsQA(fn.Body) {
				t.Errorf("%s (%s) has no doRequest call or t.Logf(\"qa:...\")", fn.Name.Name, f)
			}
		}
	}
	var parts []string
	for n := 4; n <= 17; n++ {
		if len(byAC[n]) == 0 {
			t.Errorf("AC%d has no TestAC%d… test", n, n)
		}
		sort.Strings(byAC[n])
		parts = append(parts, "AC"+strconv.Itoa(n)+"="+strings.Join(byAC[n], ","))
	}
	t.Logf("qa: %s", strings.Join(parts, " "))
}

// logsQA reports whether body directly calls doRequest or t.Logf with a "qa: literal.
func logsQA(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fun := call.Fun.(type) {
		case *ast.Ident:
			if fun.Name == "doRequest" {
				found = true
			}
		case *ast.SelectorExpr:
			if fun.Sel.Name == "Logf" && len(call.Args) > 0 {
				if lit, ok := call.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					if s, err := strconv.Unquote(lit.Value); err == nil && strings.HasPrefix(s, "qa:") {
						found = true
					}
				}
			}
		}
		return true
	})
	return found
}
