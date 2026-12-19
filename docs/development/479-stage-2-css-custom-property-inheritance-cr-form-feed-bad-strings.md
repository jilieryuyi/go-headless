# Stage 479 — Preserve computed custom-property inheritance after CR and form-feed bad strings

## Goal

Extend Stage 478's end-to-end computed-value inheritance regression beyond LF. CSS bad strings also terminate at CR and form-feed; custom-property values must resolve at the declaring element and remain computed token streams when inherited by descendants.

## Planned changes

- Add a table-driven regression for CR and form-feed bad-string terminators using the real HTML/style parsing and computed-style path.
- Verify a parent resolves the trailing `var(--tone)` against its own `--tone`.
- Override `--tone` on a child and grandchild; verify the inherited `--label` is not re-resolved in either descendant.
- Verify a child-local custom-property declaration still resolves against the child's local `--tone`.
- Keep tests in root `css_test.go`, alongside CSS implementation `css.go`.
- Make an implementation change only if the end-to-end regression demonstrates a mismatch.
- Record exact-head Go and CSS fuzz CI status; CI failures or queued jobs do not block Stage 480.

## Progress

- [x] Audit Stage 477 scanner coverage and Stage 478 inheritance coverage; Stage 478's end-to-end computed-inheritance fixture exercised LF, while the new stage isolates CR and form-feed through the same real parsing/computed-style path.
- [x] Add `TestCSSBadStringCustomPropertyComputedValueInheritanceAcrossCRAndFormFeed` in root `css_test.go`.
- [x] Cover parent-side resolution, child and grandchild inheritance without re-resolution, child-local dependency resolution, and a local custom-property override for both newline kinds.
- [x] No `css.go` change made; this increment adds regression coverage and does not claim an implementation defect without execution evidence.
- [ ] Focused test, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` not independently run in this environment.
- [ ] Exact-head CI: test commit `1e908bb924949985bc34571e5df9759301c318ac`; record Go and CSS fuzz results when available. CI does not block Stage 480.

## Status

IMPLEMENTED; VALIDATION PENDING.
