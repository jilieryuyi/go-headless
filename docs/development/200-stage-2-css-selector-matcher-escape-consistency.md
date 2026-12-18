# Stage 200 — CSS selector matcher escape consistency

## Goal

Ensure selector parsing/normalization, DOM matching, and specificity calculation interpret escaped identifier punctuation consistently.

## Plan and progress

- [x] Audit parser normalization, matcher decoding, and specificity scanning for escaped identifier boundaries, including nested functional selector arguments.
- [x] Add DOM matching coverage for escaped structural punctuation and a cascade regression proving escaped ID specificity remains stronger than escaped class specificity.
- [x] Keep all selector tests in root css_test.go; keep implementation in the existing CSS module.
- [ ] Verify focused/full tests, vet, three-platform CI, and bounded selector Fuzz; CI failures do not block continued development.

## Dependencies

Stage 199 introduces the reversible marker representation for punctuation that can collide with selector-list, combinator, block, and comment syntax. Stage 200 begins after Stage 199's exact-head verification is recorded, but its audit plan is persisted now so work can continue incrementally.

## Constraints

- Do not broaden supported selector syntax without an explicit requirement.
- Add tests only for demonstrated parser/matcher/specificity mismatches.
- Keep same-module tests colocated in root css_test.go.
- Record CI failures and continue independent development; never mark acceptance before exact-head verification.


## Matcher and specificity audit update

- The matcher decodes internal identifier markers in type, ID, and class comparisons. The specificity scanner skips complete CSS escapes in source form and counts normalized selector delimiters; the expanded marker pairs remain opaque to its delimiter scan.
- Added `TestCSSSelectorEscapedStructuralIdentifierSpecificity` in root `css_test.go` to assert escaped structural ID selectors outrank escaped class selectors in both declaration-order directions.
- Exact-head CI verification is pending.

- Corrected the Go string literal escaping in the cascade fixture so the CSS parser receives a single CSS escape introducer (`\\3E`) rather than a literal escaped backslash.

- Added a nested `:is()` cascade regression: an escaped ID argument must contribute ID-level specificity even when the outer selector also contains a nonmatching class alternative.

- Reviewed the failed nested-parenthesis regression against the representation contract: nested functional arguments are serialized as valid CSS escapes; raw DOM identifier decoding occurs at matcher comparison boundaries, not by replacing the source spelling inside the serialized functional expression. Added explicit round-trip validation to the regression.


## Expanded functional pseudo-class specificity coverage

- Added focused cascade regressions for escaped ID identifiers inside `:not()`, `:where()`, and a leading-child `:has()` relative selector.
- Expected behavior: `:not()` inherits its argument's maximum specificity; `:where()` contributes zero; `:has()` inherits the maximum relative-branch specificity. Tests use actual DOM matching and competing class declarations, and remain colocated in root `css_test.go`.
- Exact-head CI verification pending.


## CI tracking

- Previous exact head `113c525e7ac88118eec1b3ae22b17598aa749480`: Go Ubuntu and Windows jobs completed successfully; macOS remained queued at the last check. CSS selector Fuzz remained in progress.
- New specificity regressions were added on `49ef93aab653a0b1b3c6a18299e4f2f09fc165e4`; exact-head Go and Fuzz workflows are queued. Stage acceptance remains pending.


## CI fixture correction

- Go CI on exact head `0c008393d36887f8ac7cfd3b136546ac07a0d945` exposed over-escaped CSS `\\3E` sequences in the new functional-pseudo specificity fixture. Corrected the Go string literals to use `\\3E` in source (one CSS escape at runtime), matching the existing escaped-ID regression conventions. No production matcher or specificity behavior was changed.
- Re-run exact-head CI after correction; acceptance remains pending.

- Added `:nth-child(1 of #escaped-id)` cascade regression: the escaped ID must match the sibling filter and contribute ID specificity in addition to the pseudo-class specificity. Exact-head CI pending.


## Latest verification snapshot

- Corrected fixture commit `538f6588256d2fe118e20d2ee060785a2de057b4`: Go Ubuntu and Windows jobs completed successfully; macOS was queued at the last check. CSS selector/dependency Fuzz remained in progress.
- Added the `:nth-child(1 of #a\\3E b)` sibling-filter and specificity regression in `69baa6cd85d980636d16f6d45e04abfaa33428fe`.
- Latest Go run: [50276173722](https://github.com/jilieryuyi/go-headless/actions/runs/50276173722), queued. Latest CSS Fuzz run: [50276173715](https://github.com/jilieryuyi/go-headless/actions/runs/50276173715), queued. No exact-head test result is available yet.


## Nested filtered-list specificity regression

- Added `TestCSSNthChildOfNestedIsEscapedIdentifierSpecificity`: the `of :is(.active, #a\\3E b)` filter must match an escaped DOM ID and contribute the maximum nested `:is()` specificity to `:nth-child()`; a competing two-class selector verifies the cascade result.
- This extends the existing direct escaped-ID `of` test without changing production code. Test remains in root `css_test.go`.

- Added nested `:nth-child(... of :is(...))` escaped-ID cascade coverage in `TestCSSNthChildOfNestedIsEscapedIdentifierSpecificity` (`20b1917f`). This checks both matching and maximum nested functional-pseudo specificity.
- Latest exact-head workflows for `20b1917f324a51061852bfe5c0302b31371e4c6a`: Go [50276454635](https://github.com/jilieryuyi/go-headless/actions/runs/50276454635) queued; CSS Fuzz [50276454667](https://github.com/jilieryuyi/go-headless/actions/runs/50276454667) queued. The previous documentation-only head `a1ec4ef` had Ubuntu/Windows successful and macOS queued; do not treat that as full acceptance of this code head.


## Nested `:where()` specificity in `:nth-child(... of ...)`

- Added `TestCSSNthChildOfNestedWhereKeepsZeroArgumentSpecificity`. The escaped-ID filter must still match, but the ID inside `:where()` must contribute zero specificity to the enclosing `:nth-child()` selector. A two-class competing rule asserts the expected cascade winner.
- This complements the nested `:is()` maximum-specificity test and guards the intentional contrast between the two functional pseudo-classes. Test remains colocated in root `css_test.go`.


## Exact-head CI snapshot — `e8afda5`

- Go workflow [50276720049](https://github.com/jilieryuyi/go-headless/actions/runs/50276720049): queued.
- CSS relative-selector Fuzz workflow [50276719920](https://github.com/jilieryuyi/go-headless/actions/runs/50276719920): queued.
- The previous code head `832510b6cb56afc90c865c83abf2007ff07f14b2` had Ubuntu and Windows Go jobs successful, with macOS queued at the last check. These results do not certify the current exact head.
- Added `TestCSSNthChildOfNestedWhereKeepsZeroArgumentSpecificity` in `e8afda5760498c39564f041915eca66290be3cfe`; exact-head verification remains pending.
