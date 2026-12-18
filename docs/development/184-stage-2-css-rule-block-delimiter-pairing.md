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


## CI feedback and correction

- Initial Go run [50265344618](https://github.com/jilieryuyi/go-headless/actions/runs/50265344618) failed broadly because the first typed-stack implementation compared a closing `}` against `}` rather than its opener `{`. The mismatch caused rule blocks not to close and cascaded into stylesheet/layout failures.
- Corrected the opener comparison in commit `d7ac12ade275ab8128474fc3a27f89a4c06b1ad2`.
- The same CI run also exposed the need to preserve the repository's existing recovery behavior for an unclosed function followed by a declaration boundary. Added conservative semicolon recovery only when the remaining suffix cannot close the dangling component and starts a valid declaration (`8762eb4f`).
- Added direct regressions for that recovery path (`8565d9b5`).
- Exact corrected-head Go run [50265683954](https://github.com/jilieryuyi/go-headless/actions/runs/50265683954) and CSS Fuzz run [50265683992](https://github.com/jilieryuyi/go-headless/actions/runs/50265683992) are queued. Stage remains open pending results.


## Second CI feedback and recovery-boundary refinement

- Corrected-head run [50265683954](https://github.com/jilieryuyi/go-headless/actions/runs/50265683954) exposed one existing layout regression: malformed declarations without a following recovery declaration were incorrectly recovered because `looksLikeCSSDeclaration` searched for a colon beyond a closing rule brace.
- Bounded declaration lookahead now stops at unescaped `{`, `}`, or `;`, while consuming CSS escapes before checking delimiters (`f496bc1d`).
- Added direct tests for valid declaration prefixes and rule-boundary false positives (`828711ea`).
- A new exact-head CI run for the latest test commit has not yet appeared; Stage remains IN PROGRESS.


## Outer-rule recovery and block-start audit

- Run [50265899051](https://github.com/jilieryuyi/go-headless/actions/runs/50265899051) and its subsequent exact-head Go run [50265937216](https://github.com/jilieryuyi/go-headless/actions/runs/50265937216) still failed the existing layout case where an unclosed function has no following recoverable declaration. The failure was caused by the scanner refusing to let the outer rule brace recover an unmatched inner component.
- Added conservative outer-rule recovery: at a mismatched `}`, if the remaining suffix cannot close the outstanding nested component, treat this brace as the current rule's closing boundary (`5358b222`). If a later matching closer exists, keep scanning the nested component.
- Added regressions for malformed-function/no-recovery and for a crossed closer followed by valid matching closers (`6af43241`).
- Continued the planned `findCSSBlockStart` audit. It now tracks nested `()`, ([]), and nested braces and only returns a top-level rule opener; crossed delimiters do not pop unrelated openers (`d303adf3`).
- Added direct tests for braces inside functions/brackets and crossed nested delimiters (`251ea7c6`, `7ea10dd8`).
- Go run [50266185119](https://github.com/jilieryuyi/go-headless/actions/runs/50266185119), associated with the outer-rule recovery commit: Ubuntu and Windows passed; macOS remains queued. Fuzz run [50266185093](https://github.com/jilieryuyi/go-headless/actions/runs/50266185093) is still running.
- The newest block-start scanner/test commits were pushed after that run; exact-head CI for `7ea10dd8` has not appeared yet. Stage remains IN PROGRESS.


## Latest CI feedback — block-start regression fixture

- Exact-head Go run [50266319941](https://github.com/jilieryuyi/go-headless/actions/runs/50266319941) failed at compile time because the new test referenced a nonexistent `cssSelector.raw` field; the actual selector stores compound parts in `parts`.
- CSS Fuzz run [50266320009](https://github.com/jilieryuyi/go-headless/actions/runs/50266320009) failed in the same workflow cycle. The Go compile error is independently confirmed in the Go job log.
- Corrected the assertion to inspect `strings.Join(selector.parts, " ")` in commit `37234422`.
- Exact-head CI for the corrected test commit has not yet appeared. Stage remains IN PROGRESS; no green status is claimed.


## Follow-up CI — expected-offset correction

- Correcting the selector test's invalid struct field exposed an off-by-one in the three nested-block-start expectations: the fixture searched for the preceding whitespace instead of the actual opening brace.
- The Go run [50266487669](https://github.com/jilieryuyi/go-headless/actions/runs/50266487669) failed those three assertions; corrected the expected offset to search for the actual `{ color` token in commit `7d39c17d`.
- The Fuzz run [50266487744](https://github.com/jilieryuyi/go-headless/actions/runs/50266487744) was still running at last inspection.
- Exact-head verification for the offset correction is pending. Stage remains IN PROGRESS.


## Exact-head rerun after offset correction

- Go run [50266577629](https://github.com/jilieryuyi/go-headless/actions/runs/50266577629): Windows running; Ubuntu and macOS queued at the latest check.
- CSS Fuzz run [50266577647](https://github.com/jilieryuyi/go-headless/actions/runs/50266577647): in progress.
- These jobs target the corrected test commit `7d39c17d`; no result is yet claimed.


## Latest corrected-head CI status

- Go run [50266577629](https://github.com/jilieryuyi/go-headless/actions/runs/50266577629): Ubuntu passed and Windows passed; macOS remains queued.
- CSS Fuzz run [50266577647](https://github.com/jilieryuyi/go-headless/actions/runs/50266577647): still in progress at the latest poll. Its log artifact was not yet available for retrieval.
- Reviewed the scanner's comment path: `parseCSS` strips comments before invoking the block-start/end scanners; quoted and escaped comment-like content already has focused regression coverage. No speculative scanner change was made without a failing case.
- Stage 184 remains IN PROGRESS until macOS and Fuzz complete and the latest changes have verified results.
