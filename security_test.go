package main

import (
	"bytes"
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// workflowFile is concatenated so that no test file holds the name itself.
const workflowFile = "ci" + ".yml"

func TestSecurityAC12NoTestDependsOnTheWorkflowFile(t *testing.T) {
	const removedTest = "TestUpgradeAC4CIReadsGoVersionFromGoMod"
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no *_test.go files found")
	}
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(src), workflowFile) {
			t.Errorf("%s mentions %s", name, workflowFile)
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == removedTest {
				t.Errorf("%s still declares %s", name, removedTest)
			}
		}
	}
	t.Logf("qa: checked %d test files for the workflow file", len(files))
}

func TestSecurityAC13CIScriptCheckStillFailsWithoutExecuteBit(t *testing.T) {
	tests := []struct {
		name    string
		remove  string // text taken out of ci/test.sh
		mode    os.FileMode
		wantErr string // empty when the run must pass
	}{
		{"unchanged", "", 0o755, ""},
		{"not executable", "", 0o644, "ci/test.sh is not executable"},
		{"no shebang", "#!/usr/bin/env bash\n", 0o755, "ci/test.sh missing"},
		{"no go vet", "go vet ./...", 0o755, "ci/test.sh missing"},
		{"no go test", "go test -v ./...", 0o755, "ci/test.sh missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, "ci"), 0o755); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"go.mod", "go.sum", "coverage_test.go", "ci/test.sh"} {
				b, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				if name == "ci/test.sh" && tt.remove != "" {
					if !strings.Contains(string(b), tt.remove) {
						t.Fatalf("ci/test.sh has no %q to remove", tt.remove)
					}
					b = []byte(strings.ReplaceAll(string(b), tt.remove, ""))
				}
				if err := os.WriteFile(filepath.Join(dir, name), b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Chmod(filepath.Join(dir, "ci/test.sh"), tt.mode); err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command("go", "test", "-count=1", "-run", "^TestAC18CIRunsVetAndVerboseTests$", ".")
			cmd.Dir = dir
			out, err := cmd.CombinedOutput()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("script check failed: %v\n%s", err, out)
				}
				t.Logf("qa: script check passes with mode %v", tt.mode)
				return
			}
			if err == nil {
				t.Fatalf("script check passed, want failure with %q\n%s", tt.wantErr, out)
			}
			if !strings.Contains(string(out), tt.wantErr) {
				t.Fatalf("script check output lacks %q: %v\n%s", tt.wantErr, err, out)
			}
			t.Logf("qa: script check fails with %q", tt.wantErr)
		})
	}
}

func TestSecurityAC14ReadmeCISectionDescribesTheScript(t *testing.T) {
	b, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	readme := string(b)
	if strings.Contains(readme, workflowFile) {
		t.Errorf("README.md mentions %s", workflowFile)
	}
	_, section, ok := strings.Cut(readme, "\n## CI\n")
	if !ok {
		t.Fatal("README.md has no CI section")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	for _, want := range []string{"ci/test.sh", "go vet ./...", "go test -v ./..."} {
		if !strings.Contains(section, want) {
			t.Errorf("README.md CI section lacks %q", want)
		}
	}
	if strings.Contains(section, "pull request") {
		t.Error("README.md CI section mentions pull request runs")
	}
	t.Logf("qa: README.md CI section: %s", strings.TrimSpace(section))
}

func TestSecurityAC4NewServerSetsAddressHandlerAndTimeouts(t *testing.T) {
	h := newHandler()
	srv := newServer(":8090", h)
	if srv.Addr != ":8090" {
		t.Errorf("Addr = %q, want :8090", srv.Addr)
	}
	if srv.Handler != h {
		t.Errorf("Handler = %v, want the handler passed in", srv.Handler)
	}
	for _, tt := range []struct {
		name      string
		got, want time.Duration
	}{
		{"ReadHeaderTimeout", srv.ReadHeaderTimeout, 10 * time.Second},
		{"ReadTimeout", srv.ReadTimeout, 30 * time.Second},
		{"WriteTimeout", srv.WriteTimeout, 30 * time.Second},
		{"IdleTimeout", srv.IdleTimeout, 120 * time.Second},
	} {
		if tt.got != tt.want {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
	t.Logf("qa: server on %s: read header %v, read %v, write %v, idle %v",
		srv.Addr, srv.ReadHeaderTimeout, srv.ReadTimeout, srv.WriteTimeout, srv.IdleTimeout)
}

func TestSecurityAC9ConfiguredServerAnswersOverTheNetwork(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	addr := ln.Addr().String()
	h := newHandler()
	srv := newServer(addr, h)
	if srv.Addr != addr {
		t.Errorf("Addr = %q, want %q", srv.Addr, addr)
	}
	if srv.Handler != h {
		t.Errorf("Handler = %v, want the handler passed in", srv.Handler)
	}
	for name, d := range map[string]time.Duration{
		"ReadHeaderTimeout": srv.ReadHeaderTimeout,
		"ReadTimeout":       srv.ReadTimeout,
		"WriteTimeout":      srv.WriteTimeout,
		"IdleTimeout":       srv.IdleTimeout,
	} {
		if d <= 0 {
			t.Errorf("%s = %v, want > 0", name, d)
		}
	}

	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	code, body := getLogged(t, "http://"+addr, "/todos")
	if code != 200 || body != "[]" {
		t.Fatalf("got %d %q, want 200 []", code, body)
	}
	t.Logf("qa: configured server answered GET /todos → %d %s", code, body)
}

func TestSecurityAC1MainStartsTheConfiguredServer(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	direct := map[string]bool{
		"ListenAndServe": true, "ListenAndServeTLS": true, "Serve": true, "ServeTLS": true,
	}
	mainCallsNewServer := false
	for _, d := range f.Decls {
		fn, isFunc := d.(*ast.FuncDecl)
		inMain := isFunc && fn.Recv == nil && fn.Name.Name == "main"
		ast.Inspect(d, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			switch fun := call.Fun.(type) {
			case *ast.Ident:
				if inMain && fun.Name == "newServer" {
					mainCallsNewServer = true
				}
			case *ast.SelectorExpr:
				if pkg, ok := fun.X.(*ast.Ident); ok && pkg.Name == "http" && direct[fun.Sel.Name] {
					t.Errorf("%s: calls http.%s", fset.Position(call.Pos()), fun.Sel.Name)
				}
			}
			return true
		})
	}
	if !mainCallsNewServer {
		t.Error("main does not call newServer")
	}
	t.Logf("qa: main.go: main calls newServer = %v", mainCallsNewServer)
}

// processWait limits each wait on a server process.
const processWait = 10 * time.Second

// processLog collects the log of a running server and delivers its first line.
type processLog struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	firstLine chan string // buffered, receives one line
	delivered bool
}

func (l *processLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf.Write(p)
	if !l.delivered {
		if line, _, ok := strings.Cut(l.buf.String(), "\n"); ok {
			l.firstLine <- line
			l.delivered = true
		}
	}
	return len(p), nil
}

func (l *processLog) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.buf.String()
}

// serverProcess is a running server binary. exited is closed once it has ended
// and its whole log has been read.
type serverProcess struct {
	cmd    *exec.Cmd
	log    *processLog
	exited chan struct{}
}

// buildServer builds the server and returns the path of the binary.
func buildServer(t *testing.T) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	bin := filepath.Join(t.TempDir(), "server")
	if b, err := exec.CommandContext(ctx, "go", "build", "-buildvcs=false", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, b)
	}
	return bin
}

// startServer runs bin with PORT set to port, or without PORT when port is
// empty, and returns the process and its first log line.
func startServer(t *testing.T, bin, port string) (*serverProcess, string) {
	t.Helper()
	p := &serverProcess{
		cmd:    exec.Command(bin),
		log:    &processLog{firstLine: make(chan string, 1)},
		exited: make(chan struct{}),
	}
	p.cmd.Env = []string{}
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "PORT=") {
			p.cmd.Env = append(p.cmd.Env, kv)
		}
	}
	if port != "" {
		p.cmd.Env = append(p.cmd.Env, "PORT="+port)
	}
	p.cmd.Stderr = p.log
	if err := p.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() {
		p.cmd.Wait() // the result stays in cmd.ProcessState
		close(p.exited)
	}()
	t.Cleanup(func() {
		p.cmd.Process.Kill()
		p.waitExit(t)
	})

	select {
	case line := <-p.log.firstLine:
		return p, line
	case <-time.After(processWait):
		t.Fatalf("no log line within %v, log: %q", processWait, p.log)
		return nil, ""
	}
}

// waitExit waits until the process has ended and reports whether it did in time.
func (p *serverProcess) waitExit(t *testing.T) bool {
	t.Helper()
	select {
	case <-p.exited:
		return true
	case <-time.After(processWait):
		t.Errorf("server still running after %v, log: %q", processWait, p.log)
		return false
	}
}

func TestSecurityAC2DefaultPortIs8090(t *testing.T) {
	_, line := startServer(t, buildServer(t), "")
	if !strings.HasSuffix(line, "listening on :8090") {
		t.Fatalf("first log line = %q, want it to end with %q", line, "listening on :8090")
	}
	t.Logf("qa: server without PORT logs %q", line)
}

func TestSecurityAC2StartFailureIsLoggedAndExits(t *testing.T) {
	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	p, _ := startServer(t, buildServer(t), port)
	if !p.waitExit(t) {
		t.FailNow()
	}
	code, out := p.cmd.ProcessState.ExitCode(), p.log.String()
	if code <= 0 {
		t.Errorf("exit code = %d, want a non-zero exit", code)
	}
	for _, want := range []string{"listening on :" + port + "\n", "address already in use"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q: %q", want, out)
		}
	}
	t.Logf("qa: server on a taken port exits with %d and logs %q", code, out)
}

func TestSecurityAC3PORTOverridesTheDefault(t *testing.T) {
	probe, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(probe.Addr().String())
	probe.Close()
	if err != nil {
		t.Fatal(err)
	}

	p, line := startServer(t, buildServer(t), port)
	if want := "listening on :" + port; !strings.HasSuffix(line, want) {
		t.Fatalf("first log line = %q, want it to end with %q", line, want)
	}

	// The server logs its address before it binds, so retry until it connects.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:"+port+"/todos", nil)
	if err != nil {
		t.Fatal(err)
	}
	var resp *http.Response
	for {
		resp, err = http.DefaultClient.Do(req)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			t.Fatalf("GET /todos: %v, log: %q", err, p.log)
		}
		time.Sleep(20 * time.Millisecond)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || string(body) != "[]" {
		t.Fatalf("got %d %q, want 200 []", resp.StatusCode, body)
	}
	t.Logf("qa: PORT=%s: GET /todos → %d %s", port, resp.StatusCode, body)
}
