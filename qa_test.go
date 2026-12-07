package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
		t.Logf("qa: %s %s → %d %s", method, path, rec.Code, rec.Body.String())
	} else {
		t.Logf("qa: %s %s %s → %d %s", method, path, body, rec.Code, rec.Body.String())
	}
	return rec
}
