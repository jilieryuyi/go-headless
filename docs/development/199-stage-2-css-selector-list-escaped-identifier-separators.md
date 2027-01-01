# Stage 199 — CSS selector-list escaped identifier separators

## Goal

Preserve escaped punctuation inside CSS type, class, and ID identifiers when selectors are serialized and parsed again. Identifier punctuation must never be reinterpreted as selector-list or compound-selector syntax.

## Plan and progress

- [x] Create an incremental follow-up from the Stage 198 CI failure.
- [x] Audit escaped comma handling: type, class, and ID identifiers share encodeCSSSelectorName, so the serializer boundary fix applies to all three.
- [x] Add colocated type/class/ID escaped-comma round-trip regressions in root css_test.go; the existing round-trip Fuzz seed continues to cover the type-selector reproducer.
- [x] Extend the reversible identifier marker and serializer restoration for escaped combinators, parentheses, comment delimiters, and universal-selector punctuation in css.go.
- [ ] Run focused tests, full CGO_ENABLED=0 go test ./..., go vet ./..., three-platform CI, and bounded selector Fuzz.
- [ ] Record exact-head results; do not mark acceptance before all required checks complete.

## Baseline evidence

Stage 198 run [50272907009](https://github.com/jilieryuyi/go-headless/actions/runs/50272907009) failed on Ubuntu and Windows with the same fixed-point failure for a CSS escaped-comma selector: serialization emitted a literal comma inside the type identifier. This establishes a concrete selector-list boundary defect and motivates this stage.

## Constraints

- Keep selector tests together in root css_test.go.
- Keep implementation in the existing CSS module.
- CI failures are recorded and corrected but do not stop subsequent development.
- Stage 199 remains open until exact-head verification is recorded.


## Implementation update

- Expanded TestCSSSelectorEscapedCommaRoundTrip to cover type, class, and ID identifiers. Each case asserts the escaped comma remains inside one identifier and parse/serialize/parse reaches a fixed point.
- Tests remain colocated in root css_test.go. Full verification remains pending.


## Additional boundary discovered

- The normal selector-list serializer restores the escaped-comma marker, but `serializeCSSRelativeSelectorList` had its own part-writing path and emitted raw internal markers. Escaped comma identifiers inside `:has()` therefore needed the same helper.
- Updated relative-selector serialization to call `serializeCSSSelectorPart` and added a colocated `:has()` escaped-comma regression to `TestCSSSelectorEscapedCommaRoundTrip`.

## Functional pseudo-class coverage

- Extended the shared escaped-comma round-trip table to cover `:is()`, `:where()`, `:not()`, and nested `:is(:has())` paths. This verifies the ordinary selector-list serializer and relative-selector serializer compose correctly through nested functional pseudo-classes.
- Exact-head verification remains pending for commit `782deac` and the follow-up regression expansion.


## Extended escaped-identifier delimiter audit

- The selector tokenizer also treats `>`, `+`, and `~` as combinators, parentheses as block delimiters, and `/*` as a comment opener. Decoded identifier punctuation in these positions must remain escaped after normalization.
- Extended the reversible private-use marker mapping and serializer restoration for those punctuation characters. Added type/class/ID round-trip cases covering the structural delimiters and comment opener.
- Exact-head test and CI verification pending.


## DOM matching verification

- Added `TestCSSSelectorEscapedStructuralIdentifiersMatchDOM` in root `css_test.go` to verify escaped structural punctuation against real parsed DOM attributes.
- Each case checks both the original escaped selector and its normalized serialization, exercising normalization and matcher decoding together.
- Exact-head Go CI and bounded Fuzz remain the acceptance gates.


## Exact-head CI tracking

- Latest implementation/test head: `4a5dfb84b95b473038f8d63830532ba4617c29bb`.
- Go workflow [50274339282](https://github.com/jilieryuyi/go-headless/actions/runs/50274339282): queued at the time this record was updated.
- CSS Fuzz workflow [50274339137](https://github.com/jilieryuyi/go-headless/actions/runs/50274339137): queued at the time this record was updated.
- Earlier-head Fuzz workflows completed successfully for `38edaa6` and `782deac`; these do not substitute for validation of the current head.
- Stage acceptance remains open until the latest head's focused/full tests, vet, platform matrix, and bounded Fuzz are complete.


## CI regression correction

- Exact-head Go CI on `ff7bd5b8614cc4bcc581906c2c618cc8aaabd0ba` exposed two failures in `TestCSSHasEscapedParenthesesAndQuotedDelimiters` on Ubuntu and Windows.
- The test inspected the internal compound-selector representation directly and expected decoded `(` / `)` bytes. Stage 199 now intentionally stores these structural punctuation characters as reversible marker pairs so they cannot be mistaken for function delimiters.
- Corrected the assertion to inspect `decodeCSSSelectorName` output. This preserves the semantic assertion while respecting the internal representation boundary; no production behavior was weakened.
- The failing run is recorded as a test expectation mismatch; rerun on the corrected exact head remains pending.

- Added an escaped structural-identifier cascade regression in root `css_test.go` to ensure the reversible marker representation does not change ID-versus-class specificity.


## Exact-head CI correction

- Go CI run `50275243837` failed on Ubuntu in `TestCSSHasEscapedParenthesesAndQuotedDelimiters`: the assertion expected decoded raw parentheses from a nested functional selector's serialized compound. The normalized nested argument intentionally retains CSS escapes so it can be parsed again without turning identifier punctuation into function delimiters.
- Updated the regression to assert the re-parseable escaped spelling (`\\)` / `\\(`) and added a relative-selector serialization round-trip assertion. No production code change is indicated by this failure.
