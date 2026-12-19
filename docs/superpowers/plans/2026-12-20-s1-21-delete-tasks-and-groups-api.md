# S1 Delete Tasks and Groups API Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** The Go API deletes a task, or a group with all its tasks (slice S1 of `specs/21-delete-tasks-and-groups/plan.md`).

**Architecture:** `store.go` gains one method per delete, each working under the store's one mutex. `server.go` gains `DELETE /todos/{id}` and `DELETE /groups/{id}`, which check only the id and never read the body. The two method-less fallbacks on those paths send the new `Allow` header.

**Tech Stack:** Go 1.27.5, standard library, `github.com/rivo/uniseg v0.4.7`.

**Spec:** `specs/21-delete-tasks-and-groups/spec.md` (R11-R15, the backend half of R10 and R26-R28; AC182-AC188 and the backend example of AC181)

## Global Constraints

- `go.mod` and `go.sum` do not change.
- `DELETE /todos/{id}` returns `200` and the deleted task (R11).
- `DELETE /groups/{id}` returns `200` and the deleted group, and deletes every task in it, open and done, in one step under the store's lock. No request ever sees a task whose group is gone (R12).
- An unknown, already deleted or non-numeric id returns `404 {"error":"not found"}` on both endpoints and changes nothing. A request body is ignored (R13).
- Ids of deleted tasks and groups are never used again while the server runs: deleting does not touch `nextID` or `nextGroupID` (R14).
- Other methods on `/todos/{id}` and `/groups/{id}` still return `405 {"error":"method not allowed"}`, with exactly `Allow: DELETE, PATCH` (R15).
- The remaining tasks and groups keep their order. An empty list is `[]`, never `null`.
- Every response has `Content-Type: application/json`.
- Every new AC test is named `TestAC<n>…`, and its own body calls `doRequest` or `t.Logf("qa: …")` directly. Log format: `qa: <METHOD> <path> <body> → <status> <response>` (R26).
- In signed-off tests only the expectations this spec makes impossible change: AC37 in `routes_test.go`, AC85 in `groups_test.go`, AC133 in `edit_task_test.go` and `rename_group_test.go`. Each keeps its AC ID and its other checks (R27).
- No test may call `t.Skip`.
- Test runs: only the tests you touch, by name, with `go test -run`; never the full suite.
- Out of scope: undo, deleting several items at once, keeping a group's tasks, moving tasks between groups (R29).

## Review Focus

1. A deleted task or group is gone for the other endpoints too: `PATCH` and `complete` on it give `404`, and a new task in a deleted group gives `400` → AC185 rows in both tasks.
2. Deleting from the middle keeps the order and the fields of the rest → list checks in AC182 and AC183.
3. Deleting a group leaves tasks of other groups and tasks without a group → AC183.
4. A huge body (over the 1 MiB cap other endpoints have) is ignored as well → AC186 rows in both tasks.
5. Odd ids (`0`, `-1`, `1.5`, 20 digits) give `404` → AC185 rows in both tasks.

---

### Task 1: `DELETE /todos/{id}` (AC182, the task half of AC185-AC188)

**Files:**
- Modify: `store.go`, `server.go`, `README.md`
- Modify: `routes_test.go` (AC37 only), `edit_task_test.go` (AC133 only)
- Create: `delete_task_test.go`

**Interfaces:**
- Consumes (existing test helpers): `doRequest(t, h, method, path, body)` in `qa_test.go` (an empty body string sends no body); `wantResp(t, rec, status, body)` in `groups_test.go` (checks status, exact body, content type); consts `notFoundErr`, `methodErr` and var `oversizedTitleBody` in `edit_task_test.go`.
- Produces: `func (s *store) deleteTodo(id int) (Todo, bool)`: removes the task and returns it; false when no task has the id. Test const `allowItem = "DELETE, PATCH"` in `delete_task_test.go`.

- [ ] **Step 1: Write the failing tests in `delete_task_test.go`** (fresh `newHandler()` each)

| Test | Steps and exact expectations |
|---|---|
| `TestAC182DeleteTaskReturnsItAndKeepsTheOthersInOrder` | Group `Groceries`; `Buy milk` (1) in group 1, `Call mom` (2) in no group, `Eggs` (3) in group 1, completed. `DELETE /todos/1` → 200 `{"id":1,"title":"Buy milk","done":false,"groupId":1}`; `GET /todos` → `Call mom`, then `Eggs` (done, group 1). `DELETE /todos/3` → 200 with `"done":true`; `DELETE /todos/2` → 200 with `"groupId":null`; `GET /todos` → `[]`; `GET /groups` → `Groceries` is still there |
| `TestAC185DeleteUnknownTaskReturns404AndChangesNothing` | `Buy milk` (1), `Call mom` (2). `DELETE /todos/1` → 200, again → 404 `notFoundErr`. `DELETE` on ids `99`, `abc`, `0`, `-1`, `1.5`, `99999999999999999999` → 404. `PATCH /todos/1` `{"title":"x"}` and `POST /todos/1/complete` → 404. `GET /todos` → only `Call mom`, unchanged |
| `TestAC186DeleteTaskIgnoresTheBody` | For each body `not json`, `{"id":2}`, `oversizedTitleBody`: new handler with `Buy milk` (1) and `Call mom` (2); `DELETE /todos/1` with the body → 200 and `Buy milk`; `GET /todos` → only `Call mom` |
| `TestAC187DeletedTaskIDIsNotUsedAgain` | Tasks 1-3; `DELETE /todos/3`; `POST /todos` `{"title":"x"}` → 201 with `"id":4`. Then delete 1, 2 and 4, so that none is left; the next `POST` → `"id":5` |
| `TestAC188OtherMethodsOnATaskReturn405WithDeleteAndPatch` | Task `x`. `GET`, `POST`, `PUT` on `/todos/1` and `/todos/abc` → 405 `methodErr`, `Allow` exactly `allowItem`. `DELETE /todos` → 405 `methodErr`, `Allow` exactly `GET, HEAD, POST`. `GET /todos` → the task is unchanged |

- [ ] **Step 2: Run `go test ./... -run 'AC182|AC185|AC186|AC187|AC188'`.** Expected: FAIL, `DELETE /todos/1` answers 405.

- [ ] **Step 3: Implement `deleteTodo` and the `DELETE /todos/{id}` handler.** A non-numeric id and a false from the store both give the 404. The handler does not touch `r.Body`. The `/todos/{id}` fallback sends `Allow: DELETE, PATCH`.

- [ ] **Step 4: Update the signed-off tests.**
  - AC37 in `routes_test.go`: run `PATCH` first (still 400 `{"error":"title must be 1-200 characters"}`), then `DELETE /todos/1` → 200 `{"id":1,"title":"x","done":false,"groupId":null}`. Rename it to `TestAC37DeleteTaskReturns200AndPatchWithoutBodyReturns400`, because the old name states the old result.
  - AC133 in `edit_task_test.go`: take `DELETE` out of the method list and expect `Allow` `DELETE, PATCH`. Nothing else changes.

- [ ] **Step 5: Update `README.md`.** After "Change a task's title", in the same style (one sentence, then a `curl` block): delete a task, `curl -i -X DELETE localhost:8090/todos/1`; the answer is the deleted task and its id is not used again.

- [ ] **Step 6: Run `go vet ./...` and `go test ./... -run 'AC182|AC185|AC186|AC187|AC188|AC37|AC133OtherMethodsOnATask'`.** Expected: PASS.

- [ ] **Step 7: Commit** `feat: delete a task with DELETE /todos/{id} (AC182, AC185-AC188)`

---

### Task 2: `DELETE /groups/{id}` (AC183, AC184, the group half of AC185-AC188, the backend example of AC181)

**Files:**
- Modify: `store.go`, `server.go`, `README.md`
- Modify: `groups_test.go` (AC85 only), `rename_group_test.go` (AC133 only)
- Create: `delete_group_test.go`

**Interfaces:**
- Consumes: the helpers of Task 1, and `allowItem` in `delete_task_test.go`; const `groupNotFound` in `task_group_test.go`; var `oversizedNameBody` in `rename_group_test.go`; `groupIndex(id int) int` in `store.go` (the caller holds the lock).
- Produces: `func (s *store) deleteGroup(id int) (Group, bool)`: removes the group and every task in it under one lock and returns the group; false when no group has the id.

- [ ] **Step 1: Write the failing tests in `delete_group_test.go`** (fresh `newHandler()` each)

| Test | Steps and exact expectations |
|---|---|
| `TestAC183DeleteGroupDeletesItsTasksAndReturnsIt` | Group `Groceries` (1); `Buy milk` (1, group 1), `Call mom` (2, no group), `Eggs` (3, group 1, completed). `DELETE /groups/1` without a body → 200 `{"id":1,"name":"Groceries"}`; `GET /groups` → `[]`; `GET /todos` → only `Call mom` |
| `TestAC183DeleteGroupKeepsOtherGroupsAndTheirTasks` | Groups `Groceries`, `Home`, `Work`; one task in each, in that order. `DELETE /groups/2` → 200 `Home`; `GET /groups` → `Groceries`, `Work`; `GET /todos` → the tasks of 1 and 3, unchanged. A group without tasks is deleted too: `POST /groups` `Empty`, delete it → 200, `GET /todos` unchanged |
| `TestAC184GroupAndItsTasksGoInOneStep` | See the steps below |
| `TestAC185DeleteUnknownGroupReturns404AndChangesNothing` | `Groceries` (1), `Home` (2), `Buy milk` in group 2. `DELETE /groups/1` → 200, again → 404 `notFoundErr`. Ids `99`, `abc`, `0`, `-1`, `1.5`, `99999999999999999999` → 404. `PATCH /groups/1` `{"name":"x"}` → 404. `POST /todos` `{"title":"x","groupId":1}` → 400 `groupNotFound`. `GET /groups` → only `Home`; `GET /todos` → only `Buy milk` |
| `TestAC186DeleteGroupIgnoresTheBody` | For each body `{"id":2}`, `not json`, `oversizedNameBody`: new handler with `Groceries` (1) and `Home` (2); `DELETE /groups/1` with the body → 200 and `Groceries`; `GET /groups` → only `Home` |
| `TestAC187DeletedGroupIDIsNotUsedAgain` | Groups 1 and 2; `DELETE /groups/2`; `POST /groups` `{"name":"Work"}` → 201 `{"id":3,"name":"Work"}`. A task deleted with its group does not free its id: task 1 in group 1, `DELETE /groups/1`, then `POST /todos` → `"id":2` |
| `TestAC188OtherMethodsOnAGroupReturn405WithDeleteAndPatch` | Group `x`. `GET`, `POST`, `PUT` on `/groups/1` and `/groups/abc` → 405 `methodErr`, `Allow` exactly `allowItem`. `DELETE /groups` → 405, `Allow` exactly `GET, HEAD, POST`. `GET /groups` → unchanged |
| `TestAC181NameOfADeletedGroupIsFreeAgain` | `Groceries`; `DELETE /groups/1`; `POST /groups` `{"name":"Groceries"}` → 201 `{"id":2,"name":"Groceries"}` |

`TestAC184…` runs 200 rounds, each with a new handler and group 1 holding 20 tasks (20 rounds with 4 readers missed a deliberately split lock):
  - 50 goroutines `POST /todos` `{"title":"x","groupId":1}`, one `DELETE /groups/1` and 64 readers start together on a closed channel, as in `TestAC131…`. Goroutines only collect results; no `t.Fatal` in them, and requests there use `h.ServeHTTP`, not `doRequest`.
  - Each POST is 201, or 400 with exactly `groupNotFound`. The DELETE is 200.
  - A reader repeats `GET /groups` until group 1 is missing, then does one `GET /todos`, which must hold no task with `groupId` 1. It must not be able to loop forever if the DELETE fails: it also stops when all writers are done and one more read was made.
  - After all goroutines: `GET /todos` holds no task with `groupId` 1.
  - In the first round, log every POST and the DELETE as `qa:` lines; after the last round log one `qa:` line with the totals over all rounds (rounds, 201s, 400s).

- [ ] **Step 2: Run `go test ./... -run 'AC181|AC183|AC184|DeleteUnknownGroup|DeleteGroupIgnores|DeletedGroupID|AC188OtherMethodsOnAGroup'`.** Expected: FAIL, `DELETE /groups/1` answers 405.

- [ ] **Step 3: Implement `deleteGroup` and the `DELETE /groups/{id}` handler**, built as in Task 1. The `/groups/{id}` fallback sends `Allow: DELETE, PATCH`.

- [ ] **Step 4: Check that the AC184 test can fail.** Temporarily release and take the lock again between removing the group and removing its tasks, and run the AC184 test. Write the result in the report, then undo the change. If it still passes, make the test more likely to hit the gap (more rounds or readers; keep it under 2 s).

- [ ] **Step 5: Update the signed-off tests.** AC85 in `groups_test.go`: `Allow` on `/groups/1` becomes `DELETE, PATCH`. AC133 in `rename_group_test.go`: take `DELETE` out of the method list and expect `Allow` `DELETE, PATCH`. Nothing else changes.

- [ ] **Step 6: Update `README.md`.** After "Rename a group": delete a group and all its tasks, open and done, `curl -i -X DELETE localhost:8090/groups/1`; the answer is the deleted group and its id is not used again.

- [ ] **Step 7: Run `go vet ./...`, then once `go test -race ./... -run 'AC181|AC183|AC184|AC185|AC186|AC187|AC188|AC85|AC133'`.** Expected: PASS.

- [ ] **Step 8: Commit** `feat: delete a group and its tasks with DELETE /groups/{id} (AC181, AC183-AC188)`
