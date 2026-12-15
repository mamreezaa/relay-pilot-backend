# S1 Upgrade stdlib to v1.27.5 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Require Go 1.27.5 so the backend is built with a standard library that fixes six advisories (slice S1).

**Architecture:** The standard library ships with the toolchain, so the upgrade is the `go` directive in `go.mod`. CI follows it through `go-version-file: go.mod`. One new test file pins the result.

**Tech Stack:** Go 1.27.5, standard library, `github.com/rivo/uniseg v0.4.7`.

**Spec:** `specs/1000001-upgrade-stdlib-to-v1275-go20267037-go20267038-go20267039-and-3-more/spec.md`

## Global Constraints

- `go.mod` says `go 1.27.5`, with no `toolchain` line (R1, Assumptions).
- `go.mod` keeps the single line `require github.com/rivo/uniseg v0.4.7`; `go.sum` is unchanged (AC6).
- The only existing file that changes is `go.mod`. No existing test is changed, removed or skipped (AC5); application code, `ci/test.sh` and `.github/workflows/ci.yml` stay as they are.
- `govulncheck` is not added to CI, to `ci/test.sh`, or as a dependency (Assumptions, AC6). Tests need no network.
- New tests are named `TestUpgradeAC<n>…`, never `TestAC<n>…`: `coverage_test.go` counts `TestAC<n>` names as tests for the ACs of spec 8.
- Each new test logs one `qa: ` line with `t.Logf`, as the existing tests do.

## Review Focus

- A later Go release (e.g. 1.27.6 or 1.28) builds the module: the version tests still pass, because 1.27.5 is a minimum.
- A `toolchain` line is added later and selects another version: the AC2 test fails.
- A hard-coded `go-version:` is added to `ci.yml`, overriding `go.mod`: the AC4 test fails.

### Task 1: Require Go 1.27.5

**Files:**
- Modify: `go.mod:3`
- Test: `upgrade_test.go` (create, `package main`)

**Interfaces:**
- Consumes: nothing
- Produces: nothing used by later tasks

- [ ] **Step 1: Write the tests** in `upgrade_test.go`, standard library only. Compare versions with `go/version`. Share one small helper that returns the fields of each non-comment, non-blank `go.mod` line.
  - `TestUpgradeAC1GoDirectiveRequires1275`: there is exactly one `go` directive, and `version.Compare("go"+directive, "go1.27.5") >= 0`.
  - `TestUpgradeAC2ToolchainIsAtLeast1275`: `runtime.Version()` is at least `go1.27.5` (take the first field, in case an experiment suffix follows), and `go.mod` has no `toolchain` directive.
  - `TestUpgradeAC3ToolchainFixesAllSixAdvisories`: table of `GO-2026-7037`, `GO-2026-7038`, `GO-2026-7039`, `GO-2026-7049`, `GO-2026-7051`, `GO-2026-7052`, each with `fixed: "go1.27.5"`; `runtime.Version()` is at least `fixed` for each. A comment says that the fixed versions come from vuln.go.dev and that the scan itself is run by hand, because `govulncheck` in CI is out of scope.
  - `TestUpgradeAC4CIReadsGoVersionFromGoMod`: `.github/workflows/ci.yml` has a line that is exactly `go-version-file: go.mod` after trimming, and no line that starts with `go-version:` after trimming.
  - `TestUpgradeAC5CIRunsEveryTestUnfiltered`: the non-blank, non-comment lines of `ci/test.sh` include `set -euo pipefail`, `go vet ./...` and `go test -v ./...` exactly (so no `-run`, `-skip` or `-short`), and no `*_test.go` file calls a `Skip`, `Skipf` or `SkipNow` method (check with `go/ast`, so strings and comments do not count).
  - `TestUpgradeAC6NoThirdPartyModuleChanged`: the `go.mod` directives other than `module` and `go` are exactly one, `require github.com/rivo/uniseg v0.4.7`; `go.sum` is exactly its two current lines.

- [ ] **Step 2: Run them and see the version tests fail**

Run: `go test -run TestUpgrade -v ./...` (Go 1.27.4 is installed)
Expected: AC1, AC2 and AC3 FAIL because of 1.27 / go1.27.4. AC4, AC5 and AC6 PASS: they guard things that must not change.

- [ ] **Step 3: Set the version**

Run: `go mod edit -go=1.27.5`, then `go mod tidy`. `git diff` shows one changed line in `go.mod` and nothing in `go.sum`.

- [ ] **Step 4: Verify**

- `go version` prints `go1.27.5`.
- `GOTOOLCHAIN=go1.27.4 go build ./...` fails with `go.mod requires go >= 1.27.5`.
- `ci/test.sh` exits 0, and its output has `qa: go.mod → go 1.27, requires [github.com/rivo/uniseg]`.

- [ ] **Step 5: Commit** `go.mod` and `upgrade_test.go` as `S1: Upgrade stdlib to v1.27.5 (#1000001)`.
