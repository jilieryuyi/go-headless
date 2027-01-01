# Stage 176 — CSS var fallback delimiter pairing

## Goal

Make fallback comma detection in CSS `var()` arguments respect the innermost matching simple block, consistent with `findCSSFunctionEnd`.

## Audit findings

- `findCSSFunctionEnd` was already updated to use a typed delimiter stack.
- The adjacent `splitCSSVarArguments` helper still used independent parenthesis, square-bracket, and curly-brace counters.
- A crossed closer such as `)` encountered while `[` is the innermost open block could decrement the outer parenthesis counter. A following comma could then be mistaken for the top-level fallback separator.
- Both helpers consume CSS escapes and quoted strings; keeping their delimiter ownership rules aligned avoids inconsistent parsing between function-boundary detection and fallback splitting.

## Plan

1. Add root `css_test.go` regressions where crossed delimiter types must not expose nested commas.
2. Replace independent counters in `splitCSSVarArguments` with a typed stack; mismatched closers do not pop a non-top matching opener.
3. Preserve escaped delimiter and quoted-comma behavior; reject unescaped CSS newlines inside strings.
4. Run exact-head Go tests/vet and configured bounded CSS Fuzz. Record platform results; do not block subsequent development on queued/failed CI.

## Progress

- [x] Audit identified the independent-counter mismatch.
- [x] Add regression tests for crossed and mismatched closers in root `css_test.go`.
- [x] Replace independent counters with typed delimiter stack.
- [x] Keep test cases in the same module test file.
- [ ] Exact-head Go tests/vet and bounded CSS Fuzz verification pending.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Pending CI triggered by code/test commits `bf0196d` and `669d9cb`.


## Verification update

- Initial Go run [50262636813](https://github.com/jilieryuyi/go-headless/actions/runs/50262636813) exposed an incorrect integration-level regression fixture: the test input did not contain a balanced inner block, so the parser correctly rejected it. This was a test expectation/input issue, not a production failure.
- [x] Reworked both regressions to call `splitCSSVarArguments` directly with balanced inputs, asserting that a comma remains nested until the outer matching closer is consumed.
- [ ] Corrected exact-head Go run [50262792980](https://github.com/jilieryuyi/go-headless/actions/runs/50262792980) is queued; bounded CSS Fuzz run [50262792695](https://github.com/jilieryuyi/go-headless/actions/runs/50262792695) is queued.
- The initial failed run is recorded transparently; the corrected run will determine stage validation. CI does not block further work.


## Latest CI snapshot

- [x] Corrected Go run [50262792980](https://github.com/jilieryuyi/go-headless/actions/runs/50262792980): Ubuntu and Windows test/vet jobs passed.
- [ ] macOS remains queued in the same run.
- [ ] Bounded CSS Fuzz run [50262792695](https://github.com/jilieryuyi/go-headless/actions/runs/50262792695) remains in progress.
- Stage 176 remains open pending macOS and Fuzz completion; later development continues independently.
