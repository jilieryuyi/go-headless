# Stage 179 — CSS declaration splitting and recovery delimiter pairing

## Goal

Make declaration/list splitting and malformed-component recovery use the same typed delimiter nesting rules as the other CSS scanners.

## Audit findings

- `splitCSS` still used independent delimiter counters even after the whitespace and declaration scanners had moved to typed stacks.
- `hasCSSComponentCloser` received only three numeric depths, losing the actual nesting order. It could therefore consider crossed closers to have completed a component value when the matching outer block was still open.
- These helpers control top-level selector/declaration separators and recovery after malformed component values. Incorrect nesting can either split too early or prevent recovery at a later declaration.

## Plan

1. Replace `splitCSS` depth counters with a typed delimiter stack.
2. Pass a copy of the actual open-delimiter stack to `hasCSSComponentCloser`.
3. Match only the innermost opener; crossed closers do not close another delimiter type.
4. Preserve CSS comment skipping, escaped characters, quoted strings, and newline recovery.
5. Add colocated `css_test.go` tests for nested separator handling and crossed-closer recovery.
6. Run exact-head Go tests/vet and bounded CSS Fuzz; do not wait for CI before continuing.

## Progress

- [x] Audit found depth counters in `splitCSS` and loss of nesting order in `hasCSSComponentCloser`.
- [x] Convert `splitCSS` to a typed delimiter stack.
- [x] Change `hasCSSComponentCloser` to receive the initial delimiter stack and clone it before scanning.
- [x] Add nested comma and malformed declaration recovery regressions in root `css_test.go`.
- [ ] Verify exact code/test head with Go tests/vet and bounded CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI for exact code/test head `ba49458ad1f1a01412c8576de570dbdae0127278`.


## CI snapshot

- [ ] Exact-head Go run [50263473771](https://github.com/jilieryuyi/go-headless/actions/runs/50263473771): Ubuntu and Windows jobs are in progress; macOS is queued.
- [ ] Bounded CSS Fuzz [run 50263473732](https://github.com/jilieryuyi/go-headless/actions/runs/50263473732) is in progress.
- Stage remains IN PROGRESS; queued/running CI does not block further development.
