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
