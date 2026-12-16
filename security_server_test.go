package main

import (
	"bytes"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// failingWriter is a response writer whose client has gone away: every Write
// fails after n bytes.
type failingWriter struct {
	header   http.Header
	n        int
	statuses []int
	writes   int
}

func newFailingWriter(n int) *failingWriter {
	return &failingWriter{header: http.Header{}, n: n}
}

func (w *failingWriter) Header() http.Header { return w.header }

func (w *failingWriter) WriteHeader(status int) { w.statuses = append(w.statuses, status) }

func (w *failingWriter) Write([]byte) (int, error) {
	w.writes++
	return w.n, errors.New("broken pipe")
}

// captureLog sends the standard log to the returned buffer until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(old) })
	return &buf
}

func TestSecurityAC6FailedWriteIsLogged(t *testing.T) {
	for _, tt := range []struct {
		name string
		n    int
	}{
		{"nothing sent", 0},
		{"partly sent", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			logged := captureLog(t)
			writeJSON(newFailingWriter(tt.n), 200, map[string]string{"title": "Buy milk"})

			out := logged.String()
			if strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
				t.Errorf("log = %q, want exactly one line", out)
			}
			if !strings.Contains(out, "broken pipe") {
				t.Errorf("log lacks the write error: %q", out)
			}
			if strings.Contains(out, "Buy milk") {
				t.Errorf("log holds the response body: %q", out)
			}
			t.Logf("qa: failed write logs %q", out)
		})
	}
}

func TestSecurityAC7FailedWriteIsNotAnsweredAgain(t *testing.T) {
	for _, tt := range []struct {
		name       string
		n          int
		respond    func(w http.ResponseWriter)
		wantStatus int
	}{
		{"success, nothing sent", 0, func(w http.ResponseWriter) { writeJSON(w, 200, []string{}) }, 200},
		{"success, partly sent", 1, func(w http.ResponseWriter) { writeJSON(w, 200, []string{}) }, 200},
		{"error, nothing sent", 0, func(w http.ResponseWriter) { writeError(w, 404, "not found") }, 404},
	} {
		t.Run(tt.name, func(t *testing.T) {
			captureLog(t)
			w := newFailingWriter(tt.n)
			tt.respond(w)

			if !slices.Equal(w.statuses, []int{tt.wantStatus}) {
				t.Errorf("statuses = %v, want only %d", w.statuses, tt.wantStatus)
			}
			if w.writes != 1 {
				t.Errorf("writes = %d, want 1", w.writes)
			}
			if ct := w.header.Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", ct)
			}
			t.Logf("qa: failed write: statuses %v, %d write", w.statuses, w.writes)
		})
	}
}

func TestSecurityAC5EveryResponseWriteIsChecked(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "server.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	isWrite := func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return false
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		return ok && sel.Sel.Name == "Write"
	}
	writes := 0
	ast.Inspect(f, func(n ast.Node) bool {
		if stmt, ok := n.(*ast.ExprStmt); ok && isWrite(stmt.X) {
			t.Errorf("%s: the result of Write is dropped", fset.Position(stmt.Pos()))
		}
		if isWrite(n) {
			writes++
		}
		return true
	})
	if writes == 0 {
		t.Error("server.go has no call to Write")
	}
	t.Logf("qa: server.go: looked at %d Write calls", writes)
}

func TestSecurityAC8ResponsesAreUnchanged(t *testing.T) {
	h := newHandler()
	for _, tt := range []struct {
		method, path, body string
		wantStatus         int
		wantBody           string
	}{
		{"POST", "/groups", `{"name":"Groceries"}`, 201, `{"id":1,"name":"Groceries"}`},
		{"GET", "/nope", "", 404, `{"error":"not found"}`},
	} {
		rec := doRequest(t, h, tt.method, tt.path, tt.body)
		if rec.Code != tt.wantStatus || rec.Body.String() != tt.wantBody {
			t.Errorf("%s %s: got %d %q, want %d %q",
				tt.method, tt.path, rec.Code, rec.Body, tt.wantStatus, tt.wantBody)
		}
		ct := rec.Header().Get("Content-Type")
		if ct != "application/json" {
			t.Errorf("%s %s: Content-Type = %q, want application/json", tt.method, tt.path, ct)
		}
		t.Logf("qa: %s %s has Content-Type %s", tt.method, tt.path, ct)
	}
}

func TestSecurityAC10FailedAndNormalResponses(t *testing.T) {
	logged := captureLog(t)
	writeJSON(newFailingWriter(0), 200, []string{})
	if !strings.Contains(logged.String(), "broken pipe") {
		t.Errorf("log lacks the write error: %q", logged)
	}
	t.Logf("qa: failed write logs %q", logged)

	logged = captureLog(t)
	srv := httptest.NewServer(newHandler())
	defer srv.Close()
	for _, tt := range []struct{ method, wantBody string }{
		{"GET", "[]"},
		{"HEAD", ""},
	} {
		req, err := http.NewRequest(tt.method, srv.URL+"/todos", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := srv.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != 200 || string(body) != tt.wantBody {
			t.Errorf("%s /todos: got %d %q, want 200 %q", tt.method, resp.StatusCode, body, tt.wantBody)
		}
		t.Logf("qa: %s /todos → %d %s", tt.method, resp.StatusCode, body)
	}
	srv.Close() // waits for the handlers, so the log is complete
	if logged.Len() != 0 {
		t.Errorf("normal responses logged %q, want nothing", logged)
	}
}
