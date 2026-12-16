# Spec: To-do groups (#13)

## Intent
All tasks sit in one long list, so home chores, shopping and work mix together. This delivery lets a person create groups such as 'Groceries' or 'Work', add tasks to them, and see each group's tasks together, on the web and on the iPhone. The Go API gains group endpoints for the iPhone app. The web app stays local and keeps its groups on the device. The goal is to create a group and add a task to it in under 5 seconds each. The work is done when the QA report shows every AC passing with its proof and the QA owner approves it. (source: `prd.md` Problem, Goal, Success measure; decision on the local-only web app)

## Requirements
R1 to R15 use the same numbers as the PRD.

**Both apps**
- **R1:** A field with the placeholder 'New group' and a **Create group** button create a group. The name is trimmed and must be 1-50 characters, counted in grapheme clusters. The new group appears below the existing groups and the field clears. (source: `prd.md` Requirement 1; decisions from `relay-pilot-backend/server.go` and `relay-pilot/src/App.tsx`)
- **R2:** An empty name does nothing. A name over 50 characters shows 'Group name must be 1-50 characters'. A name already used, after trimming and ignoring case but not accents, shows 'A group with this name already exists'. In both error cases the typed name stays and no group is created. The iPhone app makes these checks against its loaded groups before sending anything. (source: `prd.md` Requirement 2; answer to the product question on error texts; decision on duplicates)
- **R3:** A **Group** picker next to the task field lists 'No group' first, then every group, oldest first. A new task goes into the picked group. The picker starts on 'No group', keeps its choice after each Add, is not changed by creating a group, and is kept in memory only. (source: `prd.md` Requirement 3; decisions from PRD)
- **R4:** Tasks with no group come first, with no heading, as the list looks today. Each group then follows, oldest first, as a heading with the group name and its tasks under it. A task whose group cannot be found shows with the ungrouped tasks. (source: `prd.md` Requirement 4; decisions from `relay-pilot/src/storage.ts` and PRD)
- **R5:** Inside a group, tasks keep each app's usual order, look and controls. Web: open newest first, done at the bottom, tick, untick and delete. iOS: API order, tap to complete. (source: `prd.md` Requirement 5)
- **R6:** A group with no tasks shows 'No tasks in this group.' under its heading, including after its last task is deleted on the web. (source: `prd.md` Requirement 6; decision from PRD)
- **R7:** With no tasks and no groups, the app shows 'Nothing to do. Add your first task.', whatever the search query is. With at least one group, the groups show instead. (source: `prd.md` Requirement 7; decision from PRD)
- **R8:** Search keeps the #10 matching rules and searches task titles only, across all groups. During an active search, groups with no matching task are hidden. If nothing matches, 'No tasks match your search.' shows, including when groups exist but there are no tasks. A whitespace-only query is not an active search. Adding a task or creating a group leaves the query unchanged. (source: `prd.md` Requirement 8; decisions from `relay-pilot/specs/10-todo-search/spec.md` and PRD)

**Backend (`relay-pilot-backend`)**
- **R9:** `POST /groups` with a valid name returns `201` and the group. A bad, missing or non-string name, or malformed JSON, returns `400 {"error":"group name must be 1-50 characters"}`. A duplicate name returns `409 {"error":"group already exists"}`. Unknown fields are ignored. IDs are sequential from 1, separate from task IDs, and a rejected request uses no ID. The duplicate check and the insert happen under one lock. A wrong method returns JSON `405` with an `Allow` header, and paths such as `/groups/1` return JSON `404`. (source: `prd.md` Requirement 9; decisions from `relay-pilot-backend/server.go` and `relay-pilot-backend/store.go`)
- **R10:** `GET /groups` returns `200` and every group, oldest first, or `[]` when there are none. (source: `prd.md` Requirement 10)
- **R11:** Every task in every response has `"groupId"` as its last field: a group ID or `null`. `POST /todos` accepts an optional `"groupId"`. Leaving it out or sending `null` means no group. Any other value that names no group, including a non-integer, returns `400 {"error":"group not found"}`. If the title is also bad, the title error is returned. A rejected request creates no task. (source: `prd.md` Requirement 11; decisions from PRD)
- **R12:** Groups are kept in memory and are lost when the server restarts. (source: `prd.md` Requirement 12)

**Web (`relay-pilot`)**
- **R13:** Groups are saved on the device and are the same after reopening. Lists saved before this change open with every task in 'No group'. Unreadable group data never removes tasks. (source: `prd.md` Requirement 13; decision from `relay-pilot/src/storage.ts`)

**iOS (`relay-pilot-ios`)**
- **R14:** On launch the app loads `GET /groups` and `GET /todos`, each once. The progress indicator stays until both succeed. If either fails, 'Can't reach the server' shows. A task without a `groupId` field is treated as having no group. (source: `prd.md` Requirement 14; decisions from `relay-pilot-ios/TodoApp/TodoListModel.swift` and `relay-pilot-ios/TodoApp/Todo.swift`)
- **R15:** Create group is not optimistic: the group appears only after `201`. Further taps are ignored while the request is in flight. If the server still answers `400` or `409`, the API's message shows as is under the field. Any other failure replaces the whole screen with 'Can't reach the server' until the next launch. (source: `prd.md` Requirement 15; answer to the product question; decisions from `relay-pilot-ios/TodoApp/TodoListModel.swift` and `relay-pilot-ios/TodoApp/TodoListView.swift`)
- **R16:** Adding a task with a group picked sends `title` and `groupId`. With 'No group' picked, the body holds only `title`. A `400` 'group not found' shows under the task field and the typed text stays. (source: `prd.md` Requirements 3 and 11; decisions from `relay-pilot-ios/TodoAppTests/APIClientTests.swift` and `relay-pilot-ios/TodoApp/TodoListModel.swift`)

**Layout, delivery and proof**
- **R17:** On both apps, the 'New group' field and button sit below the add-task row and above the search field, and the search field stays directly above the list. On the web, the New group field has its own form. On iOS, the group controls show only once the list has loaded. (source: decisions from `relay-pilot/specs/10-todo-search/spec.md`, `relay-pilot/src/App.tsx` and `relay-pilot-ios/TodoAppTests/ScopeTests.swift`)
- **R18:** Code goes in all three repos. The backend PR merges before the iOS PR. The web PR has no merge order. The web app does not call the backend. The backend adds no dependency. (source: `prd.md` Delivery notes; decisions from `relay-pilot/tests/repo.test.ts` and `relay-pilot-backend/upgrade_test.go`)
- **R19:** Every test of new behaviour names its AC. Backend AC tests log request and response as a `qa:` line. The web suites pass on Chromium, Firefox and WebKit at 1280x800 and 375x667. iOS UI-test ACs use the in-process stub server, which also serves `/groups`, and end with a kept screenshot. iOS name rules, grouping and search logic have unit tests, because CI runs unit tests only. (source: `prd.md` Delivery notes; decision from `relay-pilot-ios/README.md`)
- **R20:** In signed-off tests, only the expectations that groups make impossible are updated, in place. Each test keeps its AC ID and intent, and every changed test is listed in this spec and in the PR. All other existing tests pass unchanged. (source: answer to the QA question on signed-off tests)
- **R21:** Out of scope: renaming or deleting a group, moving a task or changing its group after it is added, nested groups, reordering or collapsing groups, colours, icons, task counts, searching group names, filtering by group, sharing, accounts, sync, and persistence across a backend restart. (source: `prd.md` Out of scope)

## Acceptance criteria
Each AC applies to both apps unless it names one. A shared AC keeps its number in each repo.

**Both apps**
- **AC62 (R1):** Creating a group trims the name, adds the group below the existing groups and clears the field.
  - Example: With 'Groceries' present, typing '  Work  ' and using Create group shows the heading 'Work' below 'Groceries', and the New group field is empty. On iOS the stub receives `POST /groups` with `{"name":"Work"}`.
- **AC63 (R1):** Name length is counted in grapheme clusters after trimming.
  - Example: 50 thumbs-up emoji create a group. 51 thumbs-up emoji show 'Group name must be 1-50 characters' and create nothing.
- **AC64 (R2):** An empty or whitespace-only name does nothing.
  - Example: Create group with '' and then with '   ' adds no group and shows no message. On iOS no `POST /groups` is sent.
- **AC65 (R2):** A name that is too long shows the error under the field and keeps the text. Editing it to a valid name hides the error.
  - Example: 51 x 'a' plus Create group shows 'Group name must be 1-50 characters', and the field still holds 51 x 'a'. Deleting one character hides the message.
- **AC66 (R2):** A duplicate name, after trimming and ignoring case but not accents, is rejected and the text stays.
  - Example: With 'Groceries' present, ' groceries ' shows 'A group with this name already exists', the text stays and there is still one group. With 'Cafe' present, 'Café' is created.
- **AC67 (R2):** iOS: a name that fails the local check sends no request.
  - Example: `GET /groups` returned `[{"id":1,"name":"Groceries"}]`. Create group with 'groceries', then with 51 x 'a', shows the AC66 and AC65 texts, and the stub has received 0 `POST /groups`.
- **AC68 (R3):** The picker lists 'No group' and then the groups oldest first, starts on 'No group', and is not changed by creating a group.
  - Example: After creating 'Groceries' and then 'Work', the picker options are 'No group', 'Groceries', 'Work', and 'No group' is selected. After picking 'Work' and reopening the app, 'No group' is selected.
- **AC69 (R3):** A new task goes into the picked group, and the picker keeps its choice after Add.
  - Example: Pick 'Groceries' and add 'Buy milk': it shows under the 'Groceries' heading and the picker still shows 'Groceries'. Adding 'Buy eggs' next also puts it in 'Groceries'.
- **AC70 (R4):** Ungrouped tasks come first with no heading, then the groups oldest first.
  - Example: With 'Buy milk' in 'Groceries' (created first), an empty 'Work', and 'Call mom' added with 'No group', the order is 'Call mom' with no heading, then 'Groceries' with 'Buy milk', then 'Work'.
- **AC71 (R4):** A task whose group cannot be found shows with the ungrouped tasks.
  - Example: The only group has ID 1 and the task 'Buy milk' has a `groupId` of 9 (iOS) or 'gone' (web). 'Buy milk' shows above the groups with no heading.
- **AC72 (R5):** Web: tasks in a group keep the usual order and controls, and stay in their group.
  - Example: In 'Groceries', add 'Buy milk', 'Buy bread' and 'Buy eggs': they show as eggs, bread, milk. Ticking 'Buy eggs' gives bread, milk, eggs (struck through), still under 'Groceries'. Unticking puts it first again. Deleting 'Buy bread' leaves eggs, milk.
- **AC73 (R5):** iOS: tasks in a group keep API order, and tap to complete works in place.
  - Example: Group 1 holds open tasks 1 'Buy milk' and 3 'Buy bread'. Tapping 'Buy milk' sends one `POST /todos/1/complete`. After `200` it shows `checkmark.circle.fill`, struck through, still above 'Buy bread' in the same group.
- **AC74 (R6):** An empty group shows the empty-group text under its heading.
  - Example: A new group 'Work' shows 'No tasks in this group.' On the web, adding 'Email boss' to 'Work' hides the text, and deleting it shows the text again under the 'Work' heading.
- **AC75 (R7):** The empty state shows only when there are no tasks and no groups.
  - Example: With nothing saved, 'Nothing to do. Add your first task.' shows, also with the query 'milk'. After clearing the query and creating 'Work', that text is gone and 'Work' shows with 'No tasks in this group.'
- **AC76 (R8):** A search covers all groups and hides groups with no matching task.
  - Example: With 'Buy milk' in 'Groceries' and 'Email boss' in 'Work', searching 'milk' shows only the heading 'Groceries' with 'Buy milk'.
- **AC77 (R8):** When nothing matches, only the no-match text shows in the list area.
  - Example: With the AC76 data, 'xyz' shows 'No tasks match your search.' and no group heading. With one group 'Work' and no tasks at all, 'milk' shows the same text.
- **AC78 (R8):** Group names are not searched, and a whitespace-only query shows everything.
  - Example: With only 'Buy milk' in 'Groceries', searching 'groceries' shows 'No tasks match your search.' Searching three spaces shows every group, including empty ones.
- **AC79 (R8):** Adding a task or creating a group during a search keeps the query and hides what does not match.
  - Example: With the AC76 data and the query 'milk', add 'Call dad' to 'Groceries' and create 'Home': the query stays 'milk' and only 'Groceries' with 'Buy milk' shows. Clearing the search shows 'Call dad' and 'Home'.

**Backend**
- **AC80 (R9):** Creating a group returns `201` and the group with a trimmed name. Unknown fields are ignored.
  - Example: On a fresh server, `POST /groups {"name":"  Groceries  ","id":7}` returns `201 {"id":1,"name":"Groceries"}`.
- **AC81 (R9):** A bad name returns `400`, and 50 grapheme clusters are the limit.
  - Example: `{"name":""}`, `{"name":"   "}`, `{}`, `{"name":42}`, `{"name":` and a name of 51 thumbs-up emoji each return `400 {"error":"group name must be 1-50 characters"}`. 50 thumbs-up emoji return `201`.
- **AC82 (R9):** A duplicate name, after trimming and ignoring case but not accents, returns `409`.
  - Example: After 'Groceries', `POST /groups {"name":" groceries "}` returns `409 {"error":"group already exists"}`. 'Cafe' and then 'Café' both return `201`.
- **AC83 (R9):** Group IDs are sequential, separate from task IDs, and not used up by rejected requests.
  - Example: On a fresh server, 'Groceries' gets ID 1, '' returns `400`, 'groceries' returns `409`, and 'Work' gets ID 2. The first task then created gets ID 1.
- **AC84 (R9):** Simultaneous requests for the same name create one group.
  - Example: 50 concurrent `POST /groups {"name":"Groceries"}` give one `201` and 49 `409`, and `GET /groups` returns one group.
- **AC85 (R9):** Wrong methods and unknown group paths return JSON errors.
  - Example: `DELETE /groups` returns `405 {"error":"method not allowed"}` with `Allow: GET, HEAD, POST`. `GET /groups/1` returns `404 {"error":"not found"}`. Both have `Content-Type: application/json`.
- **AC86 (R10):** The group list is oldest first, and `[]` when empty.
  - Example: `GET /groups` on a fresh server returns `200 []`. After 'Groceries' and 'Work' it returns `200 [{"id":1,"name":"Groceries"},{"id":2,"name":"Work"}]`.
- **AC87 (R11):** A task created in a group carries its `groupId` in every response.
  - Example: With group 1, `POST /todos {"title":"Buy milk","groupId":1}` returns `201 {"id":1,"title":"Buy milk","done":false,"groupId":1}`. `GET /todos` lists the same object, and `POST /todos/1/complete` returns `200 {"id":1,"title":"Buy milk","done":true,"groupId":1}`.
- **AC88 (R11):** Without a group, `groupId` is `null`.
  - Example: `POST /todos {"title":"Call mom"}` on a fresh server returns `201 {"id":1,"title":"Call mom","done":false,"groupId":null}`. Sending `"groupId":null` also gives `null`.
- **AC89 (R11):** A `groupId` that names no group is rejected, the title error comes first, and no task is created.
  - Example: With no group 99, `{"title":"Buy milk","groupId":99}` and `{"title":"Buy milk","groupId":"1"}` each return `400 {"error":"group not found"}`. `{"title":"","groupId":99}` returns `400 {"error":"title must be 1-200 characters"}`. `GET /todos` is still `[]`.
- **AC90 (R12):** Groups do not survive a restart.
  - Example: Create 'Groceries' and restart the server: `GET /groups` returns `[]`.

**Web**
- **AC91 (R13):** Groups and their tasks are the same after reopening.
  - Example: With 'Buy milk' (done) in 'Groceries', an empty 'Work' and an ungrouped 'Call mom', reloading shows the same headings, order, tasks and done states.
- **AC92 (R13):** A list saved before this change opens ungrouped, with no migration and no write on opening.
  - Example: `todo-list.v1` holds 'Buy milk' without a `groupId`. Opening the app shows it with no heading, the stored value is unchanged, and `todo-list.groups.v1` does not exist until a first group is created.
- **AC93 (R13):** Unreadable group data never removes tasks.
  - Example: `todo-list.groups.v1` is `not json{` and `todo-list.v1` holds 'Buy milk' with a `groupId`. The app opens with 'Buy milk' ungrouped. A saved task whose `groupId` is the number 42 also still shows.

**iOS**
- **AC94 (R14):** Launch requests each list once and shows progress until both have loaded.
  - Example: The stub delays `GET /groups` by 4 s and answers `GET /todos` at once. The progress indicator shows and no list, then the list appears. The stub has received one `GET /groups` and one `GET /todos`.
- **AC95 (R14):** If either launch request fails, the server-down screen shows.
  - Example: `GET /todos` returns `200 []` and `GET /groups` returns `500`: 'Can't reach the server' shows with no list or group controls. Swapping the two responses gives the same result.
- **AC96 (R15):** Create group is not optimistic, and repeated taps send one request.
  - Example: The stub delays `201 {"id":1,"name":"Groceries"}` by 5 s. Tapping Create group 3 times shows no heading during the wait. Then one 'Groceries' heading appears, and the stub has received one `POST /groups`.
- **AC97 (R15):** A `400` or `409` from the server shows the API's message as is and keeps the text.
  - Example: The app loaded no groups and the stub answers `POST /groups` with `409 {"error":"group already exists"}`. Creating 'Groceries' shows 'group already exists' under the field, which still holds 'Groceries'. Editing the text hides the message.
- **AC98 (R15):** Any other failure replaces the whole screen.
  - Example: The stub answers `POST /groups` with `500`: 'Can't reach the server' shows, with no list, fields or buttons. Unit tests map a timeout and a `201` with the body `not json` to the same state.
- **AC99 (R16):** The Add request carries `groupId` only when a group is picked.
  - Example: With 'Groceries' (ID 1) picked, adding 'Buy milk' sends a JSON body with exactly `title` 'Buy milk' and `groupId` 1. With 'No group', the body is exactly `{"title":"Buy milk"}`.
- **AC100 (R16):** A 'group not found' answer shows under the task field.
  - Example: With 'Groceries' picked, the stub answers `POST /todos` with `400 {"error":"group not found"}`. 'group not found' shows under the task field, 'Buy milk' stays in it, and the list is unchanged.

**Layout, delivery and proof**
- **AC101 (R17):** Web: the controls are in the right order, and Enter acts only on its own field.
  - Example: The order on the page is task field and Group picker, New group field and Create group button, search field, list. Enter in New group with 'Work' creates 'Work', adds no task, and keeps focus in the cleared field. Enter in the task field with 'Buy milk' adds the task and creates no group.
- **AC102 (R17):** iOS: the New group row sits between the add row and the search field, and only on the loaded screen.
  - Example: On the loaded screen the New group field is below `new-task-field` and above `search-field`, which is above `todo-list`. With the server at a closed port, no New group field, Create group button or Group picker exists.
- **AC103 (R17):** Web: a long group name causes no horizontal scrolling.
  - Example: At 375x667, a group named 50 x 'W' shows its heading and its picker option, and the page does not scroll sideways.
- **AC104 (R18):** The backend PR merges before the iOS PR.
  - Example: `python3 ci/check_merge_order.py backend.json ios.json`, with the PR data for #13, exits with code 0.
- **AC105 (R18):** The web app makes no network call, and the backend has no new dependency.
  - Example: No non-test file in `relay-pilot/src` contains `fetch(`, `XMLHttpRequest`, `WebSocket`, `/todos` or `/groups`. `relay-pilot-backend/go.mod` requires only `github.com/rivo/uniseg`.
- **AC106 (R19):** Tests follow the naming and proof rules and pass.
  - Example: `go test -v ./...` prints a line such as `qa: POST /groups {"name":"Groceries"} → 201 {"id":1,"name":"Groceries"}`. The Playwright run passes on all 6 projects. Each new iOS UI test is named `testAC<n>…` with n of 62 or more and keeps a screenshot. The iOS `ci/test.sh` runs unit tests for name rules, grouping and search.
- **AC107 (R20):** Only the signed-off tests listed under Assumptions change, and each keeps its AC ID.
  - Example: `TestAC4…` now expects `{"id":1,"title":"Buy milk","done":false,"groupId":null}`. `testAC57SearchingSendsNoRequest` now expects exactly one `GET /groups` and one `GET /todos`. Each PR description lists its changed tests.
- **AC108 (R21):** No out-of-scope group feature exists.
  - Example: With 'Buy milk' in 'Groceries', no control renames, deletes, collapses or reorders the group, or moves the task. The heading shows only 'Groceries', with no count. On iOS the only buttons are Add, Create group and the Group picker.

## Order and priority
The backend PR merges before the iOS PR. The web PR has no order. (source: `prd.md` Delivery notes)

- Before: R9 before R14
- Before: R9 before R15
- Before: R9 before R16
- Before: R10 before R14
- Before: R10 before R15
- Before: R10 before R16
- Before: R11 before R14
- Before: R11 before R15
- Before: R11 before R16
- Before: R12 before R14
- Before: R12 before R15
- Before: R12 before R16

## Assumptions

**Unanswered question**
- **Web storage (architect, hard to change after release):** tasks stay a plain array in `todo-list.v1`, and each task gains an optional `groupId`. Groups are saved in a second key, `todo-list.groups.v1`, written only once the first group is created. Veto this before the web PR merges if another format is wanted.

**Conflicts and how they are settled**
- **Group error texts on iOS:** settled by the product answer. The app's own check shows the texts in R2. The API's texts show only when the server rejects a name the app accepted.
- **Signed-off tests:** one earlier decision calls this question unanswered, but it now has an answer with the same rule. The answer is followed.

**Signed-off tests to update**
- **Backend, named in the answer:** AC4, AC8, AC10, AC11, AC13 and AC14 now expect `"groupId":null` in exact task JSON.
- **Backend, also found in the code:** AC6 (`validation_test.go`), and `TestListReturnsCreatedTasksOldestFirst` and `TestCreateKeepsHTMLCharactersReadable` (`api_test.go`), compare the same exact JSON and need the same change.
- **Web, named in the answer:** AC26 (Vitest and Playwright) now expects two text boxes and the one Group select. AC59 (Vitest and Playwright) allows that select. Where these tests check that every button is a Delete button, Create group is allowed too.
- **Web, also found in the code:** Playwright AC40 (`e2e/search.spec.ts`) uses `page.locator('form')`, which fails once there are two forms. It must target the add-task form.
- **iOS UI tests:** AC37, AC41 and AC59 now expect 3 buttons: Add, Create group and the Group picker. AC57 now expects one `GET /groups` and one `GET /todos`.
- **iOS unit tests (`TodoListModelTests.swift`):** request counts in AC23, AC26, AC29, AC30 and AC57 become per path. Stubs that answer every GET with task JSON, including the shared helpers and `GatedTransport`, must answer `GET /groups` with `[]`. This also affects the setup of AC22, AC25, AC27, AC28, AC31, AC33, AC47 and AC56, but not what they check.
- If another test turns out to be impossible, the same rule applies and it is added to the PR's list.

**Smaller choices**
- The 'under 5 seconds' goal is a goal, not a timed AC, as in #10.
- A group may be called 'No group'. It then appears in the picker as well as the built-in option.
- Ignoring case uses a plain lowercase or simple case-fold comparison with no locale rules. On a rare character where iOS and the server disagree, the server's `409` message shows.
- On the web, line breaks pasted into a group name become spaces. The backend only trims the ends, as it does for titles.
- A group request body over 1 MiB returns the group-name `400`, as oversized task bodies return the title `400` today.
- Web group data that is not a valid list loads as no groups, and the next created group overwrites it. If storage is unavailable, groups work in memory, as tasks do.
- Two open tabs are still not synced and the last write wins, per storage key. A task can then point to a group that another tab overwrote, and it shows as ungrouped.
- The web picker is a native select with the accessible name 'Group'. The ungrouped list keeps the label 'Tasks' and is left out when it has nothing to show. Each group's list is labelled with the group name.
- On iOS, one list with id `todo-list` holds a section per group, and headings show names exactly as saved, not in capitals. The picker is menu-style, so it counts as one button in UI tests.
- Suggested new iOS ids: `new-group-field`, `create-group-button`, `group-error`, `group-picker`. The Swift type is `TodoGroup`. The controls do not use `.toolbar`, `.contextMenu` or `.swipeActions`.
- On iOS, a `400` or `409` without a readable error message counts as 'any other failure', as for Add today. A late success never hides the server-down screen.
- A group error also hides after a successful create. On iOS it hides on any edit.
- The iOS stub server answers `GET /groups` with `200 []` unless a test stubs it.
- AC104 to AC108 are partly process checks. QA confirms them from the PRs, test names and CI logs where no automated test fits.
- Each repo's README is updated where it describes endpoints, app behaviour or the list of UI-test ACs.

## Smoke checklist
- [ ] Web: create 'Groceries' and 'Work'. Both show in that order with 'No tasks in this group.', and the picker still says 'No group'.
- [ ] Web: pick 'Groceries' and add 'Buy milk', then pick 'No group' and add 'Call mom'. 'Call mom' is above the groups with no heading, and 'Buy milk' is under 'Groceries'.
- [ ] Web: try 'groceries', a 51-character name and only spaces. The first two show their messages and keep the text. The third does nothing.
- [ ] Web: press Enter in the New group field, then in the task field. Each acts only on its own field.
- [ ] Web: search 'milk', then 'xyz', then clear it. Only 'Groceries' shows, then the no-match text, then everything.
- [ ] Web: tick, untick and delete a task inside a group. Deleting the last one brings back 'No tasks in this group.'
- [ ] Web: reload the page. Groups, tasks and order are unchanged, and the picker is on 'No group'.
- [ ] Web: open a browser profile with a list saved before this change. Every task is there, ungrouped.
- [ ] Web: repeat the main flow in real Safari and at about 375px wide. Nothing scrolls sideways.
- [ ] Backend: with `curl`, create 'Groceries' (`201`), then 'groceries' (`409`), then list the groups. Restart the server and the list is `[]`.
- [ ] Backend: add a task with `groupId` 1, with 99 and without one. The results are `201` with 1, `400` 'group not found', and `201` with `null`.
- [ ] iOS with the local backend: create 'Groceries', pick it and add 'Buy milk'. It shows under 'Groceries', and tapping it completes it in place.
- [ ] iOS: relaunch with the backend still running. The same groups and tasks load.
- [ ] iOS: restart the backend while the app is open, then add a task with 'Groceries' picked. 'group not found' shows under the task field and the text stays.
- [ ] iOS: stop the backend and tap Create group with a new name. 'Can't reach the server' replaces the whole screen.
- [ ] iOS: with the keyboard open, the add row, New group row, search field and list are still usable.
- [ ] All three PRs pass CI and list their changed tests. The backend PR merged before the iOS PR.
- [ ] On the Mac, the README's UI-test command passes, and the `.xcresult` holds a screenshot for each new UI-test AC.
