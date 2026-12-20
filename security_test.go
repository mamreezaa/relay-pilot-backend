package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

// freePort returns a port that was free on 127.0.0.1 a moment ago. Nothing
// listens on it any more.
func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	_, port, err := net.SplitHostPort(ln.Addr().String())
	ln.Close()
	if err != nil {
		t.Fatal(err)
	}
	return port
}

// answerWait limits the wait for the first answer of a server.
const answerWait = 5 * time.Second

// awaitAnswer repeats GET /todos on port until it is answered. It returns an
// error with the process log when limit passes or the process has exited.
func (p *serverProcess) awaitAnswer(port string, limit time.Duration) (status int, body string, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	go func() {
		select {
		case <-p.exited:
			cancel() // ends a request that is still waiting
		case <-ctx.Done():
		}
	}()

	for {
		status, body, err = getTodos(ctx, port)
		pause := 20 * time.Millisecond
		if err == nil {
			// The server logs its address before it binds, so the answer can come
			// from another process while this one is about to fail its own bind.
			pause = 100 * time.Millisecond
		}
		select {
		case <-p.exited:
			return 0, "", fmt.Errorf("no answer on port %s: server exited, log: %q", port, p.log)
		case <-time.After(pause):
		}
		if err == nil {
			return status, body, nil
		}
		if ctx.Err() != nil {
			return 0, "", fmt.Errorf("no answer on port %s within %v: %w, log: %q", port, limit, err, p.log)
		}
	}
}

// getTodos sends one GET /todos to port and returns the status and the body.
func getTodos(ctx context.Context, port string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:"+port+"/todos", nil)
	if err != nil {
		return 0, "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), err
}

// startOnTakenPort starts a server, waits until it answers, and then starts a
// second one on the same port.
func startOnTakenPort(t *testing.T) (first, second *serverProcess, port string) {
	t.Helper()
	bin := buildServer(t)
	port = freePort(t)
	first, _ = startServer(t, bin, port)
	status, body, err := first.awaitAnswer(port, answerWait)
	if err != nil {
		t.Fatalf("first server: %v", err)
	}
	if status != 200 {
		t.Fatalf("first server: got %d %q, want 200, log: %q", status, body, first.log)
	}
	second, _ = startServer(t, bin, port)
	return first, second, port
}

func TestSecurityAC2DefaultPortIs8090(t *testing.T) {
	_, line := startServer(t, buildServer(t), "")
	if !strings.HasSuffix(line, "listening on 127.0.0.1:8090") {
		t.Fatalf("first log line = %q, want it to end with %q", line, "listening on 127.0.0.1:8090")
	}
	t.Logf("qa: server without PORT logs %q", line)
}

func TestSecurityAC2StartFailureIsLoggedAndExits(t *testing.T) {
	_, second, port := startOnTakenPort(t)
	if !second.waitExit(t) {
		t.FailNow()
	}
	code, out := second.cmd.ProcessState.ExitCode(), second.log.String()
	if code <= 0 {
		t.Errorf("exit code = %d, want a non-zero exit", code)
	}
	for _, want := range []string{"listening on 127.0.0.1:" + port + "\n", "address already in use"} {
		if !strings.Contains(out, want) {
			t.Errorf("log lacks %q: %q", want, out)
		}
	}
	t.Logf("qa: server on a taken port exits with %d and logs %q", code, out)
}

func TestSecurityAC3PORTOverridesTheDefault(t *testing.T) {
	port := freePort(t)
	p, line := startServer(t, buildServer(t), port)
	if want := "listening on 127.0.0.1:" + port; !strings.HasSuffix(line, want) {
		t.Fatalf("first log line = %q, want it to end with %q", line, want)
	}

	status, body, err := p.awaitAnswer(port, answerWait)
	if err != nil {
		t.Fatalf("GET /todos: %v", err)
	}
	if status != 200 || body != "[]" {
		t.Fatalf("got %d %q, want 200 []", status, body)
	}
	t.Logf("qa: PORT=%s: GET /todos → %d %s", port, status, body)
}

func TestSecurityAC20FreePortIsReleasedAC2(t *testing.T) {
	port := freePort(t)
	ln, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		t.Fatalf("port %s is still taken: %v", port, err)
	}
	ln.Close()
	t.Logf("qa: port %s is free after freePort", port)
}

func TestSecurityAC21SecondServerOnATakenPortAC3_AC4_AC5(t *testing.T) {
	first, second, port := startOnTakenPort(t)
	if !second.waitExit(t) {
		t.FailNow()
	}

	select {
	case <-first.exited:
		t.Fatalf("first server exited, log: %q", first.log)
	default:
	}
	status, body, err := first.awaitAnswer(port, answerWait)
	if err != nil || status != 200 || body != "[]" {
		t.Errorf("first server: got %d %q, error %v, want 200 []", status, body, err)
	}

	code, out := second.cmd.ProcessState.ExitCode(), second.log.String()
	if code != 1 {
		t.Errorf("second server: exit code = %d, want 1", code)
	}
	for _, want := range []string{
		"listening on 127.0.0.1:" + port + "\n",
		"listen tcp 127.0.0.1:" + port + ": bind: address already in use",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("second server: log lacks %q: %q", want, out)
		}
	}

	// The first server answers on this port, but the second one has exited.
	_, _, exitedErr := second.awaitAnswer(port, answerWait)
	if exitedErr == nil || !strings.Contains(exitedErr.Error(), "address already in use") {
		t.Errorf("exited server: got error %v, want one with its log", exitedErr)
	}

	// This listener takes connections but never answers a request.
	silent, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { silent.Close() })
	_, silentPort, err := net.SplitHostPort(silent.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, _, limitErr := first.awaitAnswer(silentPort, 200*time.Millisecond)
	elapsed := time.Since(start)
	if limitErr == nil || !strings.Contains(limitErr.Error(), "listening on 127.0.0.1:"+port) {
		t.Errorf("silent port: got error %v, want one with the server log", limitErr)
	}
	if elapsed > answerWait/2 {
		t.Errorf("silent port: gave up after %v, want about 200ms", elapsed)
	}
	t.Logf("qa: first server answers %d %s; second exits with %d; exited: %v; silent port after %v: %v",
		status, body, code, exitedErr, elapsed.Round(time.Millisecond), limitErr)
}

// wildcardListens parses src and counts its net.Listen calls. found has one
// entry, starting with the file and line, for each call whose address is a
// string literal with an empty host or the host 0.0.0.0.
func wildcardListens(filename, src string) (found []string, calls int, err error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filename, src, 0)
	if err != nil {
		return nil, 0, err
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Listen" {
			return true
		}
		if pkg, ok := sel.X.(*ast.Ident); !ok || pkg.Name != "net" {
			return true
		}
		calls++
		if len(call.Args) < 2 {
			return true
		}
		lit, ok := call.Args[1].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		addr, unquoteErr := strconv.Unquote(lit.Value)
		if unquoteErr != nil {
			err = unquoteErr
			return false
		}
		host, _, splitErr := net.SplitHostPort(addr)
		if splitErr != nil {
			host = addr // an address without a port
		}
		if host == "" || host == "0.0.0.0" {
			found = append(found, fmt.Sprintf("%s: net.Listen on all interfaces: %s", fset.Position(call.Pos()), lit.Value))
		}
		return true
	})
	return found, calls, err
}

func TestSecurityAC22WildcardListenIsReportedAC7(t *testing.T) {
	// The call is on line 6 of this source.
	const source = `package sample

import "net"

func listen(port string) (net.Listener, error) {
	return net.Listen("tcp", %s)
}
`
	const prefix = "sample.go:6:"
	for _, tt := range []struct {
		addr string // Go expression for the address
		want bool   // whether the call is reported
	}{
		{`":0"`, true},
		{`"0.0.0.0:0"`, true},
		{"`:0`", true},
		{`""`, true},
		{`"0.0.0.0"`, true},
		{`"127.0.0.1:0"`, false},
		{`"localhost:0"`, false},
		{`listenAddr(getenv)`, false},
		{`"127.0.0.1:"+port`, false},
	} {
		t.Run(tt.addr, func(t *testing.T) {
			found, calls, err := wildcardListens("sample.go", fmt.Sprintf(source, tt.addr))
			if err != nil {
				t.Fatal(err)
			}
			if calls != 1 {
				t.Errorf("calls = %d, want 1", calls)
			}
			if !tt.want {
				if len(found) != 0 {
					t.Errorf("found = %q, want nothing", found)
				}
				return
			}
			if len(found) != 1 {
				t.Fatalf("found = %q, want one entry", found)
			}
			if !strings.HasPrefix(found[0], prefix) || !strings.Contains(found[0], tt.addr) {
				t.Errorf("found %q, want it to start with %q and name %s", found[0], prefix, tt.addr)
			}
		})
	}

	found, calls, err := wildcardListens("sample.go", "package sample\n")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 0 || len(found) != 0 {
		t.Errorf("source without net.Listen: got %d calls, found %q, want none", calls, found)
	}
	t.Logf("qa: a source without net.Listen has %d calls", calls)
}

func TestSecurityAC19NoWildcardListenAC1_AC6(t *testing.T) {
	const name = "security_test.go"
	src, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	found, calls, err := wildcardListens(name, string(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Error(f)
	}
	if calls == 0 {
		t.Errorf("%s has no call to net.Listen", name)
	}
	t.Logf("qa: %s: looked at %d net.Listen calls", name, calls)
}

func TestSecurityAC23RepoRulesStillHoldAC8_AC9_AC10_AC11_AC12_AC13(t *testing.T) {
	t.Run("AC8 test names, qa lines and no skips", TestSecurityAC18EveryNewTestLogsQAAndNeverSkips)
	t.Run("AC9 no suppression comments", TestSecurityAC11NoSuppressionComments)
	t.Run("AC10 server addresses", func(t *testing.T) {
		bin := buildServer(t)
		for _, tt := range []struct{ port, want string }{
			{"", "listening on 127.0.0.1:8090"},
			{"9000", "listening on 127.0.0.1:9000"},
		} {
			// The line is logged before the bind, so a taken port does not matter.
			_, line := startServer(t, bin, tt.port)
			if !strings.HasSuffix(line, tt.want) {
				t.Errorf("PORT=%q: first log line = %q, want it to end with %q", tt.port, line, tt.want)
			}
		}
	})
	t.Run("AC11 CI script", TestSecurityAC15CIScriptReportsFailures)
	t.Run("AC12 go.mod and go.sum", TestUpgradeAC6NoThirdPartyModuleChanged)
	t.Run("AC12 imports", func(t *testing.T) {
		f, err := parser.ParseFile(token.NewFileSet(), "security_test.go", nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatal(err)
			}
			if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
				t.Errorf("security_test.go imports %s", path)
			}
		}
	})
	t.Run("AC13 default and overridden address", TestAC17PortDefaultsTo8090AndPORTOverrides)
	t.Run("AC13 listen through listenAddr", func(t *testing.T) {
		src, err := os.ReadFile("main_test.go")
		if err != nil {
			t.Fatal(err)
		}
		const want = `ln, err := net.Listen("tcp", listenAddr(getenv))`
		if !strings.Contains(string(src), want) {
			t.Errorf("main_test.go lacks %q", want)
		}
	})
	t.Logf("qa: checked the repo rules of AC8 to AC13")
}
