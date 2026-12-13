# Plan: todo-api-and-ios-app

- Status: approved
- Spec: `specs/todo-api-and-ios-app/spec.md`
- Branch: `feature/todo-api-and-ios-app` in each repo. Each slice is a PR stacked on the branch in its own repo. Each repo's branch merges to `main` when its last slice is in. The backend branch merges first (R2, AC2).

## Approach

This is a replan. No slice from the earlier plan (S1–S3) is merged, so those slices carry no ACs. S4–S7 together carry every AC from AC1 to AC37.

| Option | How | Trade-off |
|---|---|---|
| **A. Finish the backend, then build iOS in vertical slices** | One slice builds the whole Go API and its CI. The iOS app then grows from a walking skeleton (the list at launch) to Add, then to Complete and failure handling. Every iOS step is UI-tested against an in-process stub. | Meets R2/AC2 directly, and the API contract is fixed before the app depends on it. Cost: no end-to-end demo against the real backend until S5. |
| B. Skeleton that alternates between repos | Backend `GET /todos`, then the iOS list, then backend create, then iOS Add, and so on. | Gives the earliest real end-to-end path. But iOS PRs would merge before the backend is finished, which breaks R2/AC2, and it doubles the cross-repo merge work. |
| C. Agree the contract, then build both in parallel | Fix the JSON contract up front and build both repos at the same time, with iOS tested only against the stub. | Shortest calendar time. But it also breaks R2/AC2, and the stub can't catch drift from the contract. |

**Choice: A.** R2/AC2 make backend-first a hard rule. The backend is small (one handler set and one mutex-guarded store), so splitting it adds a fixed cost per slice without giving a separate capability to demo.

**Effect on slices:**
- S4 is the only backend slice. It carries AC3–AC19, including CI (AC18) and the coverage rule for AC4–AC17 (AC19).
- S5 is the iOS walking skeleton: XcodeGen project, API client, launch fetch, in-process stub server, screenshots and CI, all end to end. The two biggest unknowns show up here: the stub server and the conflict between iOS 27.2 and the `macos-latest` runner.
- A slice can't span two repos, so the cross-repo ACs go where they can first be shown working:
  - AC1 and AC2 are in S5, the first iOS slice. At that point the backend `go.mod` is already on `main`, `project.yml` lands, and the backend branch has merged before the iOS branch.
  - AC37 (scope, in both repos) is in S7, the last slice, where both halves can be checked. Its API half (`DELETE`/`PATCH /todos/1` → `404 {"error":"not found"}`) already follows from S4's routes. Per R13, S4 adds a `TestAC37…` Go test for that half.
- Each coverage AC is in the slice that completes the range it covers:
  - AC19 (Go tests for AC4–AC17) is in S4.
  - AC34 (iOS tests for AC21–AC33) is in S7.
  - AC36 (the README's UI-test command passes) is in S7, so it covers every UI test.

**Findings from the repos:**
- `relay-pilot-backend/.github/workflows/ci.yml` has an early exit when there are no packages and runs `go test` without `-v`, not `ci/test.sh`. S4 replaces that step with `ci/test.sh` (`go vet ./...` and `go test -v ./...`) and keeps `actions/setup-go` with `go-version-file: go.mod` (R12, AC18).
- `relay-pilot-backend/go.mod` declares `go 1.27`, which meets the 1.22-or-later rule. S4 adds the single `require` for `github.com/rivo/uniseg` (AC3).
- `relay-pilot-ios/.github/workflows/ci.yml` already runs `ci/test.sh` on `macos-latest` for every PR, so S5 only adds the script (R24, AC35).

**Risks:**
- iOS 27.2 vs the `macos-latest` SDK (see spec Assumptions): `ci/test.sh` may have to override `IPHONEOS_DEPLOYMENT_TARGET` for the CI unit-test run, and the app must avoid APIs newer than the runner's SDK. S5 runs into this first.
- The iOS README says the build agent can't run the Simulator locally. CI runs unit tests only (R24), so the UI-test ACs (AC22–AC33) and AC36 are proven only on the Mac during QA.

## Slices

### S4: Create, list and complete tasks through the JSON API
- ACs: AC3, AC4, AC5, AC6, AC7, AC8, AC9, AC10, AC11, AC12, AC13, AC14, AC15, AC16, AC17, AC18, AC19
- Repo: mamreezaa/relay-pilot-backend
- Depends on: none
- Why here: dependency and spec order. R2/AC2 put the backend first, and the iOS app depends on its contract. The API is one slice because all its ACs share the same handlers and store.
- Size: L (~1000 lines)

### S5: See the task list on iPhone at launch (walking skeleton)
- ACs: AC1, AC2, AC20, AC21, AC22, AC23, AC24, AC32, AC35
- Repo: mamreezaa/relay-pilot-ios
- Depends on: S4
- Why here: dependency, because it needs S4's API contract and AC2 needs the backend merged first. Walking skeleton for the new app: project, client, launch fetch, stub server, screenshots and CI working end to end. Risk: the iOS 27.2 vs runner SDK question and the stub server show up here first.
- Size: L (~1200 lines)

### S6: Add a task from the iPhone
- ACs: AC25, AC26, AC27, AC28
- Repo: mamreezaa/relay-pilot-ios
- Depends on: S5
- Why here: dependency, because it needs the list, client and stub from S5. Urgency: adding tasks is the most valuable next step, since an empty list is all a new user sees.
- Size: M (~500 lines)

### S7: Complete a task, ignore repeat taps and handle server failures
- ACs: AC29, AC30, AC31, AC33, AC34, AC36, AC37
- Repo: mamreezaa/relay-pilot-ios
- Depends on: S6
- Why here: dependency. AC31 and AC33 cover both Add (S6) and Complete. AC34, AC36 and AC37 check the finished app across all UI tests and both repos, so they close the delivery.
- Size: M (~600 lines)
