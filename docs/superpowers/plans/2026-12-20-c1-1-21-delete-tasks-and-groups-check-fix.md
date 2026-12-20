# C1-1 Check Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Only programs on the same machine can reach the API, so nobody on the network can delete groups and tasks.

**Architecture:** The finding is right: the API has no login, and the server listens on all interfaces. The spec has no users or login, so a caller check would be a new feature in all three repos. The server listens on the loopback address `127.0.0.1` instead, which is all the iPhone simulator and `curl` on the same Mac need. `listenAddr` is the one place that decides the address.

**Tech Stack:** Go 1.27.5, standard library.

**Spec:** `specs/21-delete-tasks-and-groups/spec.md` (R12, AC183; R11, AC182 for tasks). The port rule is R11/AC17 of `specs/8-todo-api-and-ios-app/spec.md`.

## Global Constraints

- The port stays `8090` by default, and the `PORT` env var overrides it.
- The answers of the endpoints do not change; `server.go`, `store.go`, `go.mod` and `go.sum` do not change.
- In signed-off tests only the expected address changes. Each test keeps its name, its AC ID and its other checks.
- The new test has its AC ID in its name (`TestAC<n>…`), logs a `qa:` line and never calls `t.Skip`.
- No new setting, flag or env var.

## Review Focus

- `PORT` set: the override must not open the server to the network again. Pinned in Task 1.
- `http://localhost:8090`, the iPhone app's default: must still answer. Pinned in Task 1.

---

### Task 1: Listen on the loopback address only (R12, AC183)

**Files:**
- Modify: `main.go` (`listenAddr` and its comment)
- Modify: `README.md` (section Run)
- Test: `main_test.go` (new test, and the two expected addresses in `TestAC17PortDefaultsTo8090AndPORTOverrides`)
- Test: `security_test.go` (expected log texts only)

**Interfaces:**
- Consumes: `buildServer(t) string`, `startServer(t, bin, port) (*serverProcess, string)`, `(*serverProcess).awaitAnswer(port, answerWait)`, `freePort(t) string`, all in `security_test.go`.
- Produces: `listenAddr(getenv func(string) string) string` returns `127.0.0.1:8090`, or `127.0.0.1:<PORT>`.

- [ ] **Step 1: Write the failing test**

`func TestAC183OnlyThisMachineCanReachTheDeletes(t *testing.T)` in `main_test.go`:
- for no `PORT` and for `PORT=9000`: resolve `listenAddr(...)` with `net.ResolveTCPAddr("tcp", …)` and require `IP.IsLoopback()`. This part needs no network interface, so the test can never pass by looking at nothing;
- start the built server on a `freePort` and wait with `awaitAnswer`; `GET http://localhost:<port>/todos` must answer `200 []`;
- for every address of `net.InterfaceAddrs()` that is `IsGlobalUnicast()`: `net.DialTimeout("tcp", net.JoinHostPort(ip, port), time.Second)` must fail; when it connects, close it and `t.Errorf` that anyone on the network can send `DELETE /groups/{id}` there;
- log a `qa:` line with the server's log line and the number of addresses tried. Do not log the addresses themselves.

- [ ] **Step 2: Run it and see it fail**

Run: `go test -run 'TestAC183OnlyThisMachine' -v .`
Expected: FAIL, because `:8090` and `:9000` are not loopback addresses, and (on a machine with a network) because the server takes the connection.

- [ ] **Step 3: Change `listenAddr`**

Return `127.0.0.1:` plus the port. The comment says why: the API has no login, so only this machine may reach it.

- [ ] **Step 4: Update the expected address in the signed-off tests**

- `main_test.go`, `TestAC17PortDefaultsTo8090AndPORTOverrides`: `127.0.0.1:8090` and `127.0.0.1:9000`.
- `security_test.go`: `listening on 127.0.0.1:<port>` in `TestSecurityAC2DefaultPortIs8090`, `TestSecurityAC2StartFailureIsLoggedAndExits`, `TestSecurityAC3PORTOverridesTheDefault`, `TestSecurityAC21SecondServerOnATakenPortAC3_AC4_AC5` (also `listen tcp 127.0.0.1:<port>: bind: address already in use`) and `TestSecurityAC23RepoRulesStillHoldAC8_AC9_AC10_AC11_AC12_AC13`.
- `TestSecurityAC4NewServerSetsAddressHandlerAndTimeouts` stays as it is: it passes its own address to `newServer`.

- [ ] **Step 5: Update the README**

In Run, the two comments become `# listens on 127.0.0.1:8090` and `# listens on 127.0.0.1:9000`. One sentence below: the API has no login, so the server takes requests from the same machine only.

- [ ] **Step 6: Run the touched tests**

Run: `go test -run 'TestAC183OnlyThisMachine|TestAC17PortDefaults|TestSecurityAC(2|3|19|21|23)[A-Z]' -v .`, then `go vet .` and `gofmt -l .`
Expected: PASS, no output, no output.

- [ ] **Step 7: Commit**

```bash
git add main.go main_test.go security_test.go README.md
git commit -m "fix: listen on the loopback address only (R12, AC183)"
```
