# Spec: Upgrade stdlib to v1.27.5 (GO-2026-7037, GO-2026-7038, GO-2026-7039 and 3 more) (#1000001)

## Intent
`govulncheck` found six advisories that affect the Go standard library v1.27.4 used by `relay-pilot-backend`. The PRD gives v1.27.5 as the lowest version that fixes all six. This work moves the backend to that version and changes nothing else. `go.mod` currently says `go 1.27`, with no patch version, so nothing in the repo guarantees a fixed standard library.

## Requirements
- **R1:** `relay-pilot-backend` uses Go standard library v1.27.5 instead of v1.27.4. (source: `prd.md`, "Installed", "Upgrade to" and "What to do")
- **R2:** The upgrade clears all six advisories: GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052. (source: `prd.md`, "Advisories" and "What to do")
- **R3:** CI keeps reading its Go version from `go.mod` through `actions/setup-go`, so it also builds and tests with the upgraded version. (source: `repos/relay-pilot-backend/.github/workflows/ci.yml`; `repos/relay-pilot-backend/coverage_test.go`)
- **R4:** The existing module rules and checks still hold: Go 1.22 or later, `github.com/rivo/uniseg` as the only third-party dependency, and a passing `ci/test.sh`. (source: `repos/relay-pilot-backend/specs/8-todo-api-and-ios-app/spec.md`, R3 and R12; `repos/relay-pilot-backend/routes_test.go`)

## Acceptance criteria
- **AC1 (R1):** The `go` directive in `go.mod` requires at least Go 1.27.5, so an older toolchain cannot build the module.
  - Example: line 3 of `go.mod` changes from `go 1.27` to `go 1.27.5`. With Go 1.27.4 installed and `GOTOOLCHAIN=local`, `go build ./...` fails with an error that `go.mod` requires go >= 1.27.5.
- **AC2 (R1):** The Go toolchain selected in the repo is 1.27.5.
  - Example: with Go 1.27.4 installed, `GOTOOLCHAIN=auto` and network access, `go version` run in the repo root prints `go1.27.5`.
- **AC3 (R2):** `govulncheck`, run with Go 1.27.5 and a current vulnerability database, reports none of the six advisories.
  - Example: the output of `govulncheck -show verbose ./...` in the repo root contains none of `GO-2026-7037`, `GO-2026-7038`, `GO-2026-7039`, `GO-2026-7049`, `GO-2026-7051` or `GO-2026-7052`.
- **AC4 (R3):** The CI workflow still uses `go-version-file: go.mod`, and the job on the upgrade PR runs on Go 1.27.5.
  - Example: the `actions/setup-go` step log on the PR shows Go `1.27.5`, and `.github/workflows/ci.yml` still contains `go-version-file: go.mod`.
- **AC5 (R4):** `ci/test.sh` passes on Go 1.27.5 with no existing test changed, removed or skipped.
  - Example: `ci/test.sh` exits with code 0, and the go.mod check in `routes_test.go` logs `qa: go.mod → go 1.27, requires [github.com/rivo/uniseg]`.
- **AC6 (R4):** The upgrade adds, removes or upgrades no third-party module.
  - Example: `go.mod` still has the single line `require github.com/rivo/uniseg v0.4.7`, and `go.sum` is unchanged.

## Assumptions
- **No answers were available.** No collected questions or answers came with this run, so this spec rests on `prd.md` and the repo alone.
- **Version mismatch:** the PRD says v1.27.4 is installed, but `go.mod` says only `go 1.27`. The assumed explanation is that v1.27.4 was the toolchain in use when `govulncheck` ran.
- **How the version is set:** "stdlib" is not a module that can be listed under `require`; it ships with the Go toolchain. The upgrade is therefore made by setting `go 1.27.5` in `go.mod`. This enforces a minimum version for everyone, and no separate `toolchain` line is needed.
- **Effect on developers:** anyone on an older Go version needs toolchain auto-download enabled or must install Go 1.27.5 or later.
- **Exact target:** the version is v1.27.5, as the PRD asks, even if a newer Go release exists.
- **Advisory data:** the advisory list and the claim that v1.27.5 fixes all six come from the PRD and were not checked independently. AC3 checks them during delivery.
- **Other findings:** advisories not listed in the PRD are out of scope. If `govulncheck` reports any, they are noted on the PR and do not block this work.
- **CI scanning:** adding `govulncheck` to CI is out of scope because the PRD names it only as the tool that found the issue.
- **Expected change:** only `go.mod` should need editing. API behaviour, application code, tests, `ci/test.sh` and `ci.yml` stay as they are.
- **Older docs:** `docs/superpowers/plans/2026-12-07-s4-todo-json-api.md` says to keep `go 1.27`. It is treated as a record of finished work, so this PRD overrides it and the file is not edited.
- **Deployment:** the repo has no Dockerfile or deployment config. Any copy of the server running elsewhere must be rebuilt with Go 1.27.5 and restarted to get the fixes, which is outside this delivery.

## Smoke checklist
- [ ] In the repo root, `go version` prints `go1.27.5`.
- [ ] `govulncheck -show verbose ./...` lists none of the six advisories.
- [ ] The CI run on the PR is green, and its `setup-go` step shows Go 1.27.5.
- [ ] Start the server with `go run .`, then run `curl -i -d '{"title":"Buy milk"}' localhost:8090/todos`; the task is created.
- [ ] `curl -i localhost:8090/todos` lists "Buy milk".
- [ ] `curl -i -X POST localhost:8090/todos/1/complete` marks the task as complete.
- [ ] The PR diff shows only the Go version change in `go.mod`.
