# Stage 148 — CSS specificity and cascade boundary audit

## Goal

Audit the consistency of selector specificity calculation and cascade outcomes for supported functional pseudo-classes, nested selector lists, and escaped identifiers. Keep the scope within the selector and computed-style behavior already implemented by this repository.

## Planned work

- [ ] Add direct specificity tuple tests for compound selectors and multi-compound selectors, including lexicographic ID/class/type precedence.
- [ ] Cross-check `:is()`, `:not()`, `:where()`, and `:has()` specificity against their respective argument-list rules, including nested combinations.
- [ ] Verify `:nth-child()` / `:nth-last-child()` `of` filters contribute the maximum valid filter-branch specificity and retain the pseudo-class contribution.
- [ ] Verify escaped punctuation and Unicode identifiers do not alter specificity token boundaries.
- [ ] Add cascade integration tests where matching and non-matching selector-list branches have different specificity, and where equal specificity is resolved by source order.
- [ ] Keep every regression in root `css_test.go`; only change production code when a concrete incorrect specificity or cascade result is reproduced.
- [ ] Run focused tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Implementation constraints

- Keep CSS selector tests in root `css_test.go`; do not split module tests into separate files.
- Preserve the existing supported selector subset and compatibility documentation.
- Do not expand into unsupported pseudo-elements, origins, layers, or full browser cascade semantics unless existing code explicitly supports them.
- Document every correction and verification result before closing the stage.

## Progress

<badge color="success">COMPLETE</badge> Stage 148 implementation and verification are complete. Initial source inspection found specificity and cascade coverage for common functional pseudo-classes; this stage will focus on boundary combinations and testable tuple/cascade invariants before changing production code.


## Initial implementation

Added two regression tests to root `css_test.go`:
- `TestCSSSpecificityFunctionalPseudoClassBoundaries` checks specificity tuples for nested `:is()`, `:not()`, `:where()`, `:has()`, and `:nth-child(... of ...)` / `:nth-last-child(... of ...)`.
- `TestCSSSpecificityFunctionalPseudoClassCascadeAndSourceOrder` checks the specificity of non-matching ID branches in `:not()`, zero contribution from `:where()`, and source-order tie breaking.

No production code has been changed. Implementation commits: `591def404e1782df85b6d00bfd85f379f79db10b` and `1dbd8b25ad5edae1586d34308d774ef4980e23b8`.

Exact-head cross-platform test/vet and bounded Fuzz verification are pending.


## CI feedback and fixture correction

The first exact-head test run [50246047294](https://github.com/jilieryuyi/go-headless/actions/runs/50246047294) found that the cascade fixture used `:where(#zero)`, which correctly made the selector fail to match the target. This was a test-fixture error, not evidence of a specificity implementation defect. Updated the fixture to `:where(.featured)` so the zero-specificity pseudo-class matches while the `:is()` non-matching ID branch still controls specificity. Correction commit: `779a71d383c1ebed286ecba3066e883696fe6d8a`. Production code remains unchanged.


## Escaped-identifier specificity defect and correction

Source review found a concrete specificity bug: `cssCompoundSpecificity` scanned raw bytes and interpreted punctuation escaped inside an identifier (for example `\\:`, `\\.`, `\\#`, or `\\[`) as selector delimiters. This could incorrectly add pseudo-class, class, or ID specificity to a single escaped type/class/ID selector.

Fixed the scanner to skip each complete CSS escape using the existing `consumeCSSEscape` helper before processing selector delimiters. Added `TestCSSSpecificityEscapedIdentifierPunctuation` to root `css_test.go` for escaped class, ID, and type identifiers. Production fix commit: `77963dfe1d8eaf5c4f6f196453894560d35611a9`; regression test commit: `441c47091d1e913fd3c2f9095883e98a039c1c45`.

The earlier Stage 148 test/vet run [50246124481](https://github.com/jilieryuyi/go-headless/actions/runs/50246124481) passed on all three platforms but predates this fix. Its bounded Fuzz run [50246124418](https://github.com/jilieryuyi/go-headless/actions/runs/50246124418) also passed, but both checks must be repeated on the new exact main head before Stage 148 can close.


## CI compile feedback and correction

The first post-fix CI/Fuzz attempts on commits `77963dfe` / `441c4709` failed at compilation because the newly added Go rune comparison was emitted with an over-escaped rune literal (`'\\\\'`), not because of a selector test failure. Corrected the literal to the single backslash rune in `c74ea41ca1ea519e968b280a0f294177da582a4a`. The failed run logs are recorded in [Go run 50246374375](https://github.com/jilieryuyi/go-headless/actions/runs/50246374375) and [Fuzz run 50246319434](https://github.com/jilieryuyi/go-headless/actions/runs/50246319434); these runs predate the correction and do not count as verification.


## Follow-up normalization fix and verification tracking

The first escaped-punctuation scanner fix exposed a second normalization boundary: escaped colons and brackets were decoded into raw punctuation by `encodeCSSSelectorName`, so the specificity scan still interpreted them as structural delimiters. Extended the reversible private-use marker encoding to preserve `:`, `[`, and `]` in normalized selector names, and extended decoding accordingly. Fix commit: `f968953d3b4c3f777c59dd013ea7f3df7f5aa510`.

Corrected the regression fixtures to contain one CSS escape backslash (rather than an escaped backslash) in `ee77608b62459c559c345955c41407df391faeff`. Ubuntu tests and vet pass on the corrected production commit [run 50246644497](https://github.com/jilieryuyi/go-headless/actions/runs/50246644497); macOS and Windows are still running. Bounded Fuzz [run 50246644433](https://github.com/jilieryuyi/go-headless/actions/runs/50246644433) is running. Stage 148 remains **verification pending**.


## Latest validation update

- [x] Exact-code-commit test/vet passed on Ubuntu, macOS, and Windows: [run 50246644497](https://github.com/jilieryuyi/go-headless/actions/runs/50246644497).
- [x] The corrected escaped-identifier specificity regression tests pass on all three operating systems in the same run.
- [ ] Bounded Fuzz remains in progress: [run 50246644433](https://github.com/jilieryuyi/go-headless/actions/runs/50246644433).
- [ ] The documentation-only current-main verification run [50246736861](https://github.com/jilieryuyi/go-headless/actions/runs/50246736861) has Ubuntu passed; macOS and Windows remain in progress.


## Additional matching regression

Added `TestCSSSelectorEscapedStructuralPunctuationMatching` to ensure the new reversible marker encoding still matches DOM class and ID values containing escaped colon, dot, and square-bracket punctuation. Test commit: `f54fb3253d8341821effbee642107e9c501a9f2b`.

Exact-head verification for this additional test is pending: [Go run 50246900765](https://github.com/jilieryuyi/go-headless/actions/runs/50246900765) (Ubuntu test/vet passed; macOS and Windows still running) and [Fuzz run 50246900778](https://github.com/jilieryuyi/go-headless/actions/runs/50246900778) (queued). Earlier production-fix commit cross-platform test/vet and bounded Fuzz both passed: [50246644497](https://github.com/jilieryuyi/go-headless/actions/runs/50246644497), [50246644433](https://github.com/jilieryuyi/go-headless/actions/runs/50246644433).


## Stage 148 closure

- [x] Specificity tuple and lexicographic precedence coverage for functional pseudo-classes and nested selectors.
- [x] Cascade integration coverage for non-matching selector-list branches, `:where()` zero specificity, and source-order ties.
- [x] Fixed escaped punctuation being misread as selector delimiters during specificity scanning.
- [x] Preserved escaped colon and square brackets through selector-name normalization/decoding.
- [x] Added escaped identifier specificity and actual DOM matching regressions in root `css_test.go`.
- [x] Exact-head cross-platform tests and vet passed on Ubuntu, Windows, and macOS: [run 50246900765](https://github.com/jilieryuyi/go-headless/actions/runs/50246900765).
- [x] Exact-head bounded CSS relative-selector Fuzz passed: [run 50246900778](https://github.com/jilieryuyi/go-headless/actions/runs/50246900778). Log reports 312,377 executions in 30 seconds with no failures.
- [x] Updated development plan and roadmap; archived this stage as complete.

Stage 148 is closed. All CSS selector regression tests remain colocated in root `css_test.go`.
