# Stage 250 — CSS required single-select effective selected option

## Goal

Align required-select selectedness with the HTML selectedness-setting rules: a non-multiple select keeps only the last explicitly selected option in tree order; a single-line select with no selected option implicitly selects the first non-disabled option. Disabled options and options in disabled optgroups must not receive implicit selectedness.

## Plan and progress

- [x] Audit single-select selectedness semantics for multiple selected attributes against the HTML Standard.
- [x] Evaluate only the last explicitly selected option for non-multiple selects; retain any-selected semantics for multiple selects.
- [x] Choose the first non-disabled option for implicit single-line default selection.
- [x] Correct Stage 245/249 regression expectations that encoded disabled-first-option selectedness incorrectly.
- [x] Add root `css_test.go` regressions for conflicting selected attributes, disabled placeholder followed by enabled option, and fully disabled optgroups.
- [x] Initial CI run `50296836990` exposed an incorrectly constructed regression fixture (the later empty option was not the placeholder-label option); corrected the fixture in commit `23c32080fccdc4c29d0f4137655577939026f5fb`.
- [x] Ubuntu and Windows tests+vet passed in Go run `50296972457`.
- [ ] macOS remains queued; bounded CSS fuzz run `50296972396` is in progress.

## Scope

- Required select static validity only.
- Preserve option-list traversal boundaries and placeholder direct-child rules.
- CSS tests remain in root `css_test.go`.

## Progress log

- HTML Standard specifies that for a non-multiple select with multiple selected options, all but the last selected option in tree order become unselected. For a single-line select with no selected options, the first non-disabled option receives selectedness.
- The current implementation accepts any explicitly selected non-placeholder option and implicitly selects the first option even if disabled. Existing Stage 245/249 tests include expectations that need correction.

## Commits

- Plan: `97faedbf08f5cfff416f2dcc7ce5c58792202733`.
- Implementation: `5f732708b1219332f63610f9a9de765da74a01aa`.
- Tests: `ee64d331eac7686e64273b5eb73dfb7d88f524dd`.
- Verification: CI pending.
