# Spec: Delete tasks and groups (#21)

## Intent
Groups can be created and renamed but never removed, so old ones pile up. On the iPhone, tasks can't be removed either. This delivery lets a person delete a task or a whole group on the web and on the iPhone, and asks first when a group still has tasks, so one wrong tap can't wipe out a full group. The goal is a delete in under 5 seconds. The work is done when the QA report shows every AC passing with its proof and the QA owner approves it. (source: `prd.md` Problem, Goal, Success measure)

## Design
- Files: To-do app design web and iOS (2).html
- Claude artifact: https://claude.ai/artifact/7iUZCWuKoQ67wizassdQYc

## Requirements
R1 to R21 use the PRD's numbers. In the sources, 'design' means the file named above, and 'decision' means an entry in the delivery's list of decisions.

**Both apps**
- **R1:** Every task, open or done, and every group heading has a trash button right after its pencil, named 'Delete <title>' or 'Delete <name>'. On the web it replaces the × on tasks. (source: `prd.md` Requirement 1; design)
- **R2:** One click or tap deletes a task, with no confirmation and no undo. (source: `prd.md` Requirement 2)
- **R3:** A group with no tasks is deleted straight away, with no confirmation. (source: `prd.md` Requirement 3)
- **R4:** For a group that has tasks, the app asks first. The title is `Delete "Groceries"?`. The text is "Its 3 tasks will be deleted too. This can't be undone.", or "Its 1 task will be deleted too. This can't be undone." for one task. The buttons are Cancel, then Delete group in red. Delete group deletes the group and all its tasks, open and done. (source: `prd.md` Requirement 4; design)
- **R5:** The number in the question counts all tasks of the group, including those a search hides. The iPhone counts from the list it has loaded and does not ask the server again. (source: `prd.md` Requirement 5; decision from `relay-pilot-ios/TodoApp/TodoListModel.swift`)
- **R6:** Cancel closes the question and changes nothing. (source: `prd.md` Requirement 6)
- **R7:** A deleted group leaves the Group picker. If it was picked, the picker goes back to 'No group'. (source: `prd.md` Requirement 7)
- **R8:** The pencil and trash buttons are hidden on the task or group being edited. Deleting something else leaves that edit open. If the task being edited is in the deleted group, the edit ends and its unsaved text is dropped. (source: `prd.md` Requirement 8)
- **R9:** The current texts stay. A group whose last task is deleted stays and shows 'No tasks in this group.' With no tasks and no groups left, 'Nothing to do. Add your first task.' shows. If no remaining task matches a search, 'No tasks match your search.' shows. The remaining tasks and groups keep their order. (source: `prd.md` Requirement 9; decision from `relay-pilot-backend/store.go`)
- **R10:** After a group is deleted, a new group can use its name. (source: `prd.md` Requirement 10)

**Backend (`relay-pilot-backend`)**
- **R11:** `DELETE /todos/{id}` returns `200` and the deleted task. (source: `prd.md` Requirement 11)
- **R12:** `DELETE /groups/{id}` returns `200` and the deleted group, and deletes every task in it in one step under the store's lock. No request ever sees a task whose group is gone. (source: `prd.md` Requirement 12; decision from `relay-pilot-backend/store.go`)
- **R13:** An unknown, already deleted or non-numeric id returns `404 {"error":"not found"}` on both endpoints. A request body is ignored. (source: `prd.md` Requirement 13)
- **R14:** Ids of deleted tasks and groups are never used again while the server runs. (source: `prd.md` Requirement 14)
- **R15:** Other methods on `/todos/{id}` and `/groups/{id}` still return `405 {"error":"method not allowed"}`. The header is exactly `Allow: DELETE, PATCH`. (source: `prd.md` Requirement 15; decision from `relay-pilot-backend/server.go`)

**Web (`relay-pilot`)**
- **R16:** A delete is saved on the device straight away and still holds after reopening. The two storage keys and their format do not change. (source: `prd.md` Requirement 16; decision from `relay-pilot/src/storage.ts`)
- **R17:** The question is a dialog over the page. It opens with the focus on Cancel and keeps the focus inside. Esc works as Cancel. After Cancel or Esc, the focus returns to the group's trash button. A click on the page behind does nothing, and a key that is held down does not press the next button. The dialog has the role `alertdialog`, with its title as name and its text as description. (source: `prd.md` Requirement 17; design; decisions from PRD and `relay-pilot/src/PencilButton.tsx`)

**iOS (`relay-pilot-ios`)**
- **R18:** Only the trash button deletes. There is no swipe to delete, and tapping the trash button never completes the task. (source: `prd.md` Requirement 18)
- **R19:** The question is a standard iOS alert with a cancel button and a destructive button. Its look comes from iOS. (source: `prd.md` Requirement 19; decision from PRD)
- **R20:** Delete is not optimistic: the item goes away only after `200`, and nothing new shows on screen while the app waits. During that time, taps on the item, and on the tasks of a group being deleted, do nothing. The trash button also does nothing while a complete or save of that item, or of a task in that group, is in flight. Other items still work. After a group delete, the app removes the group and all its tasks without loading the lists again. (source: `prd.md` Requirement 20; decisions from `relay-pilot-ios/TodoApp/TodoListModel.swift` and `relay-pilot/specs/17-edit-tasks-and-groups/spec.md`)
- **R21:** Any failure, including `404`, replaces the screen with "Can't reach the server". A `200` whose body can't be read or holds another id is a failure too. (source: `prd.md` Requirement 21; decision from `relay-pilot-ios/TodoApp/APIClient.swift`)

**Look**
- **R22:** The web trash button is 44x44px with an 18x18px outline trash icon in #5F5F66, like the pencil. It touches the pencil with no gap, on tasks and headings. (source: design; decisions from PRD)
- **R23:** The web dialog is a white card, at most 440px wide, over a dimmed page, 240px below the top of the window. At 375px it is 327px wide and its two buttons stay on one line. In a low window both buttons can still be reached. (source: design; decisions from PRD)
- **R24:** The iPhone trash button is the system symbol `trash` in #5F5F66 with a 44x44 tap area. It takes the right edge of each row and heading, and the pencil moves left of it. (source: design; decisions from PRD, `relay-pilot-ios/TodoApp/EditLine.swift` and `relay-pilot-ios/TodoApp/TodoListView.swift`)

**Delivery and proof**
- **R25:** Code goes in all three repos. The backend PR merges before the iOS PR. The web PR has no merge order, and the web app makes no network call. (source: `prd.md` Delivery notes, Out of scope; `relay-pilot/README.md`)
- **R26:** Every test of new behaviour names its AC, from AC167 on. Backend AC tests log a `qa:` line. The web suites pass on Chromium, Firefox and WebKit at 1280x800 and 375x667. iOS UI-test ACs use the in-process stub server, which also serves both `DELETE` endpoints, and end with a kept screenshot. (source: `prd.md` Delivery notes)
- **R27:** In signed-off tests, only the expectations this PRD makes impossible change. Each test keeps its AC ID and its other checks, and every changed test is listed in the PR. (source: `prd.md` Delivery notes; decision from `relay-pilot-ios/TodoAppUITests/ListLookUITests.swift`)
- **R28:** Each repo's README is updated where it describes endpoints, app behaviour, the merge-order check or the list of UI-test ACs. (source: decision from `relay-pilot/specs/17-edit-tasks-and-groups/spec.md`)
- **R29:** Out of scope: undo, a trash folder, restoring, deleting several items at once, 'clear done tasks', keeping a group's tasks when the group is deleted, moving tasks between groups, and syncing deletes between the web and the iPhone. The logo, tab icon and app icon in the design file are not built. (source: `prd.md` Out of scope; decision from PRD)

## Acceptance criteria
Each AC applies to both apps unless it names one. A shared AC keeps its number in each repo. Web sizes are in px, iPhone sizes in points at the default text size, each within 1 of the stated value. Unless an example says otherwise, 'Groceries' (group 1) holds 'Buy milk' (task 1, open), 'Buy bread' (task 2, open) and 'Eggs' (task 3, done), 'Home' (group 2) is empty, and 'Call mom' (task 4) is in no group.

**Both apps**
- **AC167 (R1):** Every task and every group heading has exactly one trash button, right after its pencil and named after its text.
  - Example: The trash buttons are exactly 'Delete Call mom', 'Delete Groceries', 'Delete Buy milk', 'Delete Buy bread', 'Delete Eggs' and 'Delete Home'. Each one is the next button to the right of 'Edit <title>' or 'Rename <name>' on the same line.
- **AC168 (R2):** One click or tap deletes an open or a done task, with no question.
  - Example: Press 'Delete Buy milk', then 'Delete Eggs': no question shows either time, and 'Groceries' shows only 'Buy bread'. On iOS the stub receives one `DELETE /todos/1` and one `DELETE /todos/3`.
- **AC169 (R3):** An empty group is deleted with no question.
  - Example: Press 'Delete Home': no question shows, and the heading 'Home' is gone. 'Groceries' and its 3 tasks are unchanged.
- **AC170 (R4):** A group with tasks is deleted, with all its tasks, only after the question is confirmed.
  - Example: Press 'Delete Groceries': `Delete "Groceries"?` shows with "Its 3 tasks will be deleted too. This can't be undone." and the buttons 'Cancel' and 'Delete group'. All tasks still show behind it. Press 'Delete group': 'Groceries', 'Buy milk', 'Buy bread' and 'Eggs' are gone. 'Call mom' and 'Home' stay.
- **AC171 (R4):** With one task, the text is in the singular.
  - Example: 'Work' holds only 'Email boss'. Press 'Delete Work': `Delete "Work"?` shows with "Its 1 task will be deleted too. This can't be undone."
- **AC172 (R5):** During a search, the number includes the hidden tasks.
  - Example: Search 'milk', so that only 'Buy milk' shows, and press 'Delete Groceries': the text says "Its 3 tasks will be deleted too." Press 'Delete group' and clear the search: 'Buy bread' and 'Eggs' are gone too. On iOS the stub has still received one `GET /todos`.
- **AC173 (R6):** Cancel changes nothing.
  - Example: Press 'Delete Groceries', then 'Cancel': the question is gone, and 'Groceries' shows its 3 tasks in the same order. On the web both stored values are the same strings as before. On iOS the stub receives 0 `DELETE`.
- **AC174 (R7):** A deleted group leaves the picker, and a deleted picked group resets it.
  - Example: Pick 'Groceries' and delete it: the picker shows 'No group' and offers only 'No group' and 'Home', and a new task 'Rice' shows in no group. In another run, pick 'Home' and delete 'Groceries': the picker still shows 'Home'.
- **AC175 (R8):** The item being edited has no pencil and no trash button.
  - Example: While 'Buy milk' is edited, 'Edit Buy milk' and 'Delete Buy milk' do not exist, but 'Delete Buy bread' and 'Delete Groceries' do. While 'Groceries' is renamed, 'Rename Groceries' and 'Delete Groceries' do not exist, but 'Delete Buy milk' does.
- **AC176 (R8):** Deleting something else leaves the edit open.
  - Example: Type 'Oat milk' over 'Buy milk' without saving, then delete 'Call mom' and the empty group 'Home': the edit field is still open and holds 'Oat milk'. Press 'Delete Groceries', then 'Cancel': it still holds 'Oat milk'.
- **AC177 (R8):** Deleting the group of the task being edited ends the edit.
  - Example: Type 'Oat milk' over 'Buy milk' without saving, press 'Delete Groceries' and then 'Delete group': no edit field is open, and neither 'Oat milk' nor 'Buy milk' shows. 'Edit Call mom' opens a field with 'Call mom'.
- **AC178 (R9):** A group stays when its last task is deleted.
  - Example: 'Work' holds only 'Email boss'. Press 'Delete Email boss': the heading 'Work' stays and 'No tasks in this group.' shows under it.
- **AC179 (R9):** The empty state shows when nothing is left.
  - Example: With only the empty group 'Home', press 'Delete Home': 'Nothing to do. Add your first task.' shows. With only the task 'Call mom', 'Delete Call mom' gives the same result.
- **AC180 (R9):** During a search, the no-match text shows when no remaining task matches.
  - Example: Search 'milk' and press 'Delete Buy milk': 'No tasks match your search.' shows. In another run, search 'milk', press 'Delete Groceries' and then 'Delete group': the same text shows, and after clearing the search 'Call mom' and 'Home' show.
- **AC181 (R10):** The name of a deleted group is free again.
  - Example: Delete 'Groceries', then create 'groceries': no error shows, and the new group appears last with 'No tasks in this group.' On the backend, after `DELETE /groups/1`, `POST /groups {"name":"Groceries"}` returns `201`.

**Backend**
- **AC182 (R11):** `DELETE /todos/{id}` deletes the task and returns it.
  - Example: `DELETE /todos/1` on the open task 'Buy milk' in group 1 returns `200 {"id":1,"title":"Buy milk","done":false,"groupId":1}`. `GET /todos` lists the other tasks in the same order. With no task left it returns `[]`.
- **AC183 (R12):** `DELETE /groups/{id}` deletes the group and all its tasks, and returns the group.
  - Example: With 'Buy milk' (open) and 'Eggs' (done) in 'Groceries' (1) and 'Call mom' in no group, `DELETE /groups/1` returns `200 {"id":1,"name":"Groceries"}`. `GET /groups` returns `[]`, and `GET /todos` lists only 'Call mom'.
- **AC184 (R12):** The group and its tasks go in one step, also with requests at the same time.
  - Example: 50 concurrent `POST /todos {"title":"x","groupId":1}` run together with `DELETE /groups/1`. Each POST returns `201` or `400 {"error":"group not found"}`. Afterwards `GET /todos` lists no task with `"groupId":1`. A reader that first gets a `GET /groups` without group 1 never sees a task of group 1 in a later `GET /todos`.
- **AC185 (R13):** An unknown, deleted or non-numeric id returns `404` and changes nothing.
  - Example: A second `DELETE /todos/1`, a second `DELETE /groups/1`, `DELETE /todos/99`, `DELETE /todos/abc`, `DELETE /groups/99` and `DELETE /groups/abc` each return `404 {"error":"not found"}`.
- **AC186 (R13):** A request body is ignored.
  - Example: `DELETE /todos/1` with the body `not json` returns `200` and the task. `DELETE /groups/1` with the body `{"id":2}` deletes group 1, not group 2.
- **AC187 (R14):** Ids are not used again.
  - Example: After task 3, the newest, is deleted, the next `POST /todos` returns `"id":4`. After group 2, the newest, is deleted, the next `POST /groups` returns `"id":3`.
- **AC188 (R15):** Other methods return a JSON `405` with the new `Allow` header.
  - Example: `GET`, `POST` and `PUT` on `/todos/1`, `/todos/abc`, `/groups/1` and `/groups/abc` each return `405 {"error":"method not allowed"}` with `Allow: DELETE, PATCH`. `DELETE /todos` still returns `405` with `Allow: GET, HEAD, POST`.

**Web: behaviour**
- **AC189 (R16):** Deletes are still there after a reload, and the saved format is the same.
  - Example: Delete 'Groceries' and reload: the group and its tasks are still gone. `todo-list.v1` holds only the entry of 'Call mom', unchanged, and `todo-list.groups.v1` holds only 'Home', unchanged. No other key exists. Delete 'Call mom' and reload: it is still gone.
- **AC190 (R17):** The dialog opens with the focus on Cancel and keeps it inside.
  - Example: Press 'Delete Groceries': 'Cancel' has the focus. Tab moves it to 'Delete group', and Tab again to 'Cancel'. Shift+Tab goes the other way. The focus never reaches a control behind the dialog.
- **AC191 (R17):** Cancel and Esc close the dialog and return the focus. A click on the page behind does nothing.
  - Example: Open the question for 'Groceries' and press Esc: the dialog is gone, 'Groceries' and its tasks stay, and 'Delete Groceries' has the focus. 'Cancel' gives the same result. Open it again and click the dimmed page at its top left corner: the dialog stays open.
- **AC192 (R17):** A held key does not answer the question.
  - Example: With the focus on 'Delete Groceries', hold Enter so that it repeats: the dialog opens and stays open. Release Enter and press it once: the dialog closes as with Cancel, and nothing is deleted.
- **AC193 (R17):** The dialog is announced with its title and text.
  - Example: For 'Groceries' there is one element with the role `alertdialog`, the accessible name `Delete "Groceries"?` and the accessible description "Its 3 tasks will be deleted too. This can't be undone."

**iOS: behaviour**
- **AC194 (R18):** Only the trash button deletes, and it never completes the task.
  - Example: Swipe the row 'Buy milk' and the heading 'Groceries' left and right: no new button shows and the stub receives 0 `DELETE`. Tap 'Delete Buy milk': it receives one `DELETE /todos/1` and 0 `POST /todos/1/complete`.
- **AC195 (R19):** The question is a system alert with the stated text and buttons.
  - Example: Tap 'Delete Groceries': one alert titled `Delete "Groceries"?` shows, with "Its 3 tasks will be deleted too. This can't be undone." and exactly the buttons 'Cancel' and 'Delete group'. The app declares 'Cancel' with the cancel role and 'Delete group' with the destructive role, and the kept screenshot shows 'Delete group' in red.
- **AC196 (R20):** The item goes away only after `200`, and repeated taps send one request.
  - Example: The stub delays `DELETE /todos/1` by 5 s. Tap 'Delete Buy milk' 3 times, then the row, then its pencil: 'Buy milk' still shows, no edit field opens, and no spinner or greyed-out button shows. After the answer it is gone. The stub has received one `DELETE /todos/1` and 0 `POST /todos/1/complete`.
- **AC197 (R20):** After a group delete, the app does not load the lists again.
  - Example: Delete 'Groceries': after `200` the heading and its 3 tasks are gone. In total the stub has received one `DELETE /groups/1`, 0 `DELETE /todos/...`, one `GET /groups` and one `GET /todos`.
- **AC198 (R20):** While a group's delete is in flight, its tasks do not respond, but other items do.
  - Example: The stub delays `DELETE /groups/1` by 15 s. During the wait, tap the row 'Buy milk', 'Edit Buy milk', 'Delete Buy milk' and 'Rename Groceries': no request is sent and no edit field opens. Tap 'Delete Call mom': one `DELETE /todos/4` is sent, and 'Call mom' goes away after its `200`.
- **AC199 (R20):** A trash button does nothing while a complete or save of that item, or of a task in that group, is in flight.
  - Example: A unit test holds the answer to the complete of 'Buy milk' and uses the trash of 'Buy milk' and of 'Groceries': no `DELETE` is sent and no question opens. After the answer, the trash of 'Buy milk' sends one `DELETE /todos/1`. A held title save of 'Buy milk' gives the same result.
- **AC200 (R20):** A task added to a group that has been deleted meanwhile is not shown.
  - Example: A unit test sends Add 'Rice' into 'Groceries' and holds the answer, and deletes 'Groceries' with a `200`. The Add then answers `201` with `"groupId":1`: 'Rice' does not show. If it answers `400 {"error":"group not found"}` instead, 'group not found' shows under the task field.
- **AC201 (R21):** Any failure replaces the whole screen.
  - Example: The stub answers `DELETE /todos/1` with `404 {"error":"not found"}`: "Can't reach the server" shows, with no list, field or button. Unit tests map `500`, a timeout, and a `200` with the body `not json` or with `"id":9` to the same state, for tasks and groups.

**Look**
- **AC202 (R22):** Web: the trash button matches the stated values.
  - Example: 'Delete Buy milk' and 'Delete Groceries' are 44x44px with a centred 18x18px icon. The icon has the path `M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5`, stroke width 2 and stroke #5F5F66. The gap between each pencil and its trash button is 0px, and the gap between the name 'Groceries' and its pencil is 4px. The × path `M6 6l12 12M18 6L6 18` is no longer in the page.
- **AC203 (R23):** Web: at 1280x800 the dialog matches the stated values.
  - Example: The dialog is white, 440px wide and centred, 240px below the top of the window, with 16px corners and 24px padding, over a layer of rgba(26, 26, 26, 0.45) that covers the window. The title is 18px semibold (600) #1A1A1A and the text is 15px #55554F. The buttons are 44px high with 10px corners and 15px semibold text, 8px apart, with 'Delete group' at the right inner edge and 'Cancel' to its left. 'Cancel' is white with a 1px #D4D4CD border and #1A1A1A text. 'Delete group' is #B3261E with white text.
- **AC204 (R23):** Web: at 375x667 the dialog keeps its look and fits.
  - Example: The dialog for 'Groceries' is 327px wide with 24px on each side, 240px below the top of the window, and 'Cancel' and 'Delete group' are on one line. For a group named 50 x 'W' the title wraps inside the dialog, and nothing scrolls sideways.
- **AC205 (R23):** Web: the dialog's place does not depend on the scroll position, and both buttons can be reached in a low window.
  - Example: With 40 tasks, at 1280x800, scroll to the last group and press its trash button: the dialog is 240px below the top of the window. At 375x300, 'Cancel' and 'Delete group' can each be brought fully into view and clicked.
- **AC206 (R24):** iOS: the trash button takes the right edge and the pencil is left of it.
  - Example: In the row 'Buy milk' and the heading 'Groceries', the trash button is 44x44 and ends 20 from the right screen edge, and the pencil ends where the trash button starts. Both use the colour #5F5F66. Row and heading heights are unchanged (48 and 44).
- **AC207 (R24):** iOS: long texts and large text sizes leave the trash button usable.
  - Example: With a title of 200 x 'W' in a group named 50 x 'W', and again with the text size 'accessibility large', both trash buttons lie inside the window, do not overlap the text or the pencil, and can be tapped.

**Delivery and proof**
- **AC208 (R25):** The backend PR merges before the iOS PR, and the web app makes no network call.
  - Example: `python3 ci/check_merge_order.py backend.json ios.json`, with the PR data for #21, exits with code 0. The web test for AC105 passes unchanged.
- **AC209 (R26):** Tests follow the naming and proof rules and pass.
  - Example: `go test -v ./...` prints `qa: DELETE /groups/1 → 200 {"id":1,"name":"Groceries"}`. Playwright passes on all 6 projects. Every new iOS UI test is named `testAC<n>…` with n of 167 or more and keeps a screenshot.
- **AC210 (R27):** Only expectations that became impossible change in signed-off tests, and each test keeps its AC ID.
  - Example: Web AC166 now expects exactly 'Create group', 'Rename Groceries', 'Delete Groceries', 'Edit Buy milk' and 'Delete Buy milk'. Each PR description lists its changed tests.
- **AC211 (R28):** The READMEs describe the new behaviour.
  - Example: The backend README shows `curl -i -X DELETE localhost:8090/todos/1` and `curl -i -X DELETE localhost:8090/groups/1`. The web and iOS READMEs describe the trash button and the question. The iOS README also lists AC208 under the merge order and the new UI-test ACs.
- **AC212 (R29):** No out-of-scope control exists.
  - Example: With 'Buy milk' in 'Groceries' and nothing in edit mode, the iOS buttons are exactly Add, Create group, the Group picker, 'Rename Groceries', 'Delete Groceries', 'Edit Buy milk' and 'Delete Buy milk', also after swiping the row and the heading. After 'Delete Buy milk', neither app shows an undo or restore control, and the web page shows 'To-do' without a logo.

## Order and priority
The backend PR merges before the iOS PR. The web PR has no order. (source: `prd.md` Delivery notes) The iOS parts of R1 to R10 follow the same rule, but have no line because those requirements also cover the web.

- Before: R11 before R18
- Before: R11 before R19
- Before: R11 before R20
- Before: R11 before R21
- Before: R11 before R24
- Before: R12 before R18
- Before: R12 before R19
- Before: R12 before R20
- Before: R12 before R21
- Before: R12 before R24
- Before: R13 before R18
- Before: R13 before R19
- Before: R13 before R20
- Before: R13 before R21
- Before: R13 before R24
- Before: R14 before R18
- Before: R14 before R19
- Before: R14 before R20
- Before: R14 before R21
- Before: R14 before R24
- Before: R15 before R18
- Before: R15 before R19
- Before: R15 before R20
- Before: R15 before R21
- Before: R15 before R24

## Assumptions

**Unanswered questions**
- None. The one blocking question, about the design, is answered with the attached file. The artifact link was not opened; the attached file is what counts.

**Conflicts and how they are settled**
- **iPhone question:** the design draws a custom card with a #B3261E button. The PRD asks for the standard iOS alert, so only the wording and the button order are taken from the design. iOS may stack the buttons at large text sizes.
- **Earlier scope rules:** #8, #13 and #17 rule out deleting groups, and deleting tasks on the iPhone. This PRD replaces those rules.
- **Design prototype versus shipped apps:** only the trash icon, its place and the web dialog are taken from the design. Clickable task titles, wrapping controls at 375px, the sample task order and the logo screens are not built.
- **375px dialog:** the design has no drawing for it. The size in R23 comes from the layout in the design's HTML.

**Signed-off tests to update**
- **Backend, named in the PRD:** AC37 in `routes_test.go` (`DELETE /todos/1` becomes `200` with the task, so `PATCH /todos/1` needs to run before it or on another task to keep its `400`), and AC133 in `edit_task_test.go` and `rename_group_test.go` (`DELETE` leaves the list of `405` methods, and `Allow` becomes `DELETE, PATCH`).
- **Backend, found in the code:** AC85 in `groups_test.go` expects `Allow: PATCH` on `/groups/1`. It becomes `DELETE, PATCH`.
- **Web, named in the PRD:** AC108 in `src/App.groups.test.tsx` and `e2e/groups.spec.ts`, and AC166 in `src/App.edit.test.tsx` and `e2e/edit.spec.ts` ('Delete Groceries' joins the list after 'Rename Groceries'; in `e2e/groups.spec.ts` the counts 3 and 4 become 4 and 5). AC150 in `e2e/look.spec.ts` expects #6B6B66 for Delete, which becomes #5F5F66.
- **Web, found in the code:** AC137 in `e2e/edit.spec.ts` expects one Delete button while 'Buy milk' is edited. 'Delete Groceries' now shows too.
- **iOS unit test, named in the PRD:** AC37 in `ScopeTests.swift` allows `DELETE` and the two new requests. The bans on swipe actions, `.onDelete` and `EditButton` stay.
- **iOS UI tests, named in the PRD, one trash button more per visible task and group:** AC37 in `ScopeUITests.swift` (5 becomes 7, and only 'Delete Buy milk' and 'Delete Call mom' may contain 'Delete'), AC41 (5 becomes 7) and AC59 (4 becomes 5) in `SearchUITests.swift`, AC70 in `GroupListUITests.swift` (7 becomes 11), and AC108 in `GroupControlsUITests.swift` (5 becomes 7, and only 'Delete Groceries' and 'Delete Buy milk' may contain 'Delete').
- **iOS UI tests, found in the code:** AC166 in `EditModeUITests.swift` (two more labels). In `ListLookUITests.swift`, AC157 (the pencil now ends 64 from the right screen edge, not 20) and AC140 (the tap 'right of the pencil' moves to the right of the trash button).
- **iOS UI-test helper, found in the code:** `groupPickerOptions` in `UITestSupport.swift` takes every button in a collection view as a menu option and leaves out pencils by their ids. It must leave out the trash buttons too.
- `TestConventionTests.swift` pins the names of several changed iOS tests, so those names stay.
- If another test turns out to be impossible, the same rule applies and it is added to the PR's list.

**Smaller choices**
- The 'under 5 seconds' goal is a goal, not a timed AC, as in #13 and #17.
- The number in the question is the count at the moment it opens. Delete group deletes every task in the group at the moment of the delete.
- After a delete, the app does not move the focus to another control, as with task deletes on the web today. The PRD sets the focus only for opening the dialog and for Cancel.
- The trash button is hidden, not disabled, in edit mode, and comes back when the edit ends.
- During a search, a group whose last matching task is deleted is hidden until the search changes, as today.
- On iOS, if a task in a group is being edited while the group's delete is in flight, Save does nothing, and the edit ends when the `200` arrives. This follows the rule for the other taps on that group's tasks.
- On iOS, if another request fails while the question is open, "Can't reach the server" replaces the screen and the question goes away. A late success never hides that screen, as today.
- On iOS, when a late Add answers `201` for a deleted group, the task field is cleared as after any accepted Add.
- A task and a group with the same text have trash buttons with the same name, because the PRD fixes the name. Tests tell them apart by place or id.
- Suggested iOS ids: `delete-todo-<id>` and `delete-group-<id>`.
- With two web tabs open, the last write still wins for each storage key, as in #13 and #17.
- The look is proved by the stated values, as in #17: Playwright checks sizes, positions and computed colours on the web, and QA compares the kept iPhone screenshots with the design by eye. No pixel-by-pixel comparison is made.
- `ci/check_merge_order.py` is reused as it is. Its output still says AC2, also for AC208.
- AC208 to AC211 are partly process checks. QA confirms them from the PRs, test names, READMEs and CI logs.

## Smoke checklist
- [ ] Web: press the trash button on an open and on a done task. Each goes away at once, with no question. Reload: both are still gone.
- [ ] Web: press the trash button on a group with 3 tasks. The question names the group and says 3 tasks. Cancel changes nothing, and Delete group removes the heading and the tasks. Reload: they are still gone.
- [ ] Web: delete an empty group. No question shows.
- [ ] Web: search so that only 1 of 3 tasks shows, then press the group's trash button. The question still says 3 tasks.
- [ ] Web: use only the keyboard. Open the question, move with Tab, close it with Esc. The focus is back on the trash button. Do this in real Safari too.
- [ ] Web: click the dimmed page behind the question. Nothing happens.
- [ ] Web: compare the list and the question with the design at 1280px. Open the question at about 375px wide: both buttons are on one line and nothing scrolls sideways.
- [ ] Web: start editing a task, delete another task, then delete the edited task's group. The edit stays open the first time and ends the second time.
- [ ] Web and iOS: pick a group, then delete it. The picker shows 'No group'. Create a group with the same name: it works.
- [ ] Backend: with `curl`, delete task 1 (`200`), delete it again (`404`), delete a group with tasks (`200`) and list the tasks: none of that group is left. `curl -i localhost:8090/groups/1` returns `405` with `Allow: DELETE, PATCH`.
- [ ] iOS with the local backend: delete a task, an empty group and a group with tasks, then relaunch. All are still gone.
- [ ] iOS: swipe a row and a heading. Nothing shows. Tap the trash button of a task: it is deleted, not completed.
- [ ] iOS: stop the backend and delete a task. "Can't reach the server" replaces the screen.
- [ ] iOS: compare the list with the design, and check the question's title, text, button order and red Delete group button.
- [ ] iOS: at a large text size and with a long title, the pencil and the trash button are separate and easy to tap.
- [ ] iOS: with VoiceOver on, the trash buttons read 'Delete Buy milk' and 'Delete Groceries', and the question is read out.
- [ ] All three PRs pass CI and list their changed tests. The backend PR merged before the iOS PR.
- [ ] On the Mac, the README's UI-test command passes, and the `.xcresult` holds a screenshot for each new UI-test AC.
