package main

import (
	"debug/buildinfo"
	"go/version"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// builtServerGo builds the server and returns the Go version recorded in the
// built file.
func builtServerGo(t *testing.T) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "server")
	if b, err := exec.Command("go", "build", "-buildvcs=false", "-o", out, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, b)
	}
	info, err := buildinfo.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	f := strings.Fields(info.GoVersion)
	if len(f) == 0 {
		t.Fatalf("built file has empty Go version: %q", info.GoVersion)
	}
	return f[0]
}

func TestBuildAC1ServerBuildsWithGo1275(t *testing.T) {
	bv := builtServerGo(t)
	if !version.IsValid(bv) {
		t.Fatalf("built Go version %q is not valid", bv)
	}
	if version.Compare(bv, wantGo) < 0 {
		t.Fatalf("server built with %s, older than %s", bv, wantGo)
	}
	t.Logf("qa: server built with %s >= %s", bv, wantGo)
}

func TestBuildAC2ServerHasFixesForAllSixAdvisories(t *testing.T) {
	if len(advisories) != 6 {
		t.Fatalf("want 6 advisories, got %d", len(advisories))
	}
	bv := builtServerGo(t)
	for _, a := range advisories {
		if version.Compare(bv, a.fixed) < 0 {
			t.Errorf("%s: server built with %s, older than fixed %s", a.id, bv, a.fixed)
		}
	}
	t.Logf("qa: server built with %s covers fixes for %d advisories", bv, len(advisories))
}
