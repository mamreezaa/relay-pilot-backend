package main

import (
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

func TestAC16EveryResponseIsJSON(t *testing.T) {
	h := newHandler()
	rows := []struct {
		method, path, body string
		status             int
		resp               string // empty: not checked exactly
	}{
		{"GET", "/nope", "", 404, `{"error":"not found"}`},
		{"DELETE", "/todos", "", 405, `{"error":"method not allowed"}`},
		{"GET", "/todos/1/complete", "", 405, `{"error":"method not allowed"}`},
		{"GET", "/todos/", "", 404, `{"error":"not found"}`},
		{"POST", "/todos", `{"title":"x"}`, 201, ""},
		{"POST", "/todos", `{"title":""}`, 400, ""},
	}
	for _, r := range rows {
		rec := doRequest(t, h, r.method, r.path, r.body)
		if rec.Code != r.status {
			t.Errorf("%s %s: status %d, want %d", r.method, r.path, rec.Code, r.status)
		}
		if r.resp != "" && rec.Body.String() != r.resp {
			t.Errorf("%s %s: body %s, want %s", r.method, r.path, rec.Body.String(), r.resp)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
			t.Errorf("%s %s: Content-Type = %q", r.method, r.path, ct)
		}
	}
	if a := doRequest(t, h, "PUT", "/todos", "").Header().Get("Allow"); a != "GET, HEAD, POST" {
		t.Errorf("Allow on /todos = %q", a)
	}
	if a := doRequest(t, h, "GET", "/todos/1/complete", "").Header().Get("Allow"); a != "POST" {
		t.Errorf("Allow on complete = %q", a)
	}
}

func TestAC37DeleteTaskReturns200AndPatchWithoutBodyReturns400(t *testing.T) {
	h := newHandler()
	doRequest(t, h, "POST", "/todos", `{"title":"x"}`)
	for _, c := range []struct {
		method string
		status int
		resp   string
	}{
		{"PATCH", 400, `{"error":"title must be 1-200 characters"}`},
		{"DELETE", 200, `{"id":1,"title":"x","done":false,"groupId":null}`},
	} {
		rec := doRequest(t, h, c.method, "/todos/1", "")
		if rec.Code != c.status || rec.Body.String() != c.resp {
			t.Errorf("%s /todos/1: %d %s", c.method, rec.Code, rec.Body.String())
		}
	}
}

func TestAC3RoutesUseMethodAndPathPatterns(t *testing.T) {
	h := newHandler()
	for _, c := range []struct{ method, path, pattern string }{
		{"POST", "/todos", "POST /todos"},
		{"GET", "/todos", "GET /todos"},
		{"POST", "/todos/1/complete", "POST /todos/{id}/complete"},
	} {
		_, got := h.Handler(httptest.NewRequest(c.method, c.path, nil))
		t.Logf("qa: %s %s → pattern %q", c.method, c.path, got)
		if got != c.pattern {
			t.Errorf("%s %s: pattern %q, want %q", c.method, c.path, got, c.pattern)
		}
	}

	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatal(err)
	}
	var goMinor = -1
	var requires []string
	inBlock := false
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		switch {
		case inBlock:
			if f[0] == ")" {
				inBlock = false
			} else {
				requires = append(requires, f[0])
			}
		case f[0] == "go" && len(f) == 2:
			parts := strings.Split(f[1], ".")
			if len(parts) >= 2 {
				if n, err := strconv.Atoi(parts[1]); err == nil && parts[0] == "1" {
					goMinor = n
				}
			}
		case f[0] == "require" && len(f) >= 2 && f[1] == "(":
			inBlock = true
		case f[0] == "require" && len(f) >= 2:
			requires = append(requires, f[1])
		}
	}
	t.Logf("qa: go.mod → go 1.%d, requires %v", goMinor, requires)
	if goMinor < 22 {
		t.Errorf("go.mod go version minor = %d, want >= 22", goMinor)
	}
	if len(requires) != 1 || requires[0] != "github.com/rivo/uniseg" {
		t.Errorf("requires = %v, want only github.com/rivo/uniseg", requires)
	}
}
