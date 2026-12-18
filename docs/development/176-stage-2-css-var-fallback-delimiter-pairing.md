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
