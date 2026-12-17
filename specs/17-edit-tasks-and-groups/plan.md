# Plan: edit-tasks-and-groups

- Status: approved
- Spec: `specs/edit-tasks-and-groups/spec.md`
- Branch: `feature/edit-tasks-and-groups`, one branch with this name in each repo. Each slice is a PR stacked on its repo's branch; the branch merges to `main` when that repo's last slice is in.

## Approach

| Option | How | Trade-off |
|---|---|---|
| **A. Behaviour first, then look: two web slices, one backend slice, two iOS slices** | Each app first gets working edits in its current look, then the design's look for the whole app, including edit mode. | Every slice can be shown working and stays at or under about 1500 lines. A few style lines and one signed-off web test (AC108) change twice. |
| B. Look first, then behaviour | As A, but each app is restyled before it can edit. | Edit mode is styled only once. The value people asked for comes last, and the pencil and edit-mode look cannot be proven until then. |
| C. One slice per repo | Behaviour and look together in each app. | Fewest PRs. The web slice would be about 2100 lines and the iOS slice about 2450, so a layout problem and an edit bug would land in the same PR. |

**Choice: A.** Editing is the goal of the delivery and the restyle is a separate, visible change on top. The cut follows the spec's own split between behaviour ACs and look ACs.

**Effect on slices:**
- S1 and S3 are web, S2 is the backend, S4 and S5 are iOS.
- S2 comes before S4 and S5. This honours every `Before:` line (R11 to R14 before R17 to R20, R23 and R24).
- S1 and S2 do not depend on each other and can be built at the same time. The web PR has no merge order (R27).
- 'The iOS PR' in R27 and AC163 means the PR that merges the iOS feature branch into `main`. It merges after the backend's.
- Users see the new behaviour and the new look together, because each branch merges only after its last slice.

**Design:** the look follows `To-do app design web and iOS (1).html`. It shows the normal list, a task edit and a group rename with an error, each on web and iPhone, and all six can be read. It has no 375px web screen, so that layout follows R21, R22 and AC151 to AC153. Where the design and the spec differ, the spec wins. S1 and S4 take only placement and control order from it; S3 and S5 take the exact values.

**Web design (S1, S3):**
- One edit state in `App` holds the item kind, its id, the typed text and the error. This gives 'only one edit at a time', and the text survives a search that hides the row (AC114).
- Focus and select-all happen only when a pencil is pressed. When a hidden row comes back after a search, the field must not take focus from the search field.
- One edit-form component serves tasks and groups. It reuses `checkTitle`, `checkGroupName` and `useJoinedPaste`. The group check gets the list without the group being renamed.
- The reducer gains an edit action that changes only `title`. An unchanged save must not dispatch at all, because any new array is written to storage (AC135).
- `li.task`, `.task-title`, `section` and the list labels stay, because signed-off tests select on them. The add card is not a `section`, and the search field stays outside any form.
- No source file may contain `/todos` or `/groups`, also not as an import path, or AC38 and AC105 fail.
- The Inter files and their licence are stored in the repo and loaded with a local `@font-face`.

**Backend design (S2):**
- `PATCH /todos/{id}` and `PATCH /groups/{id}` check the id first, then the body. Nothing can be deleted, so an id that exists stays valid.
- The store gets one method to change a title and one to rename a group. The duplicate check and the rename share one lock and skip the group itself.
- A fallback without a method on both paths returns `405` with `Allow: PATCH`. It does not match `/todos/` or `/groups/`, which stay `404`.
- The concurrent test for AC131 must log its own `qa:` line.

**iOS design (S4, S5):**
- The edit state lives in `TodoListModel`, so it survives searching and list updates. A saving flag blocks Save, the field, × and all pencils. Adding, creating a group, searching and completing other tasks still work.
- A `200` to an edit changes only the title or the name. `complete()` replaces the whole task today; it must change only `done`, or a late answer could bring back the old title (AC143).
- The pencil is a real button with its own tap area, next to the row's tap gesture and not under it (AC140).
- No app source may contain `EditButton`, `.toolbar` or `.contextMenu`, also not inside a longer type name, because the scope tests search for that text. 'To-do' is therefore a plain text title.
- Colours, sizes and font names go in one place that unit tests can read (AC156, AC157). Font sizes scale with the system text size (AC158).
- The light look is set for the whole app, including the loading and server-down screens.

**Clash recorded (not resolved silently): ACs that cover more than one repo**
- Every AC must sit in exactly one slice and every slice changes one repo, so shared ACs cannot be split. The #10 and #13 plans had the same clash; this plan handles it the same way.
- Shared app ACs are listed under the web slices for tracing. Their iOS side must still be built and proven, with the same AC numbers:
  - **S4:** AC109 to AC115, AC118, AC119, AC122 to AC124 and AC166.
  - **S5:** AC161 and AC162.
- AC163 to AC165 cover the whole delivery and can only be confirmed at the end, so they are under S5. Every slice must follow the test rules (R28) and list its changed signed-off tests in its own PR (R29).
- The part of AC163 that runs `check_merge_order.py` can only be confirmed after the backend PR has merged.
- A shared AC passes only when every repo it covers is done. QA checks each side.

**Signed-off tests that change, by slice (R29):**
- **S1:** AC24, AC26, AC59 and AC108 (Vitest and Playwright): the pencils are allowed.
- **S2:** AC37 in `routes_test.go` and AC85 in `groups_test.go`.
- **S3:** AC108 in `e2e/groups.spec.ts` again: the visible text 'Delete' becomes an icon.
- **S4:** AC37 in `ScopeTests.swift`; the button counts in AC37, AC41, AC59, AC70 and AC108; the tap point in AC29; and the `groupPickerOptions` helper.
- **S5:** none expected. If the restyle makes one impossible, it is added to the PR's list.

**Risks:**
- iOS CI runs unit tests only, so a broken UI test does not fail the PR. Run the README's UI-test command on a Mac for S4 and S5.
- AC142: a disabled text field can lose focus, and an enabled one can briefly show a typed character. Prove the blocked field early in S4.
- AC156 caps the picker at 112 points, while a signed-off test in `GroupControlsUITests.swift` expects a long group name to make it wider than 'No group'. The design draws 'No group' at about 103 points, so the margin is small. Check this first in S5.
- AC147 to AC154 need exact sizes in three browsers, and native controls such as the picker and the search field differ most. Check them in WebKit and Firefox early in S3.
- Dark mode goes away on the iPhone. This is the spec's assumption; veto it before S5 starts if dark colours are wanted.

## Slices

### S1: Edit a task title or rename a group in the web app
- ACs: AC109, AC110, AC111, AC112, AC113, AC114, AC115, AC116, AC118, AC119, AC120, AC122, AC123, AC124, AC134, AC135, AC136, AC137, AC138, AC139, AC166
- Repo: mamreezaa/relay-pilot
- Design: To-do app design web and iOS (1).html
- Depends on: none
- Why here: value. It delivers the correction people asked for, has no dependency, and settles the shared edit rules early with fast Vitest and Playwright feedback. Tasks and groups stay together because they share one edit state and one form, and AC113 needs both.
- Size: L (~1300 lines: edit state, edit form, pencils, reducer and group rename, focus handling, Vitest and Playwright tests, updates to signed-off tests, README)

### S2: Change a task title or group name over the HTTP API
- ACs: AC125, AC126, AC127, AC128, AC129, AC130, AC131, AC132, AC133
- Repo: mamreezaa/relay-pilot-backend
- Depends on: none
- Why here: dependency and spec order. R11 to R14 come before R17 to R20, R23 and R24, and the backend PR merges before the iOS PR (R27).
- Size: M (~600 lines: two store methods, two handlers and their 405 fallbacks, 9 AC tests with `qa:` logs, updates to AC37 and AC85, README)

### S3: Use the web app in the new design, at desktop and phone width
- ACs: AC147, AC148, AC149, AC150, AC151, AC152, AC153, AC154, AC161, AC162
- Repo: mamreezaa/relay-pilot
- Design: To-do app design web and iOS (1).html
- Depends on: S1
- Why here: dependency. The pencils, edit mode and error state from S1 must exist before their look can be checked (AC150 to AC154). It comes before the iOS slices because it completes the web app, which can then merge on its own.
- Size: M (~800 lines: CSS, icons, Inter font files and licence, card and narrow edit layout, Playwright checks of sizes and colours, AC108 update, README; font files not counted)

### S4: Edit a task title or rename a group in the iPhone app
- ACs: AC117, AC121, AC140, AC141, AC142, AC143, AC144, AC145, AC146
- Repo: mamreezaa/relay-pilot-ios
- Design: To-do app design web and iOS (1).html
- Depends on: S2
- Why here: dependency and spec order. It uses both `PATCH` endpoints from S2. It also carries the iOS side of the shared ACs named in the Approach. Tasks and groups stay together because AC141, AC145 and AC146 each cover both.
- Size: L (~1500 lines: two client requests, edit state and saving rules in the model, pencils and edit row, stub `PATCH` routes, unit tests, about 22 UI tests, updates to signed-off tests and the picker helper, README)

### S5: Use the iPhone app in the new design
- ACs: AC155, AC156, AC157, AC158, AC159, AC160, AC163, AC164, AC165
- Repo: mamreezaa/relay-pilot-ios
- Design: To-do app design web and iOS (1).html
- Depends on: S1, S2, S3, S4
- Why here: dependency. Edit mode and the pencils from S4 must exist before their look can be checked (AC157 to AC160). AC163 to AC165 close the delivery here because they need every repo's work in place. It also carries the iOS side of AC161 and AC162.
- Size: L (~950 lines: style values, Inter font files and `Info.plist`, title, control rows, list cards, group picker look, edit-row look, light mode, unit tests for values and fonts, about 10 UI tests, README; font files not counted)
