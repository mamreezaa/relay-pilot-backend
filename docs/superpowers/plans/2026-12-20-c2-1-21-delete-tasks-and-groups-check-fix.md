# C2-1 Check Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Only this machine can use the API, also against DNS rebinding, and the signed-off address tests are back to what they were before this delivery.

**Architecture:** C1-1 kept the network out by changing the listen address to `127.0.0.1`. That changed the expected address in six signed-off tests, which R27 does not allow, and it does not stop a web page that points its own host name at `127.0.0.1`. One wrapper, `localOnly`, around the handler in `main` now decides who may call: the `Host` header must name this machine (Task 1), and the caller's address must be a loopback address (Task 2). With that in place the server listens on `:8090` again, as the signed-off tests say. `newHandler` and the endpoints stay as they are.

**Tech Stack:** Go 1.27.5, standard library.

**Spec:** `specs/21-delete-tasks-and-groups/spec.md` (R12, AC183; R27, AC210). The port rule is R11/AC17 of `specs/8-todo-api-and-ios-app/spec.md`.

## Global Constraints

- "In signed-off tests, only the expectations this PRD makes impossible change. Each test keeps its AC ID and its other checks, and every changed test is listed in the PR." (R27)
- The port stays `8090` by default, and the `PORT` env var overrides it.
- For a caller on this machine that uses `localhost`, `127.0.0.1` or `[::1]`, no answer changes. The iPhone app calls `http://localhost:8090`.
- `store.go`, `go.mod`, `go.sum`, `newHandler` and `newServer` do not change. No new setting, flag or env var.
- Each new test has its AC ID in its name (`TestAC<n>…`), logs a `qa:` line and never calls `t.Skip`.
- Tests and logs never print the network addresses of this machine.

## Review Focus

- `Host` without a port, with another loopback address, or `LOCALHOST`: still answered. Pinned in Task 1.
- `Host` that only looks local (`localhost.evil.example`, `127.0.0.1.evil.example`, `0.0.0.0:8090`): refused. Pinned in Task 1.
- A refused delete leaves the group and its tasks in place. Pinned in Tasks 1 and 2.
- An IPv6 caller on this machine (`[::1]`): still answered. Pinned in Task 2.

---

### Task 1: Refuse a request whose Host is not this machine (R12, AC183)

**Files:**
- Modify: `server.go` (new `localOnly`, above `newHandler`)
- Modify: `main.go` (`main` only)
- Modify: `README.md` (section Run, list of errors)
- Test: `delete_group_test.go`

**Interfaces:**
- Consumes: `doRequest` and the other helpers of the test files; `buildServer(t) string`, `freePort(t) string`, `startServer(t, bin, port) (*serverProcess, string)`, `(*serverProcess).awaitAnswer(port, answerWait)` in `security_test.go`.
- Produces: `func localOnly(next http.Handler) http.Handler` in `server.go`.

- [ ] **Step 1: Write the failing tests**

`TestAC183ForeignHostCannotDelete(t *testing.T)`, against the built server on a `freePort`, so that it also proves the wiring in `main`:
- create the group 'Groceries' and the task 'Buy milk' in it;
- send `DELETE /groups/1` and `DELETE /todos/1` to `127.0.0.1:<port>` with each `req.Host` of: `evil.example:<port>`, `evil.example`, `localhost.evil.example`, `127.0.0.1.evil.example`, `0.0.0.0:<port>`. Each answers `403 {"error":"forbidden"}` with `Content-Type: application/json`;
- `GET /todos` with the host `evil.example` answers the same `403`;
- afterwards `GET /groups` and `GET /todos` with the normal host still list the group and the task;
- `GET /todos` answers `200` with each `req.Host` of: `localhost:<port>`, `localhost`, `LOCALHOST:<port>`, `127.0.0.1`, `127.0.0.2:<port>`, `[::1]:<port>`, `[::1]`;
- log `qa:` lines for the refused deletes.

- [ ] **Step 2: Run it and see it fail**

Run: `go test -run 'TestAC183ForeignHost' -v .`
Expected: FAIL, the first `DELETE /groups/1` answers `200`.

- [ ] **Step 3: Implement `localOnly`**

It answers `writeError(w, http.StatusForbidden, "forbidden")`, without calling `next`, unless the host name in `r.Host` (port and brackets removed) is `localhost` in any case or a loopback IP address. The comment says why: there is no login, and a web page can point its own name at 127.0.0.1 (DNS rebinding), but the browser then sends that name as `Host`. `main` passes `localOnly(newHandler())` to `newServer`.

- [ ] **Step 4: Update the README**

Run: add that the host in the URL must be `localhost` or a loopback address such as `127.0.0.1`. Errors: `403 {"error":"forbidden"}` when the request does not come from this machine or names another host.

- [ ] **Step 5: Run the touched tests**

Run: `go test -run 'TestAC183|TestSecurityAC(1|4|9)[A-Z]' -v .`, then `go vet .` and `gofmt -l .`
Expected: PASS, no output, no output.

- [ ] **Step 6: Commit**

```bash
git add server.go main.go delete_group_test.go README.md
git commit -m "fix: refuse requests whose Host is not this machine (R12, AC183)"
```

---

### Task 2: Put the signed-off address back and check the caller instead (R27, AC210, AC183)

**Files:**
- Modify: `main.go` (`listenAddr` and its comment)
- Modify: `server.go` (`localOnly`)
- Modify: `README.md` (section Run)
- Test: `security_test.go`, `main_test.go`

**Interfaces:**
- Consumes: `localOnly(next http.Handler) http.Handler` from Task 1.
- Produces: `listenAddr(getenv func(string) string) string` returns `:8090`, or `:<PORT>`, as before this delivery.

- [ ] **Step 1: Restore the signed-off tests**

`694c655` is the commit before this delivery's first code.
- `git checkout 694c655 -- security_test.go`. Afterwards `git diff 694c655 -- security_test.go` is empty.
- `main_test.go`: `TestAC17PortDefaultsTo8090AndPORTOverrides` expects `:8090` and `:9000` again, word for word as in `694c655`. Afterwards `git diff 694c655 -- main_test.go` shows only the AC183 test and the imports it needs.

- [ ] **Step 2: Rewrite `TestAC183OnlyThisMachineCanReachTheDeletes`**

It came with C1-1 and is not a signed-off test. It keeps its name and proves the rule by what a caller gets, not by the listen address:
- with `localOnly(newHandler())`, `httptest.NewRequest` and `Host` `localhost:8090`, after creating a group: `DELETE /groups/1` with the `RemoteAddr` `192.0.2.1:1234`, `[2001:db8::1]:1234` and an empty one answers `403 {"error":"forbidden"}`; with `127.0.0.1:1234` it answers `200`. For `[::1]:1234`, `GET /groups` answers `200`. This part needs no network, so the test can never pass by looking at nothing;
- with the built server on a `freePort`: create a group; `GET http://localhost:<port>/groups` answers `200` and lists it; for every address of `net.InterfaceAddrs()` that is `IsGlobalUnicast()`, send `DELETE /groups/1` to it with `req.Host` `localhost:<port>` and a client timeout of 1 s. An answer must be `403`; no answer is fine too. Never print the address. Afterwards the group is still listed;
- log a `qa:` line with the server's log line, the number of addresses tried and the number that answered `403`.

- [ ] **Step 3: Run them and see them fail**

Run: `go test -run 'TestAC183OnlyThisMachine|TestAC17PortDefaults|TestSecurityAC(2|3|21|23)[A-Z]' -v .`
Expected: FAIL. The signed-off tests get `127.0.0.1:<port>` instead of `:<port>`, and the AC183 test gets `200` for the caller `192.0.2.1`.

- [ ] **Step 4: Implement**

- `localOnly` also requires that the address in `r.RemoteAddr` is a loopback address; one it can't read is refused. Extend its comment.
- `listenAddr` is as in `694c655`: `git diff 694c655 -- main.go` then shows only the `localOnly(...)` in `main`.

- [ ] **Step 5: Update the README**

In Run, the two comments are `# listens on :8090` and `# listens on :9000` again. The text below says that the API has no login, so the server answers only requests from the same machine, next to Task 1's rule for the host.

- [ ] **Step 6: Run the touched tests**

Run: `go test -run 'TestAC183|TestAC17PortDefaults|TestSecurityAC(1|2|3|4|9|19|21|23)[A-Z]' -v .`, then `go vet .` and `gofmt -l .`
Expected: PASS, no output, no output.

- [ ] **Step 7: Commit**

```bash
git add main.go server.go main_test.go security_test.go README.md
git commit -m "fix: restore the signed-off listen address, check the caller instead (R27, AC210)"
```
