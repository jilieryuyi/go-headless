# Stage 177 — CSS whitespace splitting delimiter pairing

## Goal

Ensure shorthand/component-value whitespace splitting only exits a nested CSS simple block when its matching closer is encountered.

## Audit findings

- Stage 176 aligned `splitCSSVarArguments` with the typed delimiter stack used by `findCSSFunctionEnd`.
- The adjacent `splitCSSWhitespace` helper still used independent parenthesis, square-bracket, and curly-brace counters.
- A crossed closer can decrement an outer counter while a different block remains innermost. This can expose whitespace too early and split a shorthand value into incorrect components.
- The helper feeds shorthand expansion and other CSS component-value handling, so the fix belongs in this shared scanner.

## Plan

1. Add colocated `css_test.go` regressions for crossed closers and mixed nested blocks.
2. Replace independent counters in `splitCSSWhitespace` with a typed delimiter stack.
3. Preserve escaped delimiters and quoted whitespace.
4. Run exact-head Go tests/vet and bounded CSS Fuzz; record CI outcomes without blocking subsequent work.

## Progress

- [x] Audit identified independent counters in `splitCSSWhitespace`.
- [x] Add crossed-closer regression: whitespace after a square-block close remains nested until the outer parenthesis closes.
- [x] Add mixed parenthesis/square/curly block whitespace regression.
- [x] Replace independent counters with typed delimiter stack.
- [ ] Verify exact code/test head with Go tests/vet and bounded CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI triggered by code commit `13293b5` and test commit `9189938`.


## CI snapshot

- [x] Exact code/test head `91899389a3ba3704205cfff46343a05d94c4fb12`: Ubuntu test job passed in [Go run 50262961442](https://github.com/jilieryuyi/go-headless/actions/runs/50262961442).
- [ ] Windows test job is in progress; macOS remains queued.
- [ ] Bounded CSS Fuzz run [50262961491](https://github.com/jilieryuyi/go-headless/actions/runs/50262961491) is in progress.
- Stage remains IN PROGRESS; no CI wait is required before the next development increment.
