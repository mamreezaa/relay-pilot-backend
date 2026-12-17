# S2 Edit Tasks and Groups API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Go API changes a task's title and a group's name in place (slice S2 of `specs/17-edit-tasks-and-groups/plan.md`).

**Architecture:** `server.go` gains `PATCH /todos/{id}` and `PATCH /groups/{id}`, each with a method-less fallback that answers a JSON `405`. A handler checks that the id exists, then the body, then calls one store method that makes the change under the store's one mutex. Nothing can be deleted, so an id that exists stays valid between the two steps.

**Tech Stack:** Go 1.27.5, standard library, `github.com/rivo/uniseg v0.4.7`.

**Spec:** `specs/17-edit-tasks-and-groups/spec.md` (R11-R14 and the backend half of R28-R29, AC125-AC133)

## Global Constraints

- `go.mod` and `go.sum` do not change.
- `PATCH /todos/{id}` with a valid title: `200` and the whole updated task. Only the title changes; every other field in the body is ignored (R11).
- `PATCH /groups/{id}` with a valid name: `200` and the updated group, in the same place in the list (R12).
- Titles and names are checked with the existing `validTitle` (trimmed, 1-200 grapheme clusters) and `validGroupName` (trimmed, 1-50), and bodies are read with the existing `readJSON` (1 MiB cap).
- An empty, whitespace-only, too long, missing, `null` or non-string value, malformed JSON, or a body over 1 MiB changes nothing and returns `400 {"error":"title must be 1-200 characters"}` or `400 {"error":"group name must be 1-50 characters"}` (R11, R12).
- A name used by another group, ignoring case but not accents (`strings.EqualFold`), returns `409 {"error":"group already exists"}`. The group being renamed is left out of the check. The check and the rename happen under one lock (R12).
- An unknown or non-numeric id returns `404 {"error":"not found"}`, whatever the body is. The id is checked before the body (R13).
- Any other method on `/todos/{id}` and `/groups/{id}` returns `405 {"error":"method not allowed"}` with `Allow: PATCH`, whatever the id is. `/todos/` and `/groups/` stay `404` (R14).
- Every response has `Content-Type: application/json`.
- Every new AC test is named `TestAC<n>…`, and its own body calls `doRequest` or `t.Logf("qa: …")` directly. Log format: `qa: <METHOD> <path> <body> → <status> <response>` (R28).
- The only signed-off tests that change are AC37 in `routes_test.go` and AC85 in `groups_test.go`. Each keeps its AC ID and its other checks (R29). Every other existing test passes unchanged; if one fails, stop and report it.
- No test may call `t.Skip`.
- Out of scope: deleting anything, changing `done` or `groupId` through `PATCH` (R30).

## Review Focus

1. An unknown id with a bad, missing or huge body gives `404`, not `400` → AC132 rows in both tasks.
2. Renaming a group keeps its tasks in it → Task 2, in the AC128 test.
3. A rejected edit (`400` or `409`) leaves the old text → list check at the end of AC127, AC129 and AC130.
4. Case is ignored outside ASCII too: `École` (1) and `Work` (2), renaming 2 to `ÉCOLE` is a duplicate, renaming 1 to `ÉCOLE` is not → Task 2, in the AC130 test.
5. A title or name with `&` or `<` comes back readable after an edit → one test in each task.

---

### Task 1: `PATCH /todos/{id}` (AC125-AC127, the task half of AC132 and AC133)

**Files:**
- Modify: `store.go`, `server.go`, `README.md`
- Modify: `routes_test.go` (AC37 only)
- Create: `edit_task_test.go`

**Interfaces:**
- Consumes (existing test helpers): `doRequest(t, h, method, path, body) *httptest.ResponseRecorder` in `qa_test.go` (an empty body string sends no body); `wantResp(t, rec, status, body)` in `groups_test.go`, which checks status, exact body and content type; const `titleErr` in `validation_test.go`.
- Produces:
  - `func (s *store) hasTodo(id int) bool`
  - `func (s *store) setTitle(id int, title string) (Todo, bool)`: changes only the title and returns the task; false when no task has the id
  - test constants `notFoundErr` = `{"error":"not found"}` and `methodErr` = `{"error":"method not allowed"}` in `edit_task_test.go`

- [ ] **Step 1: Write the failing tests in `edit_task_test.go`**

| Test | Steps and exact expectations (fresh `newHandler()` each) |
|---|---|
| `TestAC125PatchTitleIsTrimmedAndSavedInPlace` | Create group `Groceries`, task `Buy milk` in group 1 and task `Call mom`. `PATCH /todos/1` `{"title":"  Oat milk  "}` → 200 `{"id":1,"title":"Oat milk","done":false,"groupId":1}`. `GET /todos` → that task first, then `{"id":2,"title":"Call mom","done":false,"groupId":null}` |
| `TestAC126PatchTaskIgnoresOtherFields` | Groups `Groceries` and `Work`, task `Buy milk` in group 1. `PATCH /todos/1` `{"title":"Oat milk","done":true,"groupId":2,"id":9}` → 200 `{"id":1,"title":"Oat milk","done":false,"groupId":1}`. Complete task 1, then `PATCH` `{"title":"Soy milk","done":false}` → 200 `{"id":1,"title":"Soy milk","done":true,"groupId":1}`. `GET /todos` → only that task |
| `TestAC127BadTitleReturns400AndChangesNothing` | Task `Buy milk`. `PATCH /todos/1` with each of `{"title":""}`, `{"title":"   "}`, `{}`, `{"title":null}`, `{"title":42}`, `{"title":`, `null`, `[]`, `{"title":"x"} {}`, no body, 201 x `👍`, and `{"title":"x","pad":"<2<<20 x a>"}` (only the cap can reject it) → 400 `titleErr`. `GET /todos` → `Buy milk` unchanged. Then 200 x `👍` → 200 with the whole title |
| `TestAC132PatchUnknownTaskReturns404WhateverTheBody` | Task `Buy milk`. For each id of `99`, `abc`, `0`, `-1`, `1.5`, `99999999999999999999`, and each body of `{"title":"x"}`, `not json`, `{"title":""}`, no body → 404 `notFoundErr`. Once, id `99` with the oversized body from AC127 → 404. `GET /todos` → unchanged |
| `TestAC133OtherMethodsOnATaskReturn405` | Task `x`. `GET`, `HEAD`, `POST`, `PUT`, `DELETE`, `OPTIONS` on `/todos/1`, `/todos/99` and `/todos/abc` → 405 `methodErr` with `Allow` exactly `PATCH`. `GET` and `PATCH` `/todos/` → 404 `notFoundErr`. `GET /todos` → the task is unchanged |
| `TestPatchTitleKeepsHTMLCharactersReadable` | Task `x`; `PATCH` `{"title":"Tom & Jerry <3"}` → 200 `{"id":1,"title":"Tom & Jerry <3","done":false,"groupId":null}` |

- [ ] **Step 2: Run `go test ./... -run 'AC12[567]|AC13[23]|PatchTitle'`.** Expected: FAIL, the requests answer 404 from the `/` handler.

- [ ] **Step 3: Implement the two store methods and the handler.** Handler order: `strconv.Atoi` on the path value and `hasTodo` (404), then `readJSON`, the `nil` check and `validTitle` (400), then `setTitle` (404 when false). Add the method-less `/todos/{id}` fallback beside the existing ones.

- [ ] **Step 4: Update AC37 in `routes_test.go`.** `DELETE /todos/1` → 405 `{"error":"method not allowed"}`; `PATCH /todos/1` without a body → 400 `{"error":"title must be 1-200 characters"}`. Rename the function to `TestAC37DeleteTaskReturns405AndPatchWithoutBodyReturns400`, because its old name states the old result. It still creates a task first and sends the same two requests.

- [ ] **Step 5: Update `README.md`.** In its present style (one sentence, then a `curl` block), after "Complete a task": change a task's title, `curl -i -X PATCH -d '{"title":"Oat milk"}' localhost:8090/todos/1`, only the title changes. In the errors list add: `400 {"error":"title must be 1-200 characters"}` when a title is missing, empty or too long; `404 {"error":"not found"}` when a path or id does not exist; `405 {"error":"method not allowed"}` when a path does not take the method, with the methods it takes in `Allow`.

- [ ] **Step 6: Run `go vet ./...`, `go test ./...` and, once, `go test -race ./...`.** Expected: PASS.

- [ ] **Step 7: Commit** `feat: change a task title with PATCH /todos/{id} (AC125-AC127, AC132, AC133)`

---

### Task 2: `PATCH /groups/{id}` (AC128-AC131, the group half of AC132 and AC133)

**Files:**
- Modify: `store.go`, `server.go`, `README.md`
- Modify: `groups_test.go` (AC85 only)
- Create: `rename_group_test.go`

**Interfaces:**
- Consumes from Task 1: the shape of the `PATCH /todos/{id}` handler, and the test constants `notFoundErr` and `methodErr`. Existing: `groupNameErr`, `groupExistsErr`, `wantResp` in `groups_test.go`.
- Produces:
  - `func (s *store) hasGroup(id int) bool`; `add` must not keep its own copy of the same search
  - `func (s *store) renameGroup(id int, name string) (Group, error)`: `errNotFound` when no group has the id, `errNameTaken` when another group has the name ignoring case; the check and the rename share one lock
  - `var errNotFound, errNameTaken` in `store.go`

- [ ] **Step 1: Write the failing tests in `rename_group_test.go`**

| Test | Steps and exact expectations (fresh `newHandler()` each) |
|---|---|
| `TestAC128RenameGroupInPlace` | Groups `Groceries` (1) and `Work` (2), task `Buy milk` in group 1. `PATCH /groups/1` `{"name":" Food "}` → 200 `{"id":1,"name":"Food"}`. `GET /groups` → `[{"id":1,"name":"Food"},{"id":2,"name":"Work"}]`. `GET /todos` → the task still has `"groupId":1`. Then `PATCH /groups/1` `{"name":"Food"}` (its own name; this prints the `qa:` line that AC164 quotes) → 200 `{"id":1,"name":"Food"}` |
| `TestAC129BadNameReturns400AndChangesNothing` | Group `Groceries`. `PATCH /groups/1` with each of `{"name":""}`, `{"name":"   "}`, `{}`, `{"name":null}`, `{"name":42}`, `{"name":`, `null`, `[]`, `{"name":"x"} {}`, no body, 51 x `👍`, and `{"name":"x","pad":"<2<<20 x a>"}` → 400 `groupNameErr`. `GET /groups` → unchanged. Then 50 x `👍` → 200 with the whole name |
| `TestAC130NameOfAnotherGroupReturns409OwnNameDoesNot` | `Groceries` (1), `Work` (2). `PATCH /groups/1` `{"name":"work"}` → 409 `groupExistsErr`; `GET /groups` → unchanged; `PATCH /groups/1` `{"name":"groceries"}` → 200 `{"id":1,"name":"groceries"}`. On a second handler with `École` (1) and `Work` (2): rename 2 to `ÉCOLE` → 409, 2 to `Ecole` → 200, 1 to `ÉCOLE` → 200. Then `POST /groups` `{"name":"Work"}` → 201 with id 3: the old name is free again |
| `TestAC131ConcurrentRenamesNeverCreateADuplicate` | Create groups `G1` to `G50`. 50 goroutines, released together by closing a channel, the i-th sending `PATCH /groups/<i>` `{"name":"Food"}` through `h.ServeHTTP`. After `wg.Wait()` log one `qa:` line per response from the test goroutine. Exactly one 200 and 49 `409`. Then `doRequest` `GET /groups`, decode: 50 groups, ids 1 to 50 in order, exactly one named `Food`, every other one still `G<id>` |
| `TestAC132PatchUnknownGroupReturns404WhateverTheBody` | As Task 1's AC132 test, on `/groups/`, with `name` in the bodies |
| `TestAC133OtherMethodsOnAGroupReturn405` | As Task 1's AC133 test, on `/groups/1`, `/groups/99`, `/groups/abc`, and `GET` and `PATCH` `/groups/` → 404 |
| `TestRenameGroupKeepsHTMLCharactersReadable` | Group `x`; `PATCH` `{"name":"Home & <Garden>"}` → 200 `{"id":1,"name":"Home & <Garden>"}` |

- [ ] **Step 2: Run `go test ./... -run 'AC128|AC129|AC13[0-3]|RenameGroup'`.** Expected: FAIL for the group tests, which answer 404.

- [ ] **Step 3: Implement the store methods and the handler.** Same handler order as `PATCH /todos/{id}`: id (404), body and name (400), then `renameGroup` (`errNameTaken` → 409, `errNotFound` → 404). Add the method-less `/groups/{id}` fallback.

- [ ] **Step 4: Update AC85 in `groups_test.go`.** `GET /groups/1` and `POST /groups/1` → 405 `{"error":"method not allowed"}` with `Allow` = `PATCH`. `GET /groups/` stays 404. The checks on `/groups` do not change.

- [ ] **Step 5: Update `README.md`.** After "List groups": rename a group, `curl -i -X PATCH -d '{"name":"Food"}' localhost:8090/groups/1`; the name follows the same rules as a new one, and the group may keep its own name or change only its case. Make the `409` line also fit a rename.

- [ ] **Step 6: Run `go vet ./...`, `go test ./...` and, once, `go test -race ./...`.** Expected: PASS.

- [ ] **Step 7: Commit** `feat: rename a group with PATCH /groups/{id} (AC128-AC133)`
