# Spec: Edit tasks and groups (#17)

## Intent
Once a task or a group is created, its text is fixed. To fix a typo on the web, people delete the task and add it again. On the iPhone, and for any group, they can't fix it at all. This delivery lets a person correct a task title or a group name in place on both apps, without losing the task's place, group or done state. It also gives both apps the look of the attached design. The goal is a correction in under 5 seconds. The work is done when the QA report shows every AC passing with its proof and the QA owner approves it. (source: `prd.md` Problem, Goal, Success measure; answer on the design's scope)

## Design
- Files: To-do app design web and iOS (1).html

## Requirements
R1 to R20 use the PRD's numbers. In the sources, 'design' means the file named above, and 'decision' means an entry in the delivery's list of decisions.

**Both apps**
- **R1:** Every task, open or done, has a pencil button named 'Edit <title>', and every group heading has one named 'Rename <name>'. The group's pencil sits next to the heading, not inside it. Tasks in 'No group' have no heading, so there is nothing to rename there. (source: `prd.md` Requirement 1; design; decision from `relay-pilot/src/App.groups.test.tsx`)
- **R2:** The pencil replaces the text with a single-line field that holds the current text, focused and fully selected, with Save and Cancel next to it. On the iPhone, Cancel is an × button named 'Cancel'. (source: `prd.md` Requirement 2; design)
- **R3:** Save or Enter/Return saves the trimmed text. Cancel keeps the old text. On the web, Esc also cancels, and focus returns to the item's pencil after Save or Cancel if the item is still visible. (source: `prd.md` Requirement 3; decision from PRD)
- **R4:** Only one task or group is in edit mode. Starting another edit drops the unsaved text of the first. Nothing else ends an edit: clicking elsewhere, adding a task, creating a group, searching, or ticking the task on the web leaves it open with its unsaved text. (source: `prd.md` Requirement 4; decisions from PRD and `relay-pilot/src/TaskList.tsx`)
- **R5:** While the field is empty or holds only spaces, Save is disabled and Enter/Return does nothing. (source: `prd.md` Requirement 5)
- **R6:** A task title follows the rules for adding a task: trimmed, 1-200 characters, counted in grapheme clusters. A longer title is not saved and shows a message under the field: 'Keep it under 200 characters.' on the web, 'title must be 1-200 characters' on the iPhone. The iPhone sends the long title and shows the API's message. (source: `prd.md` Requirement 6; decisions from `relay-pilot-backend/server.go` and `relay-pilot-ios/TodoApp/TodoListModel.swift`)
- **R7:** A group name follows the rules for creating a group: trimmed, 1-50 characters, unique ignoring case but not accents. Errors show under the field: 'Group name must be 1-50 characters' or 'A group with this name already exists'. The iPhone checks this before it sends anything. The group being renamed is left out of the duplicate check, so it may keep its name or change only its case. (source: `prd.md` Requirement 7; decision from `relay-pilot-backend/store.go`)
- **R8:** After an error the field stays open with the typed text. On the web the message hides when the text becomes valid. On the iPhone it hides on any edit and comes back on Save if the text is still not valid. (source: `prd.md` Requirement 8; decision from PRD)
- **R9:** A saved edit keeps the task's order, group and done state, and the group's place. A renamed group shows its new name in the Group picker and stays picked if it was picked. (source: `prd.md` Requirement 9)
- **R10:** Search uses the new title as soon as it is saved. An edited task that no longer matches the active search is hidden until the search changes. (source: `prd.md` Requirement 10)

**Backend (`relay-pilot-backend`)**
- **R11:** `PATCH /todos/{id}` with a valid title returns `200` and the updated task. Only the title changes; other fields are ignored. A bad, missing or non-string title, malformed JSON, or a body over 1 MiB returns `400 {"error":"title must be 1-200 characters"}`. (source: `prd.md` Requirement 11; decision from `relay-pilot-backend/server.go`)
- **R12:** `PATCH /groups/{id}` with a valid name returns `200` and the updated group. The same kinds of bad body return `400 {"error":"group name must be 1-50 characters"}`. A name used by another group, ignoring case, returns `409 {"error":"group already exists"}`. The check and the rename happen under one lock. (source: `prd.md` Requirement 12; decisions from `relay-pilot-backend/server.go` and `relay-pilot-backend/store.go`)
- **R13:** An unknown or non-numeric id returns `404 {"error":"not found"}` on both endpoints, whatever the body is. The id is checked before the body. (source: `prd.md` Requirement 13; decision from `relay-pilot-backend/server.go`)
- **R14:** Any other method on `/todos/{id}` and `/groups/{id}` returns `405 {"error":"method not allowed"}` with `Allow: PATCH`, whatever the id is. `/todos/` and `/groups/` without an id stay `404`. (source: `prd.md` Requirement 14; decision from `relay-pilot-backend/server.go`)

**Web (`relay-pilot`)**
- **R15:** Edits are saved on the device straight away and are the same after reopening. The storage keys and format do not change, and older lists open as they are. Saving unchanged text closes the field and changes nothing. (source: `prd.md` Requirement 15; decisions from `relay-pilot/src/storage.ts` and PRD)
- **R16:** Line breaks pasted into the edit field become spaces. Delete is hidden only on the task being edited. (source: `prd.md` Requirement 16; decision from PRD)

**iOS (`relay-pilot-ios`)**
- **R17:** Tapping an open task still completes it. Only the pencil starts an edit, tapping the pencil never completes the task, and tapping a row in edit mode does not complete it. (source: `prd.md` Requirement 17; decision from `relay-pilot-ios/TodoApp/TodoListView.swift`)
- **R18:** Save is not optimistic: the new text shows only after `200`. Until the server answers, Save, the field, × and the other pencils do nothing, and nothing new shows on screen. After a `200` to a title edit, only the title is updated. (source: `prd.md` Requirement 18; answer on taps during a save; decisions from `relay-pilot-ios/TodoApp/TodoListModel.swift` and `relay-pilot-ios/TodoApp/TodoListView.swift`)
- **R19:** A `400` or `409` shows the API's message under the field, which stays open. Any other failure, including `404`, replaces the whole screen with 'Can't reach the server' until the next launch. (source: `prd.md` Requirement 19; decision from `relay-pilot-ios/TodoApp/TodoListModel.swift`)
- **R20:** Saving text that has not changed after trimming closes the field and sends no request. (source: `prd.md` Requirement 20; decision from PRD)

**Look**
- **R21:** The web app takes the design's look: page, title, white cards, fields, buttons, list rows, group headings and icons. Delete shows an × icon and keeps its accessible name. At 375px the Group picker stays beside the task field and Create group beside the New group field. (source: design; answer on the design's scope; decisions from `relay-pilot/src/TaskList.tsx` and `relay-pilot/e2e/groups.spec.ts`)
- **R22:** Web edit mode: at 1280px the field, Save and Cancel sit on one line with the error message under them. At 375px the field takes the full width of its row, the message comes directly under it, and Save and Cancel sit side by side on the line below. Task and group edits look the same. (source: design; answer on the 375px layout)
- **R23:** The iPhone app takes the design's look, with a large 'To-do' title on the loaded screen only. The Group picker keeps its native menu, the row icons keep their system symbols, and text still grows with the system text size. (source: design; answer on the design's scope; decisions from `relay-pilot-ios/TodoApp/TodoListView.swift`, `GroupPicker.swift` and `relay-pilot-ios/TodoAppTests/TodoRowStyleTests.swift`)
- **R24:** iPhone edit mode: one line with the field, then ×, then Save. A task keeps its round icon in front of the field. The error message shows under that line. (source: design)
- **R25:** Both apps use the Inter font, bundled with the app and not loaded from the network. (source: design; decisions from `relay-pilot/tests/repo.test.ts` and `relay-pilot-ios/TodoApp/Info.plist`)
- **R26:** States the design does not show keep their text and behaviour and take the design's font and colours: loading, the empty state, the no-match text and the errors under the add fields. (source: decision from `relay-pilot/src/App.tsx`)

**Delivery and proof**
- **R27:** Code goes in all three repos. The backend PR merges before the iOS PR. The web PR has no merge order. The web app makes no network call; only the iPhone app uses the new endpoints. (source: `prd.md` Delivery notes; decision from PRD)
- **R28:** Every test of new behaviour names its AC, from AC109 on. Backend AC tests log a `qa:` line. The web suites pass on Chromium, Firefox and WebKit at 1280x800 and 375x667. iOS UI-test ACs use the in-process stub server, which also serves both `PATCH` endpoints, and end with a kept screenshot. (source: `prd.md` Delivery notes; decision from PRD)
- **R29:** In signed-off tests, only the expectations that the pencil or the restyle makes impossible are updated. Each test keeps its AC ID and its other checks, and every changed test is listed in this spec and in the PR. (source: `prd.md` Delivery notes; answer on signed-off tests; decision from `relay-pilot/e2e/groups.spec.ts`)
- **R30:** Out of scope: deleting a group, deleting a task on the iPhone, moving a task to another group, undo, edit history, editing several items at once, and syncing between the web and the iPhone. (source: `prd.md` Out of scope, without 'Restyling either app', which the answer on the design's scope drops)

## Acceptance criteria
Each AC applies to both apps unless it names one. A shared AC keeps its number in each repo. Web sizes are in px, iPhone sizes in points at the default text size, each within 1 of the stated value.

**Both apps: editing**
- **AC109 (R1):** Every task and every group heading has exactly one pencil, named after its text.
  - Example: With 'Call mom' in 'No group', and 'Buy milk' (open) and 'Eggs' (done) in 'Groceries', the pencils are exactly 'Edit Call mom', 'Rename Groceries', 'Edit Buy milk' and 'Edit Eggs'. The heading's text is exactly 'Groceries'.
- **AC110 (R2):** The pencil opens a focused field with the current text fully selected, plus Save and Cancel.
  - Example: Press 'Edit Buy milk': a field named 'Task title' holds 'Buy milk', and typing 'Oat milk' without clearing gives exactly 'Oat milk'. Buttons named 'Save' and 'Cancel' show. 'Rename Groceries' opens a field named 'Group name' with 'Groceries'.
- **AC111 (R3):** Save and Enter/Return both save the trimmed text and close the field.
  - Example: Edit 'Buy milk' to '  Oat milk  ' and press Save: 'Oat milk' shows. Edit it to 'Soy milk' and press Enter: 'Soy milk' shows and no edit field is open.
- **AC112 (R3):** Cancel, and Esc on the web, bring back the old text.
  - Example: Edit 'Buy milk' to 'Oat milk' and press Cancel (× on the iPhone): 'Buy milk' shows. On the web, Esc gives the same result.
- **AC113 (R4):** Starting another edit drops the first one.
  - Example: Type 'Oat milk' over 'Buy milk' without saving, then press 'Rename Work': 'Buy milk' shows again, and the only edit field holds 'Work'.
- **AC114 (R4):** An open edit survives adding a task, creating a group, searching and clicking elsewhere.
  - Example: Type 'Oat milk' over 'Buy milk'. Add 'Call dad', create 'Home', click an empty part of the page, then search 'boss' so that the item is hidden. After clearing the search, the field is open and holds 'Oat milk'. The saved title is still 'Buy milk'.
- **AC115 (R5):** Empty text cannot be saved.
  - Example: Clear the field, then type three spaces: Save is disabled both times, Enter leaves the field open, and no message shows. On iOS the stub receives 0 `PATCH`.
- **AC116 (R6):** Web: a title over 200 characters is rejected and keeps the typed text.
  - Example: 201 x 'a' and Enter shows 'Keep it under 200 characters.' under the field, which still holds 201 x 'a'. 200 thumbs-up emoji are saved.
- **AC117 (R6):** iOS: a title over 200 characters is sent, and the API's message shows.
  - Example: Save 201 x 'a' while the stub answers `400 {"error":"title must be 1-200 characters"}`: one `PATCH /todos/1` is sent, the message 'title must be 1-200 characters' shows under the field, and the text stays.
- **AC118 (R7):** A group name that is too long or taken is rejected and keeps the typed text.
  - Example: With 'Groceries' and 'Work', rename 'Groceries' to 'Work': 'A group with this name already exists' shows and the field holds 'Work'. ' work ' gives the same message. 51 x 'a' shows 'Group name must be 1-50 characters'. On iOS the stub receives 0 `PATCH`.
- **AC119 (R7):** A group may change only its case, and accents count as different.
  - Example: 'groceries' renamed to 'Groceries' is saved. With 'Cafe' and 'Work', renaming 'Work' to 'Café' is saved.
- **AC120 (R8):** Web: the message stays until the text is valid.
  - Example: 202 x 'a' and Save shows the message. After one Backspace (201) it still shows. After a second (200) it is gone and the field is still open.
- **AC121 (R8):** iOS: the message hides on any edit and comes back on Save.
  - Example: 'Work' is taken. Renaming 'Groceries' to 'Work' shows the message. Deleting the 'k' hides it. Typing 'k' again shows no message until Save is tapped, and then it shows again.
- **AC122 (R9):** A task keeps its place, group and done state.
  - Example: 'Groceries' shows 'Buy bread', 'Buy milk', 'Eggs' (done). Edit 'Buy milk' to 'Oat milk' and 'Eggs' to 'Brown eggs': the group shows 'Buy bread', 'Oat milk', 'Brown eggs', and 'Brown eggs' is still done and struck through.
- **AC123 (R9):** A renamed group changes its heading and the picker, and keeps its place and tasks.
  - Example: With 'Groceries' picked and listed above 'Work', rename it to 'Food': the headings are 'Food', 'Work'. The picker shows 'Food' and offers 'No group', 'Food', 'Work'. Adding 'Rice' puts it under 'Food'.
- **AC124 (R10):** Search uses the new title at once.
  - Example: Search 'milk' with 'Buy milk' as the only match, and edit it to 'Buy rice': 'No tasks match your search.' shows. Searching 'rice' shows 'Buy rice'.

**Backend**
- **AC125 (R11):** A valid title is trimmed and saved, and nothing else changes.
  - Example: `PATCH /todos/1 {"title":"  Oat milk  "}` on the open task 'Buy milk' in group 1 returns `200 {"id":1,"title":"Oat milk","done":false,"groupId":1}`, and `GET /todos` lists it in the same position.
- **AC126 (R11):** Other fields are ignored.
  - Example: `PATCH /todos/1 {"title":"Oat milk","done":true,"groupId":2,"id":9}` on that task returns `200 {"id":1,"title":"Oat milk","done":false,"groupId":1}`. A done task stays `"done":true` after a title edit.
- **AC127 (R11):** A bad title returns `400` and changes nothing.
  - Example: `{"title":""}`, `{"title":"   "}`, `{}`, `{"title":null}`, `{"title":42}`, `{"title":`, 201 thumbs-up emoji and a body over 1 MiB each return `400 {"error":"title must be 1-200 characters"}`, and the title is unchanged. 200 thumbs-up emoji return `200`.
- **AC128 (R12):** A valid name renames the group in place.
  - Example: With 'Groceries' (1) and 'Work' (2), `PATCH /groups/1 {"name":" Food "}` returns `200 {"id":1,"name":"Food"}`. `GET /groups` returns `[{"id":1,"name":"Food"},{"id":2,"name":"Work"}]`.
- **AC129 (R12):** A bad name returns `400` and changes nothing.
  - Example: `{"name":""}`, `{}`, `{"name":42}`, `{"name":`, 51 thumbs-up emoji and a body over 1 MiB each return `400 {"error":"group name must be 1-50 characters"}`. 50 thumbs-up emoji return `200`.
- **AC130 (R12):** A name used by another group returns `409`; the group's own name does not.
  - Example: With 'Groceries' (1) and 'Work' (2), `PATCH /groups/1 {"name":"work"}` returns `409 {"error":"group already exists"}`, and `PATCH /groups/1 {"name":"groceries"}` returns `200 {"id":1,"name":"groceries"}`.
- **AC131 (R12):** Renames at the same time never create a duplicate.
  - Example: With 50 groups, 50 concurrent requests each rename a different group to 'Food': one returns `200`, 49 return `409`, and `GET /groups` holds one 'Food'.
- **AC132 (R13):** An unknown or non-numeric id returns `404`, whatever the body is.
  - Example: With no task 99, `PATCH /todos/99 {"title":"x"}`, `PATCH /todos/99` with the body `not json`, `PATCH /todos/abc {"title":""}`, `PATCH /groups/99 {"name":"x"}` and `PATCH /groups/abc` without a body each return `404 {"error":"not found"}`.
- **AC133 (R14):** Other methods return a JSON `405`.
  - Example: `GET`, `POST`, `PUT` and `DELETE` on `/todos/1`, `/todos/abc`, `/groups/1` and `/groups/abc` each return `405 {"error":"method not allowed"}` with `Allow: PATCH`. `GET /todos/` and `GET /groups/` return `404 {"error":"not found"}`.

**Web: behaviour**
- **AC134 (R15):** Edits are still there after a reload, and only the text changed in storage.
  - Example: Edit 'Buy milk' to 'Oat milk' and rename 'Groceries' to 'Food', then reload: both new texts show. In `todo-list.v1` only that task's `title` differs from before, and in `todo-list.groups.v1` only that group's `name`.
- **AC135 (R15):** Older lists open as they are, and an unchanged save writes nothing.
  - Example: `todo-list.v1` holds 'Buy milk' without a `groupId`. Opening the app, editing it to ' Buy milk ' and pressing Save closes the field, and the stored value is still the same string.
- **AC136 (R16):** Pasted line breaks become spaces.
  - Example: Paste 'Oat', a line break and 'milk' over the selected text: the field holds 'Oat milk', and Enter saves 'Oat milk'. The group name field does the same.
- **AC137 (R16):** Delete is hidden only on the task being edited.
  - Example: With 'Buy milk' and 'Buy bread', editing 'Buy milk' leaves 'Delete Buy bread' as the only Delete button. While 'Groceries' is being renamed, both Delete buttons show.
- **AC138 (R3):** Focus returns to the item's pencil.
  - Example: Edit 'Buy milk' to 'Oat milk' and press Enter: 'Edit Oat milk' has focus. Press 'Rename Groceries' and then Esc: 'Rename Groceries' has focus.
- **AC139 (R4):** Ticking a task that is being edited moves it and keeps the edit open.
  - Example: 'Buy milk' is above 'Buy bread' and its field holds the unsaved text 'Oat milk'. Ticking it moves it below 'Buy bread', and the field still holds 'Oat milk'. Save shows 'Oat milk', ticked and struck through.

**iOS: behaviour**
- **AC140 (R17):** The pencil edits and the row completes.
  - Example: Tap 'Edit Buy milk', then the round icon of that row: the stub receives 0 `POST /todos/1/complete`. Cancel and tap the title 'Buy milk': it receives 1.
- **AC141 (R18):** The new text shows only after `200`, and repeated taps send one request.
  - Example: The stub delays `PATCH /todos/1` by 5 s. Type 'Oat milk' and tap Save 3 times: 'Oat milk' does not show as a title during the wait, then it does. The stub has received one `PATCH /todos/1` with the body `{"title":"Oat milk"}`. Renaming sends `{"name":"Food"}` to `/groups/1`.
- **AC142 (R18):** During a save, the field, × and the other pencils do nothing.
  - Example: During the AC141 wait, tap ×, then 'Edit Call mom', then type 'x' in the field: the field still holds 'Oat milk' and is the only edit field. After `200`, 'Oat milk' shows.
- **AC143 (R18):** An edit and a completion in flight together both count.
  - Example: A unit test starts the edit of task 1 to 'Oat milk' and completes task 1 before the edit's answer. The edit then answers with `"done":false`: the task is 'Oat milk' and done. With the answers in the other order the result is the same.
- **AC144 (R19):** A `400` or `409` shows the API's message and keeps the field open.
  - Example: The stub answers `PATCH /groups/1` with `409 {"error":"group already exists"}`. Renaming 'Groceries' to 'Food' shows 'group already exists' under the field, which still holds 'Food'.
- **AC145 (R19):** Any other failure replaces the whole screen.
  - Example: The stub answers `PATCH /todos/1` with `404 {"error":"not found"}`: 'Can't reach the server' shows, with no list, field or button. Unit tests map `500`, a timeout and a `200` with the body `not json` to the same state, for tasks and groups.
- **AC146 (R20):** Unchanged text sends nothing.
  - Example: Open 'Edit Buy milk', add a space at the end and tap Save: the field closes, 'Buy milk' shows, and the stub has received 0 `PATCH`. 'Rename Groceries' does the same.

**Web: look**
- **AC147 (R21):** The page, title and add card match the stated values.
  - Example: At 1280x800 the page background is #F6F6F3, the content is 720px wide and centred, and 'To-do' is 32px, bold (700), #1A1A1A. The add card is white with a 1px #E6E6E1 border, 16px corners and 20px padding, and a 1px #ECECE7 line separates its two rows. The gap between the title, card, search field and list is 24px.
- **AC148 (R21):** Fields and the Create group button match the stated values.
  - Example: The task, New group and search fields and the picker are 44px high, 16px text, white, with a 1px #D4D4CD border and 10px corners. Placeholders are #76766F. Create group is 44px high, white, with a 1px #2F5BEA border and 15px semibold (600) #2F5BEA text. The search field has a magnifier icon on its left.
- **AC149 (R21):** Each task list is one card of rows.
  - Example: 'Groceries' with three tasks is one white card with a 1px #E6E6E1 border and 16px corners, and 1px #ECECE7 lines between rows. A one-line row is 64px high, with a 20x20px checkbox (accent #2F5BEA) and a 16px title. An open title is #1A1A1A; a done title is #6B6B66 and struck through.
- **AC150 (R21):** Pencil and Delete are 44x44px icon buttons, and headings and empty groups match the stated values.
  - Example: The row 'Buy milk' ends with the pencil and then an × icon named 'Delete Buy milk', and the word 'Delete' is not visible. 'Groceries' is 15px semibold with its pencil right after it. 'No tasks in this group.' is 15px #6B6B66 in a white box with a 1px dashed #D4D4CD border and 16px corners.
- **AC151 (R21):** At 375x667 the add controls stay side by side and nothing scrolls sideways.
  - Example: The picker is on the same line as the task field, and Create group on the same line as the New group field. With a 200-character title and a group named 50 x 'W', also in edit mode, the page is not wider than the window.
- **AC152 (R22):** At 1280x800, edit mode is one line.
  - Example: Editing 'Buy milk' shows the checkbox, the field, Save and Cancel from left to right, each control 44px high with 10px corners. The field has a 2px #2F5BEA border. Save is #2F5BEA with white text, and Cancel is white with a 1px #D4D4CD border. A rename looks the same, without a checkbox.
- **AC153 (R22):** At 375x667, Save and Cancel sit together below the field.
  - Example: Editing 'Buy milk', the field fills the row to the right of the checkbox, and Save and Cancel share one line below it. After saving 201 x 'a', the order from top to bottom is field, message, buttons. In a rename, the field fills the whole width of the list.
- **AC154 (R22):** Error and disabled states are visible and announced.
  - Example: After a duplicate name, the field border is 2px #B3261E and the message is 14px #B3261E with the role 'alert', and the field has `aria-invalid="true"` and is described by the message. With an empty field, Save is disabled at 45% opacity.

**iOS: look**
- **AC155 (R23):** The loaded screen has the title and the controls in the stated order.
  - Example: From top to bottom: 'To-do' (34, bold), the add row, the New group row, the search field, the list. While loading and on 'Can't reach the server', 'To-do' does not show.
- **AC156 (R23):** The controls match the stated values.
  - Example: The screen background is #F2F2F5. The task and New group fields are white, 44 high, with 10 corners and no border. The search field is the same but #E4E4E9, with a magnifier icon. The picker is white with #2F5BEA text and at most 112 wide. Add is #2F5BEA with white text. Create group has a 1pt #2F5BEA border, #2F5BEA text and no fill.
- **AC157 (R23):** Lists, headings and empty groups match the stated values.
  - Example: Each list is a white card with 12 corners, 16 from the screen edges, with #E8E8EC lines between rows. One-line rows are 48 high with a 17 title. The done icon is `checkmark.circle.fill` in #2F5BEA, the open icon is `circle` in #8A8A90, and a done title is #6B6B70 and struck through. 'Groceries' is 13 semibold #5F5F66, and its pencil is at the right edge. 'No tasks in this group.' is 15 #5F5F66 in a white card.
- **AC158 (R23):** Text grows with the system text size.
  - Example: With the text size set to 'accessibility large', the title 'Buy milk' is taller than at the default size, and its pencil can still be tapped.
- **AC159 (R24):** Edit mode is one line with the stated order and look.
  - Example: Editing 'Buy milk' shows the round icon, the field, × and Save from left to right. The field is 44 high with a 2pt #2F5BEA border, × is 44x44, and Save is #2F5BEA text without a fill. Renaming 'Groceries' shows field, × and Save, without an icon.
- **AC160 (R24):** Error and disabled states are visible.
  - Example: After renaming 'Groceries' to the taken name 'Work', the field border is #B3261E and the message is 13 #B3261E under the field, above the group's first task. With an empty field, Save is disabled at 45% opacity.

**Font, other states, delivery and proof**
- **AC161 (R25):** Inter is used and comes from the app itself.
  - Example: Web: the computed font of 'To-do' starts with Inter, the font is loaded, and a Playwright run sees no request to another host. iOS: a unit test loads every Inter font file listed in `Info.plist`.
- **AC162 (R26):** Other states keep their text and take the new look.
  - Example: With nothing saved, 'Nothing to do. Add your first task.' shows in Inter. Adding 201 x 'a' on the web shows 'Keep it under 200 characters.' in #B3261E under the task field. 'No tasks match your search.' is unchanged.
- **AC163 (R27):** The backend PR merges before the iOS PR, and the web app makes no network call.
  - Example: `python3 ci/check_merge_order.py backend.json ios.json`, with the PR data for #17, exits with code 0. The web test for AC105 passes unchanged.
- **AC164 (R28):** Tests follow the naming and proof rules and pass.
  - Example: `go test -v ./...` prints `qa: PATCH /groups/1 {"name":"Food"} → 200 {"id":1,"name":"Food"}`. Playwright passes on all 6 projects. Every new iOS UI test is named `testAC<n>…` with n of 109 or more and keeps a screenshot.
- **AC165 (R29):** Only the signed-off tests listed under Assumptions change, and each keeps its AC ID.
  - Example: Web AC24 now expects exactly two buttons that name the task, 'Edit Buy milk' and 'Delete Buy milk', and still expects one checkbox. Each PR description lists its changed tests.
- **AC166 (R30):** No out-of-scope control exists.
  - Example: With 'Buy milk' in 'Groceries' and nothing in edit mode, the web buttons are exactly 'Create group', 'Rename Groceries', 'Edit Buy milk' and 'Delete Buy milk'. On iOS they are exactly Add, Create group, the Group picker, 'Rename Groceries' and 'Edit Buy milk', also after swiping the row and the heading.

## Order and priority
The backend PR merges before the iOS PR. The web PR has no order. (source: `prd.md` Delivery notes) The iOS parts of R1 to R10 follow the same rule, but have no line because those requirements also cover the web.

- Before: R11 before R17
- Before: R11 before R18
- Before: R11 before R19
- Before: R11 before R20
- Before: R11 before R23
- Before: R11 before R24
- Before: R12 before R17
- Before: R12 before R18
- Before: R12 before R19
- Before: R12 before R20
- Before: R12 before R23
- Before: R12 before R24
- Before: R13 before R17
- Before: R13 before R18
- Before: R13 before R19
- Before: R13 before R20
- Before: R13 before R23
- Before: R13 before R24
- Before: R14 before R17
- Before: R14 before R18
- Before: R14 before R19
- Before: R14 before R20
- Before: R14 before R23
- Before: R14 before R24

## Assumptions

**Unanswered questions**
- **Dark mode on the iPhone (product):** the app always shows the design's light look, also when the phone is in dark mode. This is a visible change, because the app follows dark mode today. Veto it before the iOS PR if dark colours are wanted.
- **When the iPhone message hides (product):** on any edit, as the PRD says, not as in the design's prototype.
- **Proof of the restyle (QA):** the stated values in AC147 to AC162 are the proof. On the web, Playwright checks sizes, positions and computed colours. On iOS, unit tests check the colour, size and font values, UI tests check order, positions and sizes, and QA compares the kept screenshots with the design by eye. No pixel-by-pixel comparison is made.

**Conflicts and how they are settled**
- **Restyling:** the PRD rules it out, and the answer on the design's scope brings it in. The answer is followed.
- **375px edit layout:** one decision calls this question unanswered, but it has an answer with the same content. The answer is followed. 'Full width' for a task means all the space to the right of its checkbox.
- **Design HTML versus current behaviour:** these parts of the prototype are not built: a clickable task title on the web, controls that wrap at 375px, a picker that changes on each tap, rows as buttons on the iPhone, a local title-length check on the iPhone, and loading Inter from Google Fonts.
- **Task order:** the design's sample order on each platform is not a change.

**Signed-off tests to update**
- **Backend, named in the PRD:** AC37 in `routes_test.go` (`DELETE /todos/1` becomes `405`; `PATCH /todos/1` without a body becomes `400`) and AC85 in `groups_test.go` (`GET` and `POST /groups/1` become `405`; `GET /groups/` stays `404`).
- **Web, named in the PRD:** AC26 in `src/App.test.tsx` and `e2e/tick-delete.spec.ts` ('Edit <title>' is allowed), and AC108 in `src/App.groups.test.tsx` and `e2e/groups.spec.ts` (the pencils are allowed, and the visible text 'Delete' becomes an icon).
- **Web, named in the QA question:** AC24 in `src/App.test.tsx` and `e2e/tick-delete.spec.ts`, and AC59 in `src/App.search.test.tsx` and `e2e/search.spec.ts`.
- **iOS unit test:** AC37 in `ScopeTests.swift` allows `PATCH` and the two new requests. The bans on `DELETE`, `EditButton`, swipe actions, context menus and toolbars stay.
- **iOS UI tests, button counts with one pencil per visible task and group:** AC37 in `ScopeUITests.swift` (3 becomes 5, and only the labels 'Edit Buy milk' and 'Edit Call mom' may contain 'Edit'), AC41 (5) and AC59 (4) in `SearchUITests.swift`, AC70 in `GroupListUITests.swift` (7), and AC108 in `GroupControlsUITests.swift` (5, and only 'Rename Groceries' may contain 'Rename').
- **iOS UI tests, tap point:** AC29 in `CompleteTaskUITests.swift` taps at 85% of the width, where the pencil now is. It moves left to an empty part of the row.
- **iOS UI-test helper, also found in the code:** `groupPickerOptions` in `UITestSupport.swift` takes every button in a collection view as a menu option. The list now holds pencils, so the helper must leave them out. AC68, AC69, AC99, AC100 and AC102 use it, and their checks stay.
- If another test turns out to be impossible, the same rule applies and it is added to the PR's list.

**Smaller choices**
- The 'under 5 seconds' goal is a goal, not a timed AC, as in #13.
- The web switches to the narrow edit layout at 600px wide or less. The design and the tests fix only 1280px and 375px.
- The web add card is not a `section` element, because AC101 takes the first `section` as the first group.
- If an edited web task is hidden by the search after Save, focus is not moved to another control.
- On the web, Enter or Esc pressed while an input method is still composing text does not save or cancel, as in the design's HTML.
- Characters that Inter does not cover use the system font. The font's licence file is added next to the font files. The weights are the ones the design uses: 400, 600 and 700, plus 500 on the iPhone.
- The design shows no hover or focus style for buttons, so the browser's focus outline stays.
- On iOS, a `400` or `409` without a readable message counts as 'any other failure', and a late success never hides 'Can't reach the server', as today.
- On iOS, only the edit is blocked during a save. Adding, creating a group, searching and completing other tasks still work.
- Suggested iOS ids: `edit-todo-<id>`, `rename-group-<id>`, `edit-field`, `edit-save`, `edit-cancel`, `edit-error`.
- With two web tabs open, the last write still wins for each storage key, as in #13.
- Each repo's README is updated where it describes endpoints, app behaviour, the merge-order check or the list of UI-test ACs.
- AC163 to AC165 are partly process checks. QA confirms them from the PRs, test names and CI logs.

## Smoke checklist
- [ ] Web: edit 'Buy milk' to 'Oat milk' with Enter, then reload. The title is still there, in the same place and group.
- [ ] Web: edit a done task. It stays done and struck through.
- [ ] Web: change a title, then press Cancel, and once more with Esc. The old text is back both times.
- [ ] Web: rename 'Groceries' to 'Work' when 'Work' exists. The message shows, the text stays, and typing 'Works' hides the message.
- [ ] Web: rename the picked group. The heading and the picker both show the new name.
- [ ] Web: start an edit, search so that the task is hidden, then clear the search. The unsaved text is still there.
- [ ] Web: at about 375px wide in real Safari, edit a task and a group, also with an error. Save and Cancel sit together below the field, and nothing scrolls sideways.
- [ ] Web: compare the page with the design at 1280px: normal list, task edit, and group rename with an error.
- [ ] Web: open a browser profile with a list saved before this change. Every task and group is there.
- [ ] Backend: with `curl`, rename group 1 to 'Food' (`200`), to the name of group 2 (`409`) and to an empty name (`400`). Try id 99 (`404`) and `DELETE /groups/1` (`405`).
- [ ] iOS with the local backend: edit a task and rename a group, then relaunch. Both new texts load.
- [ ] iOS: tap a pencil. The task is not completed. Cancel and tap the row: it is completed.
- [ ] iOS: save a title of more than 200 characters. 'title must be 1-200 characters' shows under the field and the text stays.
- [ ] iOS: stop the backend and save an edit. 'Can't reach the server' replaces the whole screen.
- [ ] iOS: with the keyboard open, edit the last task in a long list. The field, × and Save are visible and usable.
- [ ] iOS: compare the app with the design: normal list, task edit, and group rename with an error.
- [ ] iOS: turn on dark mode, then a large text size. The app keeps its light look, and all text is readable.
- [ ] iOS: with VoiceOver on, the pencils read 'Edit Buy milk' and 'Rename Groceries', and × reads 'Cancel'.
- [ ] All three PRs pass CI and list their changed tests. The backend PR merged before the iOS PR.
- [ ] On the Mac, the README's UI-test command passes, and the `.xcresult` holds a screenshot for each new UI-test AC.
