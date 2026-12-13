package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// getLogged performs a real-network GET and logs it in the qa format.
func getLogged(t *testing.T, url, path string) (int, string) {
	t.Helper()
	resp, err := http.Get(url + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	t.Logf("qa: GET %s → %d %s", path, resp.StatusCode, b)
	return resp.StatusCode, string(b)
}

func TestAC17PortDefaultsTo8090AndPORTOverrides(t *testing.T) {
	none := func(string) string { return "" }
	if got := listenAddr(none); got != ":8090" {
		t.Fatalf("default addr = %q, want :8090", got)
	}
	nine := func(k string) string {
		if k == "PORT" {
			return "9000"
		}
		return ""
	}
	if got := listenAddr(nine); got != ":9000" {
		t.Fatalf("PORT=9000 addr = %q, want :9000", got)
	}

	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("cannot bind a port: %v", err)
	}
	_, port, _ := net.SplitHostPort(probe.Addr().String())
	probe.Close()
	getenv := func(k string) string {
		if k == "PORT" {
			return port
		}
		return ""
	}
	ln, err := net.Listen("tcp", listenAddr(getenv))
	if err != nil {
		t.Fatalf("listen on %s: %v", listenAddr(getenv), err)
	}
	t.Cleanup(func() { ln.Close() })
	go http.Serve(ln, newHandler())

	code, body := getLogged(t, "http://127.0.0.1:"+port, "/todos")
	t.Logf("qa: GET /todos (via PORT=%s) → %d %s", port, code, body)
	if code != 200 || body != "[]" {
		t.Fatalf("got %d %q, want 200 []", code, body)
	}
}

func TestAC17NothingPersistsAcrossRestart(t *testing.T) {
	s1 := httptest.NewServer(newHandler())
	resp, err := http.Post(s1.URL+"/todos", "application/json", strings.NewReader(`{"title":"Buy milk"}`))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	t.Logf(`qa: POST /todos {"title":"Buy milk"} → %d %s`, resp.StatusCode, b)
	if resp.StatusCode != 201 {
		t.Fatalf("create status = %d", resp.StatusCode)
	}
	s1.Close()

	s2 := httptest.NewServer(newHandler())
	defer s2.Close()
	code, body := getLogged(t, s2.URL, "/todos")
	if code != 200 || body != "[]" {
		t.Fatalf("after restart got %d %q, want 200 []", code, body)
	}
}
