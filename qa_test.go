package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// clip shortens long logged bodies to keep CI logs readable.
func clip(s string) string {
	if len(s) > 200 {
		return s[:200] + "…(" + strconv.Itoa(len(s)) + " bytes)"
	}
	return s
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
