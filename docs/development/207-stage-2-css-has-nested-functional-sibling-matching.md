# Stage 207 — Nested functional pseudo matching across :has() sibling regions

## Goal

Verify nested `:is()`, `:not()`, and `:where()` matching for adjacent- and general-sibling relative selectors. In particular, ensure `+` is limited to the immediate following element sibling while `~` can match later siblings.

## Plan and progress

- [x] Inspect `matchesCSSHas` region classification and `matchInRegion` handling for leading `+` and `~`.
- [ ] Add colocated DOM regressions in root `css_test.go` for nested functional pseudo-classes across adjacent/general sibling branches.
- [ ] Include negative cases proving `+` does not match a later sibling and `~` excludes candidates rejected by nested `:not()`.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector Fuzz.

## Constraints

- Keep CSS selector tests and fuzz targets in root `css_test.go`.
- Do not change `css.go` without a failing regression demonstrating a defect.
- Keep stage records, global plan, and roadmap synchronized.
- CI failures and queue delays do not block later development.

## Initial inspection

`matchesCSSHas` separately classifies descendant and sibling regions, and skips leading-`+` branches after the first following element sibling. Stage 207 tests this behavior when the rightmost compound includes nested functional pseudo-classes.


## Implementation update

- Added `TestCSSHasNestedFunctionalPseudoSiblingMatching` to root `css_test.go`.
- Covers nested `:is()` adjacent-sibling matching, nested `:not()` general-sibling filtering, and nested `:where()` immediate-versus-later sibling boundaries.
- Each case checks authored and serialized/normalized selectors.
- Test commit: `a6758a452c64fa6b65d1e5e367450094ab9d9f6a`.
- No production change was made; verification is pending.


## Latest CI progress

- Go run [50279153335](https://github.com/jilieryuyi/go-headless/actions/runs/50279153335): Ubuntu and Windows tests/vet passed; macOS remained queued at latest check.
- Fuzz run [50279153306](https://github.com/jilieryuyi/go-headless/actions/runs/50279153306): relative-selector and comment-removal fuzz passed; custom-property cycle fuzz was in progress; declaration-scanner fuzz had not started.
- Stage 207 remains IN PROGRESS pending macOS and remaining fuzz steps.
