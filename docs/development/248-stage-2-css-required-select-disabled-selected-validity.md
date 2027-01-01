# Stage 248 — CSS required select disabled selected-option validity

## Goal

Separate option selectedness from disabled state when evaluating a required select. A disabled option (including one disabled through its optgroup) can still be selected; required validity should depend on whether a selected option exists and whether it is the placeholder-label option, not on whether that option is enabled.

## Plan and progress

- [x] Audit explicit selected-option validity and existing disabled-optgroup expectations.
- [x] Remove disabled-state filtering from explicit selectedness evaluation while preserving placeholder detection.
- [x] Add colocated root `css_test.go` regressions for selected non-empty disabled options and disabled optgroup options.
- [x] Updated the prior disabled-optgroup invalid expectation to valid; disabledness remains independent from selectedness.
- [x] Ubuntu and Windows full tests+vet passed in run `50295930237`.
- [x] All bounded relative-selector, comment-removal, and custom-property cycle graph fuzz stages passed in run `50295930245`.
- [x] All bounded CSS fuzz stages passed in run `50295930245`.
- [ ] macOS remains queued; Ubuntu and Windows tests+vet passed in run `50295930237`.

## Scope

- Required-select static validity only.
- Keep disabled-state pseudo-class logic unchanged.
- Preserve placeholder, implicit default selection, multiple, and size behavior.
- CSS tests remain in root `css_test.go`.

## Progress log

- Audit found explicit selectedness is currently discarded when `isCSSOptionDisabled` is true, even though disabledness does not erase an option's selectedness. This conflicts with the existing implicit-default path, which already separates disabledness from default selectedness.

## Commits

- Plan: `fa537dda31ff4710da10b59b3a92bb312060d0c9`.
- Implementation: `31f9e86fa5c93c8d731bebb34736c8fe107f4895`.
- Tests: `5b480d83776bb6463e2fd533662d104f14f2764c`.
- Verification: Go CI run `50295930237` queued/in progress; CSS fuzz run `50295930245` in progress.
