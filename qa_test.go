package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// clip shortens long logged bodies to keep CI logs readable.
func clip(s string) string {
	const limit = 4096
	if len(s) > limit {
		n := limit
		for n > 0 && !utf8.RuneStart(s[n]) {
			n--
		}
		return s[:n] + "…(" + strconv.Itoa(len(s)) + " bytes)"
	}
	return s
}

func TestClipKeepsShortBodiesAndCutsOnRuneBoundary(t *testing.T) {
	if got := clip("short"); got != "short" {
		t.Fatalf("short body changed: %q", got)
	}
	long := strings.Repeat("👍", 2000)
	got := clip(long)
	if !utf8.ValidString(got) {
		t.Fatalf("clipped output is not valid UTF-8")
	}
	if want := "…(" + strconv.Itoa(len(long)) + " bytes)"; !strings.HasSuffix(got, want) || len(got) >= len(long) {
		t.Fatalf("bad suffix or no clipping: %q", got[len(got)-20:])
	}
}

// doRequest serves one request and logs it in the qa format.
func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if body == "" {
		t.Logf("qa: %s %s → %d %s", method, path, rec.Code, clip(rec.Body.String()))
	} else {
		t.Logf("qa: %s %s %s → %d %s", method, path, clip(body), rec.Code, clip(rec.Body.String()))
	}
	return rec
}
