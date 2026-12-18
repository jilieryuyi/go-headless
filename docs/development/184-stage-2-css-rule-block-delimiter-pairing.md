# Stage 184 — CSS rule block nested delimiter pairing

## Goal

Ensure rule-block boundary scanning only closes the outer CSS block when the matching outer `}` is encountered, not when a brace appears inside an unclosed parenthesis or square-bracket component.

## Audit finding

- `findCSSBlockEnd` tracked only curly-brace depth.
- A `}` encountered while a function `()` or square-bracket ([]) component was still open could prematurely close the rule block.
- The shared declaration-value validator already rejects crossed/mismatched component delimiters; the outer block scanner must preserve the same nesting ownership so it does not truncate the declaration body before validation and recovery.

## Plan

1. Validate the supplied opening offset and opening brace.
2. Track `()`, ([]), and ({}) using a typed delimiter stack.
3. Ignore mismatched closing delimiters instead of popping an unrelated opener.
4. Continue to treat quoted strings and complete CSS escapes as opaque.
5. Add direct scanner and stylesheet-level regressions in root `css_test.go`.
6. Verify exact-head Go tests/vet and bounded CSS Fuzz; CI does not block the next increment.

## Progress

- [x] Audit `findCSSBlockEnd` and reproduce the curly-only nesting gap.
- [x] Replace brace depth with typed delimiter pairing.
- [x] Reject invalid opening offsets and malformed trailing escapes conservatively.
- [x] Add mixed `()`, ([]), and ({}) scanner regressions.
- [x] Add stylesheet-level recovery regression proving later declarations/rules remain visible.
- [ ] Verify exact-head Go tests/vet and bounded CSS Fuzz.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`

## Verification

Code commit: `f73c8ce041424398c34d24096a6eb30c96482788`. Test commit: `2c80fdb248c8dc26679e2424fd149f966cab83db`.

- Go run [50265344618](https://github.com/jilieryuyi/go-headless/actions/runs/50265344618): queued at creation; Ubuntu/Windows subsequently started, macOS queued.
- CSS Fuzz run [50265344641](https://github.com/jilieryuyi/go-headless/actions/runs/50265344641): in progress.
- No passing result is claimed yet.
