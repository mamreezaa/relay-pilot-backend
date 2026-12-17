# C1-1 Check Fix Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every backend test of the new `PATCH` endpoints names its AC, and a test keeps it that way.

**Architecture:** Two test functions are renamed. One guard test in `coverage_test.go` parses the test files, as `TestAC19EveryAPIACHasANamedTestThatLogsQA` already does. No production code changes.

**Tech Stack:** Go 1.27.5, standard library.

**Spec:** `specs/17-edit-tasks-and-groups/spec.md` (R28, AC164; the renamed tests belong to AC125 and AC128)

## Global Constraints

- "Every test of new behaviour names its AC, from AC109 on. Backend AC tests log a `qa:` line." (R28)
- The AC ID is in the test's name as `TestAC<n>…`, not only in a comment.
- Only `edit_task_test.go`, `rename_group_test.go` and `coverage_test.go` change. The bodies of the two renamed tests stay as they are.
- `server.go`, `store.go`, `main.go`, `go.mod`, `go.sum` and the signed-off tests do not change.
- No test may call `t.Skip`.

## Review Focus

None beyond the task: the change touches test names only and no input reaches new code.

---

### Task 1: Name the AC in every `PATCH` test (R28, AC164)

Both findings are the same defect in the same two places, so one task covers them.

**Files:**
- Modify: `coverage_test.go` (add the guard after `TestAC19EveryAPIACHasANamedTestThatLogsQA`)
- Modify: `edit_task_test.go:91`, `rename_group_test.go:154` (names only)

**Interfaces:**
- Consumes: the `go/ast`, `go/parser`, `regexp` and `strconv` imports already in `coverage_test.go`.
- Produces: nothing other tasks use.

- [ ] **Step 1: Write the failing guard test**

`func TestAC164EveryPatchTestNamesItsAC(t *testing.T)` in `coverage_test.go`. It:
- parses every `*_test.go` file in the package;
- looks at each top-level function (no receiver, with a body) whose name starts with `Test` and whose body contains a string literal that unquotes to exactly `PATCH`, leaving itself out;
- reports `t.Errorf("%s (%s) tests PATCH but does not name its AC", name, file)` when the name does not match `^TestAC\d+`;
- fails if it found no such function at all, so it cannot pass by looking at nothing;
- ends with a direct `t.Logf("qa: …")` that gives the number of `PATCH` tests checked.

- [ ] **Step 2: Run it and see it fail for exactly the two findings**

Run: `go test -run 'TestAC164' -v .`
Expected: FAIL, naming `TestPatchTitleKeepsHTMLCharactersReadable (edit_task_test.go)` and `TestRenameGroupKeepsHTMLCharactersReadable (rename_group_test.go)`, and no other test.

- [ ] **Step 3: Rename the two tests**

- `TestPatchTitleKeepsHTMLCharactersReadable` → `TestAC125PatchTitleKeepsHTMLCharactersReadable` (AC125: a valid title is saved as typed)
- `TestRenameGroupKeepsHTMLCharactersReadable` → `TestAC128RenameGroupKeepsHTMLCharactersReadable` (AC128: a valid name renames the group)

- [ ] **Step 4: Run everything**

Run: `go test -run 'TestAC(19|125|128|164)' -v .`, then `./ci/test.sh`, then `gofmt -l .`
Expected: PASS, PASS, no output.

- [ ] **Step 5: Commit**

```bash
git add coverage_test.go edit_task_test.go rename_group_test.go
git commit -m "test: name the AC in every PATCH test (R28, AC164)"
```
