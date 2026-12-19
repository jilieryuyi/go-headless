# Stage 547 — Escaped namespace prefix aliases and decoded binding identity

## Goal
Verify escaped namespace prefix spellings are decoded before namespace binding lookup and that equivalent spellings share one binding identity.

## Scope
- Declare a namespace using a hexadecimal-escaped prefix and reference it using the plain spelling.
- Reference the same namespace using an escaped selector prefix.
- Redeclare the decoded prefix through its plain spelling and verify last-declaration behavior applies across spellings.
- Keep all CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Reviewed existing escaped identifier and namespace redeclaration coverage.
- [x] Added an escaped hexadecimal namespace declaration and both plain/escaped selector prefix spellings.
- [x] Added a plain-spelling redeclaration after the escaped declaration and verified the escaped selector observes the updated URI.
- [x] No production-code defect demonstrated; escaped and plain identifiers share the decoded prefix key.
- [ ] Continue Stage 548 regardless of CI queue/failure.

## Acceptance
- Escaped and plain spellings that decode to the same CSS identifier resolve to the same namespace prefix.
- Redeclaration through an equivalent spelling updates the same binding.
- Distinct decoded identifiers remain distinct.

- [x] Exact-head Go run [4733](https://github.com/jilieryuyi/go-headless/actions/runs/50446206126) was queued on Ubuntu, Windows, and macOS at last check.
- [x] Exact-head CSS Fuzz run [786](https://github.com/jilieryuyi/go-headless/actions/runs/50446206154) was in progress at last check.
- [ ] Complete cross-platform and Fuzz validation; failures/queue delays do not block the next stage.

## Status
IMPLEMENTED; VALIDATION PENDING.


## CI correction
The initial CI run found the same raw-string delimiter syntax issue in this stage's appended fixture. It was corrected together with the Stage 546 fixture in `css_test.go`; exact-head validation is pending.


## Latest exact-head CI
- Go run [4775](https://github.com/jilieryuyi/go-headless/actions/runs/50446746999): Ubuntu and Windows were running; macOS was queued at last check.
- CSS Fuzz run [795](https://github.com/jilieryuyi/go-headless/actions/runs/50446747010) was running at last check.
- Continue subsequent stages regardless of queue or failure.
