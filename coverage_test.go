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

func TestAC164EveryPatchTestNamesItsAC(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	re := regexp.MustCompile(`^TestAC\d+`)
	checked := 0
	fset := token.NewFileSet()
	for _, f := range files {
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range file.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			if fn.Name.Name == t.Name() || !hasPatchLiteral(fn.Body) {
				continue
			}
			checked++
			if !re.MatchString(fn.Name.Name) {
				t.Errorf("%s (%s) tests PATCH but does not name its AC", fn.Name.Name, f)
			}
		}
	}
	if checked == 0 {
		t.Fatal("found no test that uses PATCH")
	}
	t.Logf("qa: %d PATCH tests checked for an AC in their name", checked)
}

// hasPatchLiteral reports whether body contains the string literal "PATCH".
func hasPatchLiteral(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if lit, ok := n.(*ast.BasicLit); ok && lit.Kind == token.STRING {
			if s, err := strconv.Unquote(lit.Value); err == nil && s == "PATCH" {
				found = true
			}
		}
		return true
	})
	return found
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
