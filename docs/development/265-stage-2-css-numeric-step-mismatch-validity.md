# Stage 265 — Numeric input step-mismatch validity

## Goal

Extend static constraint validation to include HTML numeric `step` mismatch for number/range controls, so the same state is reflected by control, form, and fieldset `:valid` / `:invalid` matching.

## Plan and progress

- [x] Audit `isCSSInputInRange` and `isCSSControlStaticallyInvalid`; range constraints are modeled but `step` is not.
- [ ] Implement exact decimal step-mismatch evaluation for number/range controls.
- [ ] Apply default step, `step=any`, invalid-step fallback, and step-base precedence (`min`, `value`, zero).
- [ ] Add colocated control/form/fieldset regression tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Added `isCSSInputStepMismatch` using `math/big.Rat` so decimal step checks avoid binary floating-point rounding errors.
- [x] Added `step=any`, default step, invalid/non-positive step fallback, and `min` → `value` → zero step-base behavior.
- [x] Included step mismatch in individual control invalidity and existing form/fieldset aggregate validity.
- [x] Added colocated control and aggregate regressions in `css_validity_container_test.go`.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commit: [8d75c0dba6c4be65b993448df85008a95cb86259](https://github.com/jilieryuyi/go-headless/commit/8d75c0dba6c4be65b993448df85008a95cb86259).
Test commit: [8c502b202de378f3b469993d1410c5050b099bc2](https://github.com/jilieryuyi/go-headless/commit/8c502b202de378f3b469993d1410c5050b099bc2).

## CI diagnosis and correction

The first exact-head Actions run [50300888744](https://github.com/jilieryuyi/go-headless/actions/runs/50300888744) failed on Ubuntu and Windows. Logs showed the new helper correctly fed aggregate form/fieldset invalidity, but the individual `:valid` / `:invalid` pseudo-class matcher had a separate fast path that checked only range constraints and bypassed the new step-mismatch helper. Updated that matcher to apply step mismatch before range validity.

- [x] Record and correct the individual validity pseudo-class integration gap.
- [x] Exact-head Actions run [50301067106](https://github.com/jilieryuyi/go-headless/actions/runs/50301067106): Ubuntu and Windows `go test ./...` and `go vet ./...` passed.
- [ ] macOS remains queued at last check.

Follow-up fix: [33c9a65ec9b53ea30229a7c77e0bd3c6d283aaaa](https://github.com/jilieryuyi/go-headless/commit/33c9a65ec9b53ea30229a7c77e0bd3c6d283aaaa).
