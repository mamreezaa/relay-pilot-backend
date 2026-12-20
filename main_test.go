package main

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestAC183OnlyThisMachineCanReachTheDeletes(t *testing.T) {
	const created, listed = `{"id":1,"name":"Groceries"}`, `[{"id":1,"name":"Groceries"}]`

	h := localOnly(newHandler())
	serve := func(remoteAddr, method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = "localhost:8090"
		req.RemoteAddr = remoteAddr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		t.Logf("qa: %s %s (caller: %q) %s → %d %s", method, path, remoteAddr, body, rec.Code, rec.Body)
		return rec
	}
	const loopback = "127.0.0.1:1234"
	wantResp(t, serve(loopback, "POST", "/groups", `{"name":"Groceries"}`), 201, created)
	for _, caller := range []string{"192.0.2.1:1234", "[2001:db8::1]:1234", ""} {
		wantResp(t, serve(caller, "DELETE", "/groups/1", ""), 403, `{"error":"forbidden"}`)
	}
	wantResp(t, serve("[::1]:1234", "GET", "/groups", ""), 200, listed)
	wantResp(t, serve(loopback, "DELETE", "/groups/1", ""), 200, created)

	// The same rule on the built server, called over the addresses of this machine.
	port := freePort(t)
	p, line := startServer(t, buildServer(t), port)
	if _, _, err := p.awaitAnswer(port, answerWait); err != nil {
		t.Fatal(err)
	}
	local := "http://localhost:" + port
	resp, err := http.Post(local+"/groups", "application/json", strings.NewReader(`{"name":"Groceries"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 201 {
		t.Fatalf("create status = %d, want 201", resp.StatusCode)
	}
	if code, body := getLogged(t, local, "/groups"); code != 200 || body != listed {
		t.Fatalf("localhost: got %d %q, want 200 %s", code, body, listed)
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	// An empty Transport uses no proxy, so every answer is the server's own.
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{}}
	tried, refused := 0, 0
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || !ipNet.IP.IsGlobalUnicast() {
			continue
		}
		tried++
		// The errors below can contain the address, so they are not printed.
		req, err := http.NewRequest("DELETE", "http://"+net.JoinHostPort(ipNet.IP.String(), port)+"/groups/1", nil)
		if err != nil {
			t.Fatalf("network address %d: cannot make the request", tried)
		}
		req.Host = "localhost:" + port
		resp, err := client.Do(req)
		if err != nil {
			continue // no answer, so nothing was deleted; checked below
		}
		resp.Body.Close()
		if resp.StatusCode != 403 {
			t.Errorf("network address %d: DELETE /groups/1 → %d, want 403", tried, resp.StatusCode)
			continue
		}
		refused++
	}
	if code, body := getLogged(t, local, "/groups"); code != 200 || body != listed {
		t.Errorf("after the network calls: got %d %q, want 200 %s", code, body, listed)
	}
	t.Logf("qa: server logs %q; tried %d network addresses of this machine, %d answered 403", line, tried, refused)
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
