# S4 To-do JSON API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A Go `net/http` to-do API that creates, lists and completes tasks in memory, with CI that runs `go vet` and verbose tests (slice S4 of `specs/8-todo-api-and-ios-app/plan.md`).

**Architecture:** One `package main` at the repo root. `store.go` holds a mutex-guarded slice of `Todo`; `server.go` builds an `*http.ServeMux` with method-and-path patterns and the JSON handlers; `main.go` picks the port and serves. Tests drive the mux through `httptest` and log every request/response as a `qa:` line.

**Tech Stack:** Go 1.27 (`go.mod` already says `go 1.27`), standard library, `github.com/rivo/uniseg v0.4.7`.

**Spec:** `specs/8-todo-api-and-ios-app/spec.md` (R3–R13, AC3–AC19; plan slice S4)

## Global Constraints

- `go.mod`: keep `go 1.27`; the only `require` is `github.com/rivo/uniseg` (R3, AC3). No other third-party module, not even in tests.
- Routes on a standard `http.ServeMux` with patterns `POST /todos`, `GET /todos`, `POST /todos/{id}/complete` (R3, AC3).
- Task JSON is exactly `{"id":<int>,"title":"<string>","done":<bool>}` in that key order (R4).
- Title: `strings.TrimSpace`, then 1–200 grapheme clusters by `uniseg.GraphemeClusterCount`; internal line breaks kept; stored trimmed (R5).
- Validation error: `400 {"error":"title must be 1-200 characters"}` for empty, too long, missing, non-string title, or malformed JSON (R5).
- Unknown JSON fields ignored; new task always `done:false` (R6).
- IDs sequential from 1, never reused; a rejected POST does not use up an ID (R7, spec Assumptions).
- `GET /todos`: `200`, oldest first, body exactly `[]` when empty (no trailing newline) (R8, AC12).
- Complete: `200` + task with `done:true`, idempotent; unknown or non-numeric id → `404 {"error":"not found"}` (R9).
- Every response, including errors, has `Content-Type: application/json`. Unmatched path → `404 {"error":"not found"}`. Wrong method on a known path → `405 {"error":"method not allowed"}` (R10). `DELETE /todos/1` and `PATCH /todos/1` → `404 {"error":"not found"}` (AC37 API half).
- Port `8090` by default, `PORT` env overrides; memory only (R11).
- `ci/test.sh` runs `go vet ./...` and `go test -v ./...`; `.github/workflows/ci.yml` runs it on `ubuntu-latest` with `actions/setup-go` (`go-version-file: go.mod`) on every PR, without the "no packages" early exit (R12).
- Every AC test is named `TestAC<n>…` and logs `qa: <METHOD> <path> <request body> → <status> <response body>` via `t.Logf` (R13; spec Assumptions). For a request with no body, the request-body part is omitted: `qa: GET /todos → 200 []`.
- Request `Content-Type` is not checked (the smoke checklist uses `curl -d`, which sends a form content type).

## Review Focus

1. Concurrent `POST /todos` from several clients must still give unique, gap-free IDs and a consistent list → Task 1 adds `TestConcurrentCreatesGetUniqueSequentialIDs` (run under `-race` once locally).
2. JSON with trailing data (`{"title":"x"} {}`), a JSON `null` body, a `null` title, or an array body must be treated as malformed → 400, no task created → Task 2 adds them to the AC9 table.
3. Titles with `<`, `>`, `&` must round-trip readable (`"Tom & Jerry"`, not `&`) → Task 1 encoder uses `SetEscapeHTML(false)`; Task 1 test `TestCreateKeepsHTMLCharactersReadable`.
4. A huge request body must not be read without bound → Task 2 caps the body at 1 MiB with `http.MaxBytesReader`; over the cap → the same 400. Test `TestOversizedBodyIsRejected`.
5. `HEAD /todos`, `GET /todos/1/complete`, `GET /todos/` (trailing slash) must answer JSON (405 / 405 / 404 respectively; HEAD is served by the `GET /todos` pattern per `net/http`) → Task 3 table test `TestAC16…` includes `GET /todos/1/complete` → 405 and `GET /todos/` → 404.

---

### Task 1: Store, create and list (AC4, AC10, AC12)

**Files:**
- Modify: `go.mod` (no change in this task unless `go mod tidy` needs it)
- Create: `store.go`, `server.go`, `api_test.go`, `qa_test.go`

**Interfaces:**
- Produces:
  - `type Todo struct { ID int \`json:"id"\`; Title string \`json:"title"\`; Done bool \`json:"done"\` }` in `store.go`
  - `type store struct` (unexported, mutex + `[]Todo` + `nextID int`), `func newStore() *store`, `func (s *store) add(title string) Todo`, `func (s *store) list() []Todo` (returns a copy, never nil), `func (s *store) complete(id int) (Todo, bool)` (Task 3 implements; may be stubbed absent in Task 1).
  - `func newHandler() *http.ServeMux` in `server.go` — a fresh store per call.
  - `func writeJSON(w http.ResponseWriter, status int, v any)` in `server.go`: sets `Content-Type: application/json`, encodes with `json.Encoder` + `SetEscapeHTML(false)` into a buffer, strips the encoder's trailing `\n`, writes status and bytes.
  - `func writeError(w http.ResponseWriter, status int, msg string)` → `writeJSON(w, status, map[string]string{"error": msg})`.
  - Test helper in `qa_test.go`: `func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder` — builds the request with `httptest.NewRequest`, serves it, and logs `t.Logf("qa: %s %s %s → %d %s", …)` (omit the body part and its space when `body == ""`). Every AC test uses it.

- [ ] **Step 1: Write the failing tests** in `api_test.go`:
  - `TestAC4CreateReturns201AndTask`: fresh `newHandler()`; `POST /todos` body `{"title":"Buy milk"}` → status `201`, body exactly `{"id":1,"title":"Buy milk","done":false}`, header `Content-Type` == `application/json`.
  - `TestAC10UnknownFieldsAreIgnored`: fresh handler; body `{"title":"x","done":true,"id":7}` → `201`, body exactly `{"id":1,"title":"x","done":false}`.
  - `TestAC12EmptyListIsBrackets`: fresh handler; `GET /todos` → `200`, body exactly `[]`, `Content-Type` `application/json`.
  - `TestListReturnsCreatedTasksOldestFirst` (no AC): create "A", "B" → `GET /todos` body exactly `[{"id":1,"title":"A","done":false},{"id":2,"title":"B","done":false}]`.
  - `TestCreateKeepsHTMLCharactersReadable`: body `{"title":"Tom & Jerry <3"}` → `201` body `{"id":1,"title":"Tom & Jerry <3","done":false}`.
  - `TestConcurrentCreatesGetUniqueSequentialIDs`: 50 goroutines each `POST /todos` (use `h.ServeHTTP` directly, not `doRequest`, to avoid 50 qa lines); then `GET /todos` has 50 tasks with IDs exactly 1..50 in order and every POST returned a distinct id.
- [ ] **Step 2:** `go test ./...` → FAIL (undefined `newHandler`).
- [ ] **Step 3: Implement** `store.go` and `server.go`. Register `POST /todos` and `GET /todos` on `http.NewServeMux()`. Decode the POST body into `struct{ Title *string \`json:"title"\` }` with `json.Unmarshal` of the full body; in this task, a nil title or a decode error returns `writeError(w, 400, "title must be 1-200 characters")` (Task 2 completes validation). `add` assigns `nextID+1` under the lock.
- [ ] **Step 4:** `go test ./...` → PASS; also `go test -race -run TestConcurrent ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 5: Commit** `git add store.go server.go api_test.go qa_test.go && git commit -m "S4: create and list tasks over JSON (AC4, AC10, AC12)"`

### Task 2: Title validation (AC5, AC6, AC7, AC8, AC9, AC11)

**Files:**
- Modify: `server.go` (create handler), `go.mod`, create `go.sum`
- Create: `validation_test.go`

**Interfaces:**
- Consumes: `newHandler`, `writeError`, `doRequest`, `store.add` from Task 1.
- Produces: `func validTitle(raw string) (string, bool)` in `server.go` (or `title.go`): returns `strings.TrimSpace(raw)` and whether its `uniseg.GraphemeClusterCount` is in 1..200.

- [ ] **Step 1: Add the dependency**: `go get github.com/rivo/uniseg@v0.4.7` (then `go mod tidy` once it is imported). `go.mod` ends with exactly one `require github.com/rivo/uniseg v0.4.7` line (no `// indirect`).
- [ ] **Step 2: Write the failing tests** in `validation_test.go` (each 400 body must be exactly `{"error":"title must be 1-200 characters"}` with `Content-Type: application/json`):
  - `TestAC5EmptyOrWhitespaceTitleRejected`: bodies `{"title":""}` and `{"title":"   "}` → 400 each; then `GET /todos` body exactly `[]`.
  - `TestAC6TwoHundredCharsAcceptedTwoHundredOneRejected`: `strings.Repeat("a",200)` → 201 (title echoed); 201 × `a` → 400.
  - `TestAC7LengthCountsGraphemeClusters`: 200 × `👍` → 201; 201 × `👍` → 400. Add one more case: 200 × `"👍🏽"` (skin-tone modifier, 2 code points, 1 grapheme) → 201.
  - `TestAC8TitleIsTrimmed`: `{"title":"  Buy milk  "}` → 201 body exactly `{"id":1,"title":"Buy milk","done":false}`; `GET /todos` body contains `"title":"Buy milk"`. Also `{"title":"\tLine 1\nLine 2\n"}` → 201 title `"Line 1\nLine 2"` (internal break kept).
  - `TestAC9MalformedMissingOrNonStringTitleRejected`: table of bodies `{"title":`, `{}`, `{"title":42}`, `{"title":null}`, `null`, `[]`, `{"title":"x"} {}`, `` (empty body) → 400 each; then `GET /todos` body exactly `[]`.
  - `TestAC11IDsAreSequentialAndNotUsedByRejects`: create "A" → id 1, "B" → id 2, `{"title":""}` → 400, "C" → id 3.
  - `TestOversizedBodyIsRejected` (no AC): a body of `{"title":"` + 2 MiB of `a` + `"}` → 400 with the same error body.
- [ ] **Step 3:** `go test ./...` → the new tests FAIL (whitespace/length/trim not enforced).
- [ ] **Step 4: Implement**: wrap `r.Body` with `http.MaxBytesReader(w, r.Body, 1<<20)`; `io.ReadAll`; any read error, `json.Unmarshal` error, or nil `Title` → 400; else `validTitle`; invalid → 400; valid → `store.add(trimmed)` → `201`.
- [ ] **Step 5:** `go test ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 6: Commit** `git add go.mod go.sum server.go validation_test.go && git commit -m "S4: validate titles by trimmed grapheme count (AC5-AC9, AC11)"`

### Task 3: Complete, 404/405 JSON errors, route patterns (AC3, AC13, AC14, AC15, AC16, AC37 API half)

**Files:**
- Modify: `store.go`, `server.go`
- Create: `complete_test.go`, `routes_test.go`

**Interfaces:**
- Consumes: Task 1/2 helpers.
- Produces: `func (s *store) complete(id int) (Todo, bool)`; mux patterns `POST /todos/{id}/complete`, plus method-less `/todos` and `/todos/{id}/complete` (→ 405) and `/` (→ 404).

Routing decision: Go's `ServeMux` answers unmatched paths and wrong methods with `text/plain`. Register, in addition to the three API patterns: `"/todos"` and `"/todos/{id}/complete"` (no method) → `405 {"error":"method not allowed"}` with an `Allow` header (`GET, HEAD, POST` and `POST` respectively); `"/"` → `404 {"error":"not found"}`. The method-specific patterns are more specific, so they win for their methods.

- [ ] **Step 1: Write the failing tests**:
  - `complete_test.go`:
    - `TestAC13ListIsOldestFirstAndDoneKeepsPlace`: create A, B, C; `POST /todos/1/complete` → 200; `GET /todos` body exactly `[{"id":1,"title":"A","done":true},{"id":2,"title":"B","done":false},{"id":3,"title":"C","done":false}]`.
    - `TestAC14CompleteReturnsDoneTaskAndIsIdempotent`: create "Buy milk"; `POST /todos/1/complete` → 200 body exactly `{"id":1,"title":"Buy milk","done":true}`; again → same 200 and body.
    - `TestAC15UnknownOrNonNumericIDReturns404`: `POST /todos/99/complete` and `POST /todos/abc/complete` → 404 body exactly `{"error":"not found"}`, `Content-Type: application/json`. Also `POST /todos/0/complete` and `POST /todos/-1/complete` → 404.
  - `routes_test.go`:
    - `TestAC16EveryResponseIsJSON`: table: `GET /nope` → 404 `{"error":"not found"}`; `DELETE /todos` → 405 `{"error":"method not allowed"}`; `GET /todos/1/complete` → 405 `{"error":"method not allowed"}`; `GET /todos/` → 404 `{"error":"not found"}`; `POST /todos {"title":"x"}` → 201; `POST /todos {"title":""}` → 400. Every row asserts `Content-Type` == `application/json`.
    - `TestAC37DeleteAndPatchTaskReturn404`: `DELETE /todos/1` and `PATCH /todos/1` (after creating task 1) → 404 `{"error":"not found"}`.
    - `TestAC3RoutesUseMethodAndPathPatterns`: for each of `POST /todos`, `GET /todos`, `POST /todos/1/complete`, call `newHandler().Handler(req)` and assert the returned pattern is `POST /todos`, `GET /todos`, `POST /todos/{id}/complete` respectively; then read `go.mod` and assert it has a `go 1.N` line with N ≥ 22 and exactly one required module, `github.com/rivo/uniseg` (parse `require` lines and `require (` blocks by hand; no `x/mod`). Log one `qa:` line per checked pattern (e.g. `qa: POST /todos/1/complete → pattern "POST /todos/{id}/complete"`) and one for go.mod.
- [ ] **Step 2:** `go test ./...` → new tests FAIL.
- [ ] **Step 3: Implement**: `complete` under the lock finds by ID, sets `Done = true`, returns the copy. Handler parses `r.PathValue("id")` with `strconv.Atoi`; error or not found → 404. Register the fallback patterns above.
- [ ] **Step 4:** `go test ./...` → PASS; `go vet ./...` clean.
- [ ] **Step 5: Commit** `git add store.go server.go complete_test.go routes_test.go && git commit -m "S4: complete tasks and JSON 404/405 (AC3, AC13-AC16)"`

### Task 4: Entry point, port, CI script and coverage check (AC17, AC18, AC19)

**Files:**
- Create: `main.go`, `main_test.go`, `ci/test.sh` (executable), `coverage_test.go`
- Modify: `.github/workflows/ci.yml`, `README.md`

**Interfaces:**
- Consumes: `newHandler`, `doRequest`.
- Produces: `func listenAddr(getenv func(string) string) string` in `main.go` → `":8090"` when `getenv("PORT") == ""`, else `":" + port`. `main()` logs `listening on <addr>` and calls `log.Fatal(http.ListenAndServe(listenAddr(os.Getenv), newHandler()))`.

- [ ] **Step 1: Write the failing tests**:
  - `main_test.go`:
    - `TestAC17PortDefaultsTo8090AndPORTOverrides`: `listenAddr` with empty `PORT` → `":8090"`; with `PORT=9000` → `":9000"`. Then bind for real: get a free port (`net.Listen("tcp","127.0.0.1:0")`, read port, close), `getenv` returns it as `PORT`, `net.Listen("tcp", listenAddr(getenv))`, serve `newHandler()` with `http.Serve` in a goroutine (close the listener in `t.Cleanup`), `GET http://127.0.0.1:<port>/todos` → 200 `[]`. Log `qa:` lines for the HTTP call.
    - `TestAC17NothingPersistsAcrossRestart`: server 1 = `httptest.NewServer(newHandler())`; `POST /todos {"title":"Buy milk"}` → 201; close it; server 2 = `httptest.NewServer(newHandler())`; `GET /todos` → 200 `[]`. Log `qa:` lines.
  - `coverage_test.go`:
    - `TestAC18CIRunsVetAndVerboseTests`: read `ci/test.sh`: contains `go vet ./...` and `go test -v ./...` and starts with `#!`; file mode is executable. Read `.github/workflows/ci.yml`: contains `pull_request`, `runs-on: ubuntu-latest`, `actions/setup-go`, `go-version-file: go.mod`, `ci/test.sh`; does not contain `no packages yet`. Log a `qa:` line per file checked.
    - `TestAC19EveryAPIACHasANamedTestThatLogsQA`: parse every `*_test.go` in the package dir with `go/parser`; collect `func TestAC<n>…(t *testing.T)` names; assert each n in 4..17 has at least one; assert every `TestAC…` function body contains a call to `doRequest` or a `t.Logf` whose first argument is a string literal starting with `"qa:`. Log `qa:` with the AC→test mapping.
- [ ] **Step 2:** `go test ./...` → FAIL (no `listenAddr`, no `ci/test.sh`).
- [ ] **Step 3: Implement** `main.go`; `ci/test.sh`:
  ```bash
  #!/usr/bin/env bash
  set -euo pipefail
  cd "$(dirname "$0")/.."
  echo "+ go vet ./..."
  go vet ./...
  echo "+ go test -v ./..."
  go test -v ./...
  ```
  `chmod +x ci/test.sh` (and `git update-index --chmod=+x`). In `ci.yml`: `pull_request:` with no branch filter (every PR), keep `push: branches: [main]`, keep checkout and `actions/setup-go@v5` with `go-version-file: go.mod`, replace the "vet and test" step's script with `run: ci/test.sh`.
  README: how to run (`go run .`, `PORT=9000 go run .`), the three endpoints with one curl example each, memory-only note, CI line updated to `ci/test.sh` (`go vet ./...`, `go test -v ./...`).
- [ ] **Step 4:** `go test ./...` → PASS; `bash ci/test.sh` → exit 0 and prints `+ go vet ./...`, `=== RUN   TestAC4`, `qa:` lines.
- [ ] **Step 5: Commit** `git add main.go main_test.go coverage_test.go ci/test.sh .github/workflows/ci.yml README.md && git commit -m "S4: server entry point, PORT, CI script (AC17-AC19)"`
