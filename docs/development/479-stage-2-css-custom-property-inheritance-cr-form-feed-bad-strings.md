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

- [ ] Audit Stage 477 scanner coverage and Stage 478 inheritance coverage to isolate the missing end-to-end newline variants.
- [ ] Add the CR/form-feed computed-inheritance regression in root `css_test.go`.
- [ ] Run focused test, `CGO_ENABLED=0 go test ./...`, and `CGO_ENABLED=0 go vet ./...` when an execution environment is available; record CI as separate evidence.
- [ ] Record exact-head Linux/macOS/Windows CI and CSS fuzz results.

## Status

PLANNED.
