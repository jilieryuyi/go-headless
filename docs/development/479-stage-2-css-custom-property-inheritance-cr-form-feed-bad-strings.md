# Stage 479 — Preserve computed custom-property inheritance after CR and form-feed bad strings

## Goal

Extend Stage 478's end-to-end computed-value inheritance regression beyond LF. CSS bad strings also terminate at CR and form-feed; custom-property values must resolve at the declaring element and remain computed token streams when inherited by descendants. The HTML input-stream preprocessing step normalizes CR to LF before the embedded stylesheet parser sees it, while form-feed reaches the CSS scanner unchanged.

## Planned changes

- Add a table-driven regression for CR and form-feed bad-string terminators using the real HTML/style parsing and computed-style path.
- Verify a parent resolves the trailing `var(--tone)` against its own `--tone`.
- Override `--tone` on a child and grandchild; verify the inherited `--label` is not re-resolved in either descendant.
- Verify a child-local custom-property declaration still resolves against the child's local `--tone`.
- Keep tests in root `css_test.go`, alongside CSS implementation `css.go`.
- Make an implementation change only if the end-to-end regression demonstrates a mismatch.
- Record exact-head Go and CSS fuzz CI status; CI failures or queued jobs do not block Stage 480.

## Progress

- [x] Audit Stage 477 scanner coverage and Stage 478 inheritance coverage; Stage 478's end-to-end computed-inheritance fixture exercised LF. The new stage covers CR through HTML's required CR-to-LF preprocessing and form-feed through the real style/computed-style path.
- [x] Add `TestCSSBadStringCustomPropertyComputedValueInheritanceAcrossCRAndFormFeed` in root `css_test.go`.
- [x] Cover parent-side resolution, child and grandchild inheritance without re-resolution, child-local dependency resolution, and a local custom-property override for both input newline kinds (with CR normalized to LF by HTML preprocessing).
- [x] No `css.go` change made; this increment adds regression coverage and does not claim an implementation defect without execution evidence.
- [ ] Focused test, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` not independently run in this environment.
- [ ] Exact test-head `7626ac5bcaade4a88b3ee2f1fbb9635e033276da`: Go [50430499238](https://github.com/jilieryuyi/go-headless/actions/runs/50430499238) queued; CSS fuzz [50430499188](https://github.com/jilieryuyi/go-headless/actions/runs/50430499188) queued. CI does not block Stage 480.

## Status

IMPLEMENTED; VALIDATION PENDING.
