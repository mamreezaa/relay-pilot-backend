# Plan: todo-groups

- Status: approved
- Spec: `specs/todo-groups/spec.md`
- Branch: `feature/todo-groups`, one branch with this name in each repo. Each slice is a PR stacked on its repo's branch; the branch merges to `main` when that repo's last slice is in.

## Approach

| Option | How | Trade-off |
|---|---|---|
| **A. One slice for web, one for the backend, two for iOS (see groups, then create and fill them)** | The web app and the API each get their whole group feature in one slice. The iOS app first loads and shows groups, then gains the New group row and the Group picker. | Every slice can be shown working and stays near the ~1500-line limit. iOS pays the fixed slice cost twice. |
| B. One slice per repo | As A, but all iOS work is in one slice. | Fewest PRs. The iOS slice would be about 1900 lines: launch, grouped list, create, picker, two error paths, about 25 UI tests and the updates to signed-off tests. A launch regression would surface late. |
| C. One slice per capability in every repo (create, then assign, then search) | Three or more slices per app. | Small PRs, but each one edits the same few files (`App.tsx`, `TodoListModel.swift`, `TodoListView.swift`). It adds fixed cost and proves nothing sooner. |

**Choice: A.** Web and backend are each one coherent change. iOS has a natural cut: reading groups can be shown with stubbed data before anything can create them.

**Effect on slices:**
- S1 is web, S2 is the backend, S3 and S4 are iOS.
- S3 and S4 depend on the API contract from S2. This honours every `Before:` line (R9-R12 before R14-R16).
- S1 has no dependency in either direction (R18) and can be built alongside S2.
- "The iOS PR" in R18 and AC104 means the PR that merges the iOS feature branch into `main`. It merges after the backend's.

**Web design (S1):**
- Tasks gain an optional `groupId`, left out when there is no group. Groups go in a second key, `todo-list.groups.v1`, written only after a group is created. This is the spec's storage assumption and is hard to change after release, so veto it before S1 merges.
- `isTask` must not reject a task because of a bad `groupId`. Today one invalid task makes `loadTasks` return an empty list, which would break AC93.
- A pure function turns sorted tasks, groups and query into the ungrouped list, the group sections, or the empty or no-match state.
- **No source file may be named `groups.ts`.** An import of `./groups` contains the text `/groups`, which AC105 forbids. Use names such as `grouping.ts` and `groupName.ts`.
- New Playwright tests go in their own spec file.

**Backend design (S2):**
- Groups live in the existing `store` under its mutex, with their own ID counter. The duplicate check and the insert share one lock.
- `Todo` gains a nullable `groupId` as its last field.
- The request's `groupId` is decoded separately from the title, so a wrong type returns 'group not found' and the title error still comes first (AC89).
- Each `TestAC<n>` body must call `doRequest` or log a `qa:` line itself, because the existing AC19 test checks this. It matters most for the concurrent test, AC84.

**iOS design (S3, S4):**
- `TodoListModel.State.loaded([Todo])`, `listContent` and `TodoSearch` keep their shape, because signed-off tests compare them directly. Groups are a separate model property, and grouped content is a new pure function next to `TodoSearch`.
- `Todo.groupId` is optional and defaults to nil, so existing `Todo(id:title:done:)` calls still compile and a missing field decodes as no group.
- Both launch requests are always sent, even if one fails, so request counts per path stay at one.
- The create-task body leaves `groupId` out when it is nil, so the exact-body tests still pass.

**Clash recorded (not resolved silently): ACs that cover more than one repo**
- Every AC must sit in exactly one slice and every slice changes one repo, so shared ACs cannot be split. The #10 plan had the same clash; this plan handles it the same way.
- Shared app ACs are listed under S1 for tracing: AC62-AC66, AC68-AC71, AC74-AC79 and AC108. Their iOS side must still be built and proven:
  - **S3:** AC70, AC71, AC74, AC76, AC77 and AC78, plus the part of AC75 that needs no new group. All use stubbed groups.
  - **S4:** AC62-AC66, AC68, AC69, AC79 and AC108, plus the create step of AC75.
- AC105 is under S1. Its `go.mod` half is proven in S2.
- AC104, AC106 and AC107 cover the whole delivery and can only be confirmed at the end, so they are under S4. S1, S2 and S3 must each follow the test rules (R19) and list their changed signed-off tests (R20) in their own PRs.
- A shared AC passes only when every repo it covers is done. QA checks each side.

**Signed-off tests that change, by slice (R20):**
- **S1:** AC26 and AC59 (Vitest and Playwright), and Playwright AC40.
- **S2:** AC4, AC6, AC8, AC10, AC11, AC13 and AC14, plus `TestListReturnsCreatedTasksOldestFirst` and `TestCreateKeepsHTMLCharactersReadable`.
- **S3:** AC57 (UI and unit), the per-path request counts in AC23, AC26, AC29 and AC30, and the shared unit stubs, which must answer `GET /groups` with `[]`.
- **S4:** the button counts in AC37, AC41 and AC59.

**Risks:**
- iOS CI runs unit tests only, so a broken UI test does not fail the PR. Run the README's UI-test command on a Mac for S3 and S4.
- The three button-count tests assume a menu-style picker counts as exactly one button. Check this first in S4.

## Slices

### S1: Create groups and sort tasks into them in the web app
- ACs: AC62, AC63, AC64, AC65, AC66, AC68, AC69, AC70, AC71, AC72, AC74, AC75, AC76, AC77, AC78, AC79, AC91, AC92, AC93, AC101, AC103, AC105, AC108
- Repo: mamreezaa/relay-pilot
- Depends on: none
- Why here: risk. It has no dependency, and it settles the saved-data format and the shared rules for names, grouping and search early, with fast Vitest and Playwright feedback. It is also first in the delivery's repo order. It stays one slice because nearly every AC touches `App.tsx` and the same grouping function.
- Size: L (~1400 lines: name rules, grouping, storage, `App.tsx` and CSS, Vitest and Playwright tests, updates to signed-off tests, README)

### S2: Create and list groups, and add tasks to them, over the HTTP API
- ACs: AC80, AC81, AC82, AC83, AC84, AC85, AC86, AC87, AC88, AC89, AC90
- Repo: mamreezaa/relay-pilot-backend
- Depends on: none
- Why here: dependency and spec order. R9-R12 come before R14-R16, and the backend PR merges before the iOS PR (R18).
- Size: M (~650 lines: store, handlers, 11 AC tests with `qa:` logs, updates to exact-JSON tests, README)

### S3: See tasks under their groups in the iPhone app
- ACs: AC73, AC94, AC95
- Repo: mamreezaa/relay-pilot-ios
- Depends on: S2
- Why here: dependency (it reads `GET /groups` and `groupId` from S2), then risk. Loading two lists at launch affects most existing iOS tests, so it is proven before new controls are added. It also carries the iOS side of the shared ACs named in the Approach.
- Size: L (~950 lines: `TodoGroup`, launch loading, grouped list and search content, sectioned list, stub changes, unit tests, about 10 UI tests, updates to signed-off tests)

### S4: Create groups and add tasks to them from the iPhone app
- ACs: AC67, AC96, AC97, AC98, AC99, AC100, AC102, AC104, AC106, AC107
- Repo: mamreezaa/relay-pilot-ios
- Depends on: S2, S3
- Why here: dependency. It needs the S2 endpoints and the groups, sections and stubs from S3. AC104, AC106 and AC107 close the delivery here because they need every repo's work in place. It also carries the iOS side of the shared ACs named in the Approach.
- Size: L (~1100 lines: name rules, create group in the client and model, New group row, Group picker, error states, unit tests, about 15 UI tests, button-count updates, README)
