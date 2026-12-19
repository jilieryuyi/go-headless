# Stage 557 — Nested forgiving and unforgiving lists inside :has()

## Goal
Verify nested selector-list error handling composes correctly inside forgiving `:has()` relative-selector lists: forgiving `:is()` branches survive, while invalid `:not()` arguments invalidate only their containing relative branch.

## Scope
- Verify an invalid nested `:is()` branch is discarded while its valid alternative remains matchable.
- Verify `:not()` remains unforgiving when one of its argument branches is invalid.
- Verify an invalid `:not()` relative branch is discarded when another `:has()` branch is valid.
- Verify empty comma branches and comments do not invalidate neighboring valid relative branches.
- Keep CSS regressions in root `css_test.go`; change production code only if tests demonstrate a defect.

## Progress
- [x] Inspected `parseSelectorList`, `parseCSSUnforgivingSelectorList`, and `splitCSS` comment handling.
- [x] Added `TestCSSHasNestedForgivingAndUnforgivingLists` for nested `:is()` and invalid `:not()` branches.
- [x] Included an empty comma branch and comment-separated invalid branch alongside a valid branch.
- [ ] Fix production behavior only if a regression demonstrates a defect.
- [ ] CSS relative-selector Fuzz is still in progress on test commit `e45cc158cfb1d07188caf05e82d260847bfdcc17` ([50447941590](https://github.com/jilieryuyi/go-headless/actions/runs/50447941590)).
- [ ] Go CI is queued ([50447941598](https://github.com/jilieryuyi/go-headless/actions/runs/50447941598)); stage validation pending.
- [ ] Continue Stage 558 regardless of CI queue/failure.

## Acceptance
- Nested forgiving `:is()` retains valid alternatives.
- Invalid `:not()` lists do not become permissive matches.
- Invalid or empty `:has()` branches do not poison valid neighboring branches.

## Status
IMPLEMENTED; VALIDATION PENDING.

## Source correction
- [x] Corrected the Go test's CSS source separators before CI validation.

## CI snapshot

- Latest Stage 557 test commit `e45cc158cfb1d07188caf05e82d260847bfdcc17`: CSS Fuzz [50447941590](https://github.com/jilieryuyi/go-headless/actions/runs/50447941590) **queued**; Go [50447941598](https://github.com/jilieryuyi/go-headless/actions/runs/50447941598) **queued**.
- Stage validation remains pending; CI queue does not block subsequent development.
