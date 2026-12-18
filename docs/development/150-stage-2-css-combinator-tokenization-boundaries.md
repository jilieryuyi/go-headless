# Stage 150 — CSS selector combinator and tokenization boundary audit

## Goal

Audit ordinary CSS selector combinators and top-level selector tokenization at syntax and matching boundaries. Focus on descendant, child, adjacent-sibling, and general-sibling combinators; escaped punctuation that resembles combinator tokens; whitespace; non-element siblings; and malformed combinator sequences.

## Planned work

- [x] Review `tokenizeCSSSelector`, `parseSelectorList`, `cssSelector.matches`, and sibling traversal helpers.
- [x] Add table-driven coverage for whitespace around combinators and mixed combinator chains.
- [x] Verify escaped `>`, `+`, `~`, and escaped whitespace remain part of identifiers rather than becoming combinator tokens.
- [x] Verify adjacent/general sibling matching skips text and comment nodes and remains within the same parent.
- [x] Verify malformed, repeated, leading, and trailing combinators are rejected without losing valid selector-list branches.
- [x] Keep all CSS selector regressions and Fuzz seeds in root `css_test.go`.
- [x] Modify production code only for reproducible tokenizer/parser/matcher defects.
- [x] Run focused/full tests, `CGO_ENABLED=0 go test ./...`, `CGO_ENABLED=0 go vet ./...`, cross-platform CI, and bounded CSS Fuzz.

## Constraints

- Keep tests colocated in root `css_test.go`.
- Preserve the existing supported selector subset and forgiving selector-list recovery rules.
- Record discoveries, corrections, commits, and validation results in this file, the top-level development plan, and roadmap.


## Initial regression coverage

Added to root `css_test.go`:

- `TestCSSCombinatorEscapedIdentifierPunctuation`: escaped `>`, `+`, `~`, and whitespace in IDs/classes remain identifier content while real combinators still match. Fixtures include comments and text between siblings.
- `TestCSSCombinatorWhitespaceAndMixedChains`: checks whitespace/no-whitespace forms and mixed child, adjacent-sibling, and general-sibling chains.
- `TestCSSCombinatorInvalidSequencesRecoverSelectorListBranches`: verifies repeated, leading, trailing, and unsupported combinator sequences are rejected while a valid selector-list branch still recovers.

Test commits: `d339aa955e6b6b8f82fd2e28aa36c346f91fc43f`, `9c9995faaa301173ad0fa8b3061937af257f8e64`, and `d1cff10f339d877882cf9425ee02c9cf5c4f0de3`. The first two commits corrected raw-string delimiter and CSS escape fixture spelling; no production code changed.

Exact-head validation is pending for [Go 50249001711](https://github.com/jilieryuyi/go-headless/actions/runs/50249001711) and [Fuzz 50249001759](https://github.com/jilieryuyi/go-headless/actions/runs/50249001759).


Added `TestCSSCombinatorsInsideFunctionalSelectorLists` to ensure combinators nested within `:is()`, `:where()`, and `:not()` arguments remain nested tokens and do not split the outer selector chain. Test commit: `f180d08d001dedd079391f8aaac1e89f38f81050`.

Final-head validation for this expanded Stage 150 slice: [Go 50249189009](https://github.com/jilieryuyi/go-headless/actions/runs/50249189009), [Fuzz 50249188917](https://github.com/jilieryuyi/go-headless/actions/runs/50249188917); jobs are provisioning/running.


## Descendant-combinator ancestor backtracking regression

Added `TestCSSDescendantMatchingBacktracksAcrossAncestorCandidates` in root `css_test.go`. The fixture has nested elements that both match the middle compound: the nearest matching ancestor fails the preceding child combinator, while the farther matching ancestor satisfies it. Correct CSS matching must backtrack to the farther candidate rather than stop at the nearest match.

Test commit: `95e18501f159df1f2fb458c6f2d9fa548309fba9`. Exact-head Go CI: [50249514882](https://github.com/jilieryuyi/go-headless/actions/runs/50249514882); bounded Fuzz: [50249514969](https://github.com/jilieryuyi/go-headless/actions/runs/50249514969). Both are queued. This test is intended to establish whether the current right-to-left matcher has a real backtracking defect before changing production code.


## Confirmed descendant-combinator backtracking defect and fix

The new regression failed on both Ubuntu and macOS in exact-head run [50249514882](https://github.com/jilieryuyi/go-headless/actions/runs/50249514882), confirming a production matcher defect. The previous right-to-left matcher selected the nearest ancestor matching an intermediate compound and committed to it. If that candidate failed an earlier child/adjacent relation, it never considered a farther candidate that could satisfy the full selector.

Reworked `cssSelector.matches` into recursive right-to-left matching. Descendant and general-sibling relations now try each candidate and backtrack when the remaining selector chain fails. A memoized `(node, compound-index)` state prevents repeated work. Production fix: `4263ac9c2eb9215f00f88abe8651cd144b10bca1`.

Exact-head validation for the fix is running: the production commit triggered Go CI [50249556516](https://github.com/jilieryuyi/go-headless/actions/runs/50249556516); documentation updates also triggered [50249565450](https://github.com/jilieryuyi/go-headless/actions/runs/50249565450) and [50249573881](https://github.com/jilieryuyi/go-headless/actions/runs/50249573881). The original regression Fuzz run [50249514969](https://github.com/jilieryuyi/go-headless/actions/runs/50249514969) was queued/running against the failing test-only commit and does not validate the production fix.


The recursive matcher fix passed exact-head validation before hot-path refinement:

- Cross-platform `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50249625742](https://github.com/jilieryuyi/go-headless/actions/runs/50249625742).
- Bounded CSS relative-selector Fuzz passed: [50249625632](https://github.com/jilieryuyi/go-headless/actions/runs/50249625632).

A follow-up performance review retained the original allocation-free greedy right-to-left path for ordinary successful matches. Memoized backtracking is now used only when that fast path fails, avoiding per-match map allocations on the common path. Refinement commit: `0d32d9c38e368ee040351fdbd1c6c7025d6ede21`. Exact-head CI/Fuzz for the refined implementation is pending: Go [50249826895](https://github.com/jilieryuyi/go-headless/actions/runs/50249826895), Fuzz [50249826872](https://github.com/jilieryuyi/go-headless/actions/runs/50249826872).


## Stage 150 closure

<badge color="success">COMPLETE</badge>

All planned combinator/tokenization boundaries are covered. Regression tests remain colocated in root `css_test.go`, including escaped combinator punctuation and whitespace, whitespace/no-whitespace mixed chains, nested functional selector lists, malformed sequences and selector-list recovery, text/comment sibling skipping, and combinator-like punctuation inside quoted attribute values.

A reproducible production defect was found in right-to-left matching: the matcher greedily selected the nearest intermediate ancestor/sibling and failed to retry farther candidates when the rest of the selector chain did not match. The matcher now backtracks across descendant and general-sibling candidates with memoized `(node, compound-index)` states (production fix `4263ac9c2eb9215f00f88abe8651cd144b10bca1`). The common successful path retains the original allocation-free greedy matcher; memoized backtracking is only used when greedy matching fails (optimization `0d32d9c38e368ee040351fdbd1c6c7025d6ede21`).

Final exact-head validation for test commit `25ea6e09129283e1eda2060df2d0aa4773135409`:

- `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed on Ubuntu, macOS, and Windows: [Go CI 50250035674](https://github.com/jilieryuyi/go-headless/actions/runs/50250035674).
- Bounded CSS relative-selector Fuzz passed: 668,739 executions in 30 seconds, no failures: [Fuzz 50250035822](https://github.com/jilieryuyi/go-headless/actions/runs/50250035822).

Stage 150 is closed. Proceed to Stage 151 in the CSS selector audit sequence.
