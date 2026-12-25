# Stage 246 — CSS required select option-list traversal boundaries

## Goal

Ensure required-select analysis only considers option descendants belonging to the current select, and never imports options or selectedness from a nested select subtree in malformed or manually constructed DOM trees.

## Plan and progress

- [x] Audit option-list traversal and identify subtree boundaries that belong to independent select controls.
- [x] Centralize option enumeration for a select, stopping at nested select elements and at option elements themselves.
- [x] Reuse the bounded option list for explicit selectedness and implicit first-option selection.
- [x] Add root `css_test.go` DOM-level regressions proving nested selected options cannot satisfy or override the outer select's required constraint.
- [x] Ubuntu full tests/vet passed in run `50295198389`.
- [x] Windows full tests passed and vet completed successfully in run `50295198389`.
- [x] Bounded relative-selector and comment-removal fuzzing passed in run `50295198537`.
- [x] All bounded CSS fuzz stages passed in run `50295198537`.
- [ ] macOS remains queued; Ubuntu and Windows tests+vet passed.
- [x] Continue development independently of pending CI jobs.

## Scope

- Static DOM analysis only; no change to valid HTML select content behavior.
- CSS tests remain colocated in root `css_test.go`.
- Preserve existing optgroup, placeholder, disabled, multiple, and display-size semantics.

## Progress log

- Audit found recursive traversal currently descends into every descendant without stopping at a nested select. An inner select's selected option can therefore be mistaken for an option belonging to the outer select.

## Commits

- Plan: `5e45186fb9baa3c95c568f7ea46eef8bd59d4615`.
- Implementation: `75c903e73cc549b15723718082f541504fe0c6d1`.
- Tests: `f1efca00430afcddc461251eec68d9e883236c92`.
- Verification: pending; CI triggered after the test commit.
