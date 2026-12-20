# Plan: delete-tasks-and-groups

- Status: approved
- Spec: `specs/delete-tasks-and-groups/spec.md`
- Branch: `feature/delete-tasks-and-groups`, one branch with this name in each repo. Each slice is a PR stacked on its repo's branch; the branch merges to `main` when that repo's last slice is in.

## Approach

| Option | How | Trade-off |
|---|---|---|
| **A. One slice per repo** | Each app gets the trash buttons, the question and their look in one slice. The backend gets both endpoints in one slice. | Fewest fixed costs, and every slice can be shown working. The web and iOS slices are large, about 1400 and 1500 lines. |
| B. Tasks first, then groups | Each repo first deletes tasks, then groups and the question. | Smaller PRs. But AC167, AC175, AC176, AC199, AC201, AC206 and AC207 each cover tasks and groups, so they could only pass in the second slice. The signed-off button counts would change twice. |
| C. Behaviour first, then look (as in #17) | Each app first deletes with plain controls, then gets the design's look. | Here the look is only one icon, one place and one dialog. A separate slice would cost more than it saves, and the dialog's markup and focus rules would be touched twice. |

**Choice: A.** The trash button, the delete rules and the question share the same files and tests in each app, and most ACs need them together.

**Effect on slices:**
- S1 is the backend, S2 is web, S3 is iOS.
- S3 depends on S1. This honours every `Before:` line (R11 to R15 before R18 to R21 and R24) and the merge order in R25.
- S2 depends on nothing, because the web app makes no network call. S1 and S2 can be built at the same time.
- S3 does not wait for S2, because it uses nothing from the web app.

**Design:** the look follows `To-do app design web and iOS (2).html`. All its screens can be read: the list, a task edit, a group rename and the delete question, each on web and iPhone.
- Taken from it: the trash icon, its place, and the web dialog with its sizes and colours.
- Not taken from it: the custom iPhone card (R19 asks for the standard alert), the sample task order, clickable titles, and the logo, tab icon and app icon (R29).
- It has no 375px screen for the dialog. That layout follows R23, AC204 and AC205.
- Where the design and the spec differ, the spec wins.

**Backend design (S1):**
- The store gets one method to delete a task and one to delete a group. The second removes the group and its tasks under one lock.
- `nextID` and `nextGroupID` only ever go up, so ids are not reused. Deleting must not touch them.
- Both handlers check only the id and never read the body.
- The two fallbacks on `/todos/{id}` and `/groups/{id}` send `Allow: DELETE, PATCH`.
- An id can now disappear between the id check and the change in `PATCH`. The handlers already answer `404` in that case; keep it.
- The concurrent test for AC184 logs its own `qa:` lines.

**Web design (S2):**
- One trash button component serves tasks and headings, next to `PencilButton`. It ignores a repeated Enter, so a held key neither opens the question again nor deletes the next item.
- `.group-heading` has a 4px gap between all its parts. The pencil and trash button need a shared wrapper, so that the gap stays 4px after the name and is 0px between the buttons.
- The dialog is built by hand, not with the native `<dialog>`. Tab can leave a native dialog for the browser's own controls, and AC190 needs a closed circle in all three browsers.
- The dialog stands next to `<main>`, not inside it, and `<main>` is `inert` while it is open. `inert` must be gone before the focus returns to the trash button.
- A press on the dimmed page or on the dialog's text must not take the focus out of the dialog, or Esc and Tab stop working.
- The dimmed layer is fixed to the window and scrolls by itself, so both buttons can be reached in a low window (AC205).
- The number in the question comes from all tasks, not from the filtered list.
- `useItemEdit` gets a way to drop an edit without moving the focus, for AC177. The existing close moves the focus to a pencil that no longer exists.
- Deleting an empty group must not touch the task list, because any new array is written to storage.
- No source file may contain `/todos` or `/groups`, also not as an import path, or AC38 and AC105 fail.

**iOS design (S3):**
- `TodoListModel` holds the ids being deleted and the open question with its group, name and count. The view only shows them.
- One check in the model decides whether an item is busy: it or its group is being deleted, or a complete or save is in flight. Complete, pencil, Save and trash all use it.
- If a task is being edited while its group is being deleted, × does nothing either, like Save. The spec names only Save; this follows its rule for the other taps on that group's tasks.
- The model remembers the ids of deleted groups, so that a late Add into one is dropped (AC200). Without this the task would show under 'No group', because `TodoGrouping` puts tasks of unknown groups there.
- After a group delete, the model removes the group and its tasks, resets the picker if needed, and closes an edit of one of those tasks.
- The alert shows only while the list is loaded, so 'Can't reach the server' also removes the question.
- `IconButton` is reused with the symbol `trash`. The ids are `delete-todo-<id>` and `delete-group-<id>`.
- No app source may contain `.onDelete`, `.swipeActions` or `EditButton`, also not as part of another name, because the scope test searches for that text.
- `GatedTransport` holds only `POST` and `PATCH` today. It must hold `DELETE` too for AC199 and AC200.

**Clash recorded (not resolved silently): ACs that cover more than one repo**
- Every AC must sit in exactly one slice and every slice changes one repo, so shared ACs cannot be split. The #10, #13 and #17 plans had the same clash; this plan handles it the same way.
- AC167 to AC181 and AC212 are listed under S2 for tracing. **S3 must also build and prove their iOS side, with the same AC numbers.**
- AC181 also has a backend example. S1 builds and proves it.
- AC208 to AC211 cover the whole delivery. AC210 is under S2, because its example is the web test AC166. AC208, AC209 and AC211 are under S3. Every slice follows the test rules (R26), lists its changed signed-off tests in its own PR (R27) and updates its own README (R28).
- 'The iOS PR' in R25 and AC208 means the PR that merges the iOS feature branch into `main`. Its merge-order check can only be confirmed after the backend PR has merged.
- A shared AC passes only when every repo it covers is done. QA checks each side.

**Signed-off tests that change, by slice (R27):**
- **S1:** AC37 in `routes_test.go`, AC85 in `groups_test.go`, and AC133 in `edit_task_test.go` and `rename_group_test.go`.
- **S2:** AC108 in `src/App.groups.test.tsx` and `e2e/groups.spec.ts`; AC166 in `src/App.edit.test.tsx` and `e2e/edit.spec.ts`; AC137 in `e2e/edit.spec.ts`; AC150 in `e2e/look.spec.ts`.
- **S3:** AC37 in `ScopeTests.swift` and `ScopeUITests.swift`; AC41 and AC59 in `SearchUITests.swift`; AC70 in `GroupListUITests.swift`; AC108 in `GroupControlsUITests.swift`; AC166 in `EditModeUITests.swift`; AC140 and AC157 in `ListLookUITests.swift`; and the `groupPickerOptions` helper in `UITestSupport.swift`. Test names stay, because `TestConventionTests.swift` pins them.
- If another test turns out to be impossible, it is added to that PR's list.

**Risks:**
- iOS CI runs unit tests only, so a broken UI test does not fail the PR. Run the README's UI-test command on a Mac for S3.
- Tab, `inert` and focus return differ between browsers, WebKit most of all. Prove AC190 to AC192 in all three browsers early in S2. The smoke checklist also checks real Safari.
- At the text size 'accessibility large', two buttons leave little room for the text on the iPhone. Check AC207 early in S3.
- AC196 and AC198 tap several things while the stub waits 5 s and 15 s. The tests must check that the answer did not arrive before the taps ended, as the AC142 test does.
- A delete cannot be undone, and an iPhone delete removes the data on the server. The question for groups with tasks is the only protection, as the spec asks.

## Slices

### S1: Delete a task or a whole group over the HTTP API
- ACs: AC182, AC183, AC184, AC185, AC186, AC187, AC188
- Repo: mamreezaa/relay-pilot-backend
- Depends on: none
- Why here: dependency and spec order. R11 to R15 come before R18 to R21 and R24, and the backend PR merges before the iOS PR (R25). Tasks and groups stay together because AC185 to AC188 each cover both.
- Size: M (~500 lines: two store methods, two handlers, new `Allow` headers, 7 AC tests and the backend example of AC181 with `qa:` logs, updates to AC37, AC85 and AC133, README)

### S2: Delete a task or a group in the web app, with a question before a full group goes
- ACs: AC167, AC168, AC169, AC170, AC171, AC172, AC173, AC174, AC175, AC176, AC177, AC178, AC179, AC180, AC181, AC189, AC190, AC191, AC192, AC193, AC202, AC203, AC204, AC205, AC210, AC212
- Repo: mamreezaa/relay-pilot
- Design: To-do app design web and iOS (2).html
- Depends on: none
- Why here: value and risk. It has no dependency, delivers the group delete people asked for, and tests the shared delete rules early with fast Vitest and Playwright feedback. Behaviour and look stay together because they are the same button and the same dialog.
- Size: L (~1400 lines: trash button, dialog with focus rules, group delete in the app state, dropping an edit, CSS, Vitest and Playwright tests on 6 projects, updates to signed-off tests, README)

### S3: Delete a task or a group in the iPhone app, with a system alert before a full group goes
- ACs: AC194, AC195, AC196, AC197, AC198, AC199, AC200, AC201, AC206, AC207, AC208, AC209, AC211
- Repo: mamreezaa/relay-pilot-ios
- Design: To-do app design web and iOS (2).html
- Depends on: S1
- Why here: dependency and spec order. It uses both `DELETE` endpoints from S1. It also carries the iOS side of the shared ACs named in the Approach. Tasks and groups stay together because AC199, AC201, AC206 and AC207 each cover both, and all taps share one 'busy' check.
- Size: L (~1500 lines: two client requests, delete state and busy rules in the model, trash buttons, alert, unit tests, about 25 UI tests, updates to signed-off tests and helpers, README with the AC208 merge-order check and the new UI-test ACs)
