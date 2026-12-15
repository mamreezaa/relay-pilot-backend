# S2 Groups API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Go API creates and lists groups, and every task carries a `groupId` (slice S2 of `specs/13-todo-groups/plan.md`).

**Architecture:** Groups live in the existing `store`, under its one mutex, with their own ID counter, so the duplicate check and the insert are atomic. `server.go` gains `POST /groups`, `GET /groups` and a 405 fallback. `Todo` gains a nullable `groupId`; the request's `groupId` is decoded separately from the title so the title error always comes first.

**Tech Stack:** Go 1.27.5, standard library, `github.com/rivo/uniseg v0.4.7`.

**Spec:** `specs/13-todo-groups/spec.md` (R9-R12, the backend half of R18-R20, AC80-AC90)

## Global Constraints

- `go.mod` and `go.sum` do not change (R18).
- Group JSON is exactly `{"id":<int>,"name":"<string>"}`. Task JSON is exactly `{"id":…,"title":…,"done":…,"groupId":<int or null>}`, in that key order, in every response (R9, R11).
- Group name: `strings.TrimSpace`, then 1-50 grapheme clusters by `uniseg.GraphemeClusterCount`. Stored trimmed, case kept (R9).
- `400 {"error":"group name must be 1-50 characters"}` for an empty, too long, missing or non-string name, malformed JSON, or a body over 1 MiB (R9, Assumptions).
- `409 {"error":"group already exists"}` for a name already used, ignoring case but not accents, with no locale rules: `strings.EqualFold` (R9, Assumptions).
- Group IDs are sequential from 1, separate from task IDs; a rejected request uses no ID (R9).
- The duplicate check and the insert happen under one lock (R9).
- `GET /groups`: `200`, oldest first, `[]` when empty (R10).
- Wrong method on `/groups`: JSON `405 {"error":"method not allowed"}` with `Allow: GET, HEAD, POST`. Other paths under `/groups`: JSON `404 {"error":"not found"}` (R9).
- `POST /todos` `groupId`: left out or `null` means no group. Any other value that names no group, including a non-integer, returns `400 {"error":"group not found"}`. The title error wins when both are bad. A rejected request creates no task and uses no ID (R11).
- Memory only (R12).
- Every new AC test is named `TestAC<n>…`, and its own body calls `doRequest` or `t.Logf("qa: …")` directly; `TestAC19…` checks this. Log format: `qa: <METHOD> <path> <body> → <status> <response>` (R19).
- In signed-off tests, change only the expected task JSON, in place, and only in: AC4, AC6, AC8, AC10, AC11, AC13, AC14, `TestListReturnsCreatedTasksOldestFirst`, `TestCreateKeepsHTMLCharactersReadable` (R20). Every other existing test passes unchanged.
- No test may call `t.Skip` (`TestUpgradeAC5…` checks this).

## Review Focus

1. A `groupId` of an odd shape (`0`, `-1`, `1.5`, `true`, `[1]`, `{}`, a number too big for an int) gives 'group not found', not a title error or a 500 → Task 2, rows in the AC89 table.
2. A `null` body, an array body, a `null` name or trailing data on `POST /groups` is a bad name → Task 1, rows in the AC81 table.
3. Case is ignored outside ASCII too: `École` and then `ÉCOLE` is a duplicate → Task 1, in the AC82 test.
4. A group name with `&` or `<` comes back readable → Task 1, `TestGroupNameKeepsHTMLCharactersReadable`.
5. A huge `POST /groups` body is capped and rejected → Task 1, `TestOversizedGroupBodyIsRejected`.

---

### Task 1: The `/groups` endpoints (AC80-AC86, AC90)

**Files:**
- Modify: `store.go`, `server.go`
- Create: `groups_test.go`

**Interfaces:**
- Consumes (existing test helpers): `doRequest(t, h, method, path, body) *httptest.ResponseRecorder` and `clip` in `qa_test.go`; `getLogged(t, url, path) (int, string)` in `main_test.go`.
- Produces:
  - `type Group struct { ID int; Name string }` with JSON keys `id`, `name`, in `store.go`
  - `func (s *store) addGroup(name string) (Group, bool)`: false when the name is taken; check and insert under one lock
  - `func (s *store) listGroups() []Group`: a copy, oldest first, never nil
  - `func validGroupName(raw string) (string, bool)` in `server.go`, next to `validTitle`
  - store fields `groups []Group`, `nextGroupID int`
  - test constants `groupNameErr`, `groupExistsErr` in `groups_test.go`

- [ ] **Step 1: Write the failing tests in `groups_test.go`**

| Test | Steps and exact expectations (fresh `newHandler()` each) |
|---|---|
| `TestAC80CreateGroupReturns201AndTrimmedGroup` | `POST /groups` `{"name":"  Groceries  ","id":7}` → 201, `{"id":1,"name":"Groceries"}`, `Content-Type: application/json` |
| `TestAC81BadGroupNameRejected` | Each of `{"name":""}`, `{"name":"   "}`, `{}`, `{"name":42}`, `{"name":null}`, `{"name":`, `null`, `[]`, `{"name":"x"} {}`, an empty body, and 51 x `👍` → 400, `{"error":"group name must be 1-50 characters"}`, JSON content type. Then `GET /groups` → `[]`. Then 50 x `👍` → 201 with the whole name in the body |
| `TestAC82DuplicateGroupNameReturns409` | `Groceries` → 201; ` groceries ` → 409, `{"error":"group already exists"}`, JSON content type; `Cafe` → 201; `Café` → 201; `École` → 201; `ÉCOLE` → 409 |
| `TestAC83GroupIDsAreSequentialAndSeparateFromTaskIDs` | `Groceries` → ID 1; `` → 400; `groceries` → 409; `Work` → exactly `{"id":2,"name":"Work"}`; `POST /todos` `{"title":"Buy milk"}` → 201 and the decoded `id` is 1 |
| `TestAC84ConcurrentSameNameCreatesOneGroup` | 50 goroutines, released together by closing a channel, each `POST /groups` `{"name":"Groceries"}` through `h.ServeHTTP`. Count statuses: exactly one 201 and 49 `409`. Log one `qa:` line per response from the test goroutine after `wg.Wait()`. Then `doRequest` `GET /groups` → `[{"id":1,"name":"Groceries"}]` |
| `TestAC85WrongMethodAndUnknownGroupPathReturnJSON` | `DELETE`, `PUT`, `PATCH` `/groups` → 405, `{"error":"method not allowed"}`, `Allow` = `GET, HEAD, POST`. `GET /groups/1`, `GET /groups/`, `POST /groups/1` → 404, `{"error":"not found"}`. All with the JSON content type |
| `TestAC86GroupListIsOldestFirstAndBracketsWhenEmpty` | `GET /groups` → 200 `[]`; after `Groceries` and `Work` → 200 `[{"id":1,"name":"Groceries"},{"id":2,"name":"Work"}]`; JSON content type both times |
| `TestAC90GroupsDoNotSurviveRestart` | Same shape as `TestAC17NothingPersistsAcrossRestart`: an `httptest.NewServer(newHandler())`, `POST /groups` `{"name":"Groceries"}` → 201, logged as `qa:` directly in the test body; `getLogged` `/groups` shows the group; close; a second server; `getLogged` `/groups` → 200 `[]` |
| `TestGroupNameKeepsHTMLCharactersReadable` | `{"name":"Home & <Garden>"}` → 201 `{"id":1,"name":"Home & <Garden>"}` |
| `TestOversizedGroupBodyIsRejected` | a name of `2<<20` x `a` → 400 with the name error. The name must be padded so only the cap can reject it: use `{"name":"x","pad":"<2<<20 x a>"}` |

- [ ] **Step 2: Run `go test ./... -run 'Group|AC8[0-6]|AC90'`.** Expected: FAIL, the requests answer 404 (no `/groups` route).

- [ ] **Step 3: Implement the store methods and the handlers.** `POST /groups` reads the body the same way as `POST /todos` (`http.MaxBytesReader`, 1 MiB, `json.Unmarshal` into a struct with `Name *string`). Share the body-reading code between the two handlers if it would otherwise be copied. Add the method-less `/groups` fallback beside the existing ones; the `/` handler already gives the 404s.

- [ ] **Step 4: Run `go vet ./...`, `go test ./...` and, once, `go test -race ./...`.** Expected: PASS, with every existing test unchanged.

- [ ] **Step 5: Commit** `feat: create and list groups over HTTP (AC80-AC86, AC90)`

---

### Task 2: `groupId` on tasks (AC87-AC89) and the README

**Files:**
- Modify: `store.go`, `server.go`, `README.md`
- Modify (expected JSON only): `api_test.go`, `validation_test.go`, `complete_test.go`
- Create: `task_group_test.go`

**Interfaces:**
- Consumes from Task 1: `Group`, store field `groups []Group`, `POST /groups`.
- Produces:
  - `Todo` gains a last field `GroupID *int` with JSON key `groupId` and no `omitempty`
  - `func (s *store) add(title string, groupID *int) (Todo, bool)`: false, with nothing stored and no ID used, when `groupID` is non-nil and names no group; check and insert under one lock
  - `func parseGroupID(raw json.RawMessage) (id *int, ok bool)` in `server.go`: absent or `null` → `nil, true`; an integer → its pointer, `true`; anything else → `nil, false`

- [ ] **Step 1: Write the failing tests in `task_group_test.go`**

| Test | Steps and exact expectations (fresh `newHandler()` each) |
|---|---|
| `TestAC87TaskKeepsItsGroupIDInEveryResponse` | Create group `Groceries`. `POST /todos` `{"title":"Buy milk","groupId":1}` → 201 `{"id":1,"title":"Buy milk","done":false,"groupId":1}`; `GET /todos` → `[` that object `]`; `POST /todos/1/complete` → 200 `{"id":1,"title":"Buy milk","done":true,"groupId":1}`; `GET /todos` again shows the done object. Then create group `Work` and a task with `"groupId":2` → its body ends `"groupId":2}` and task 1 still has `"groupId":1` in the list |
| `TestAC88TaskWithoutGroupHasNullGroupID` | `{"title":"Call mom"}` → 201 `{"id":1,"title":"Call mom","done":false,"groupId":null}`; `{"title":"Call dad","groupId":null}` → 201 `{"id":2,"title":"Call dad","done":false,"groupId":null}`; complete task 1 → 200 with `"groupId":null`; `GET /todos` lists both with `null` |
| `TestAC89UnknownGroupIDIsRejectedAfterTitleCheck` | Create group `Groceries` first, so ID 1 exists and the wrong types are truly rejected for their type. Title `Buy milk` with `groupId` each of `99`, `"1"`, `0`, `-1`, `1.5`, `true`, `[1]`, `{}`, `""`, `99999999999999999999` → 400 `{"error":"group not found"}`, JSON content type. `{"title":"","groupId":99}`, `{"groupId":99}` and `{"title":"","groupId":"1"}` → 400 `{"error":"title must be 1-200 characters"}`. `GET /todos` → `[]`. Then `{"title":"Buy milk","groupId":1}` → 201 with ID 1 (rejects used no ID) |

- [ ] **Step 2: Run `go test ./... -run 'AC8[789]'`.** Expected: FAIL, no `groupId` in the bodies and unknown groups accepted.

- [ ] **Step 3: Implement.** In the `POST /todos` struct decode `groupId` as `json.RawMessage`, so a wrong type cannot fail the title decode. Order: body and title error first, then `parseGroupID`, then `s.add`; both group failures write `400 group not found`.

- [ ] **Step 4: Update the signed-off tests.** Run `go test ./...`. Only these should fail: AC4, AC6, AC8, AC10, AC11, AC13, AC14, `TestListReturnsCreatedTasksOldestFirst`, `TestCreateKeepsHTMLCharactersReadable`. In each, add `,"groupId":null` after the `done` value in the expected JSON and change nothing else. If any other existing test fails, stop and report it.

- [ ] **Step 5: Update `README.md`.** In its present style (one sentence, then a `curl` block): create a group, list groups (oldest first), create a task in a group (`groupId` is optional; every task in a response has `groupId`, `null` when it has no group). Change "Tasks are kept in memory only" to cover groups too. List the two group errors (`400`, `409`) and `400 group not found`.

- [ ] **Step 6: Run `go vet ./...`, `go test ./...` and, once, `go test -race ./...`.** Expected: PASS.

- [ ] **Step 7: Commit** `feat: tasks carry a groupId (AC87-AC89)`
