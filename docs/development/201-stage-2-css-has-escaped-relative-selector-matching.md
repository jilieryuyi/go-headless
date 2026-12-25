# Stage 201 — CSS :has() escaped relative-selector matching

## Goal

Verify that escaped identifier punctuation remains opaque to selector tokenization and normalization inside the relative-selector grammar used by `:has()`, including mixed child and sibling combinators.

## Plan and progress

- [x] Audit the existing `:has()` relative-selector parser, serializer, and matcher; confirm the implementation delegates compound matching to the shared CSS matcher.
- [x] Add a DOM-level regression for escaped class and ID punctuation across child and adjacent/general-sibling combinators.
- [x] Check both authored and normalized selector strings against the same DOM node.
- [x] Add the focused regression as a seed to the existing selector normalization Fuzz target.
- [ ] Run focused/full tests, vet, three-platform CI, and bounded selector Fuzz; record exact-head results without blocking subsequent stages.

## Constraints

- Keep implementation in `css.go` and all selector tests/Fuzz seeds together in root `css_test.go`.
- Do not alter selector semantics unless a regression demonstrates a production defect.
- Preserve existing forgiving/unforgiving selector-list behavior.
- Record failures accurately; a queued or failed CI job is not acceptance evidence and must not stop independent development.

## Initial audit

The relative-selector parser inserts a synthetic anchor compound and delegates the remaining compounds to `normalizeCSSCompound`; matching delegates to `matchesCSSCompound`. The current Stage 200 coverage checks escaped ID specificity in a direct-child `:has()` case, but does not exercise escaped class and ID identifiers together across a sibling combinator, nor compare authored and serialized relative-selector forms at the DOM-matching boundary.

## Verification

Pending implementation and exact-head CI.


## Implementation update

- Added `TestCSSHasEscapedRelativeSelectorMatchingAcrossSiblingCombinators` in root `css_test.go`.
- Covers escaped `+` in a class identifier and escaped `>` in an ID identifier inside `:has()`, using child, adjacent-sibling, and general-sibling relationships.
- Each case runs against both the authored selector and `serializeCSSSelectorList` output.
- Added the focused selector as a seed to `FuzzCSSSelectorParserRoundTrip`.
- The initial raw-string fixtures were over-escaped; corrected them before recording the final test head. Latest code/test commit: `cc0d664b0a6b51e10d5a3f085fc0786ff7031486`.
- No production change was made because the audit identified a coverage gap, not a confirmed matcher defect.

## CI tracking

- Stage 200 Go run `50276801830` targets docs-only head `e38743d2dc32cb8c8013d846c34aa417927146b3` and was queued at the latest observation; it does not validate the Stage 201 test head.
- Stage 201 exact-head Go and bounded selector Fuzz results are pending. Do not mark acceptance until the final code/test head has been checked.


## CI refresh

- Go run [50277086382](https://github.com/jilieryuyi/go-headless/actions/runs/50277086382) targets exact code/test head `cc0d664b0a6b51e10d5a3f085fc0786ff7031486`: Ubuntu test and vet passed; Windows test and vet passed (job cleanup still in progress); macOS queued.
- Bounded CSS selector/dependency Fuzz run [50277086444](https://github.com/jilieryuyi/go-headless/actions/runs/50277086444) is in progress.
- Stage 201 remains open pending macOS and Fuzz completion; Stage 202 proceeds independently.
