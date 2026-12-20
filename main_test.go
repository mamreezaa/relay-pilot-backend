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
	if got := listenAddr(none); got != "127.0.0.1:8090" {
		t.Fatalf("default addr = %q, want 127.0.0.1:8090", got)
	}
	nine := func(k string) string {
		if k == "PORT" {
			return "9000"
		}
		return ""
	}
	if got := listenAddr(nine); got != "127.0.0.1:9000" {
		t.Fatalf("PORT=9000 addr = %q, want 127.0.0.1:9000", got)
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
	for _, envPort := range []string{"", "9000"} {
		addr := listenAddr(func(k string) string {
			if k == "PORT" {
				return envPort
			}
			return ""
		})
		tcp, err := net.ResolveTCPAddr("tcp", addr)
		if err != nil {
			t.Fatalf("PORT=%q: resolve %q: %v", envPort, addr, err)
		}
		if !tcp.IP.IsLoopback() {
			t.Errorf("PORT=%q: addr = %q, want a loopback address", envPort, addr)
		}
	}

	port := freePort(t)
	p, line := startServer(t, buildServer(t), port)
	if _, _, err := p.awaitAnswer(port, answerWait); err != nil {
		t.Fatal(err)
	}
	code, body := getLogged(t, "http://localhost:"+port, "/todos")
	if code != 200 || body != "[]" {
		t.Fatalf("localhost: got %d %q, want 200 []", code, body)
	}

	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	tried := 0
	for _, a := range addrs {
		ipNet, ok := a.(*net.IPNet)
		if !ok || !ipNet.IP.IsGlobalUnicast() {
			continue
		}
		tried++
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(ipNet.IP.String(), port), time.Second)
		if err == nil {
			conn.Close()
			t.Errorf("network address %d takes connections: anyone on the network can send DELETE /groups/{id} there", tried)
		}
	}
	t.Logf("qa: server logs %q; tried %d network addresses of this machine", line, tried)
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
