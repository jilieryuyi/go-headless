# Stage 198 — CSS selector normalization round-trip invariants

## Goal

Strengthen the CSS selector parser's normalization contract after Stage 195–197 introduced escaped pseudo-class and attribute-name handling. The parser, serializer, and matcher must preserve selector structure across normalization, including escaped punctuation, nested functional selectors, attribute operators, quoted values, and malformed input.

## Plan and progress

- [x] Re-read the current `main` baseline and Stage 195–197 records.
- [x] Confirm the existing selector Fuzz target checks determinism but does not assert parse/serialize/parse structural stability.
- [x] Add a new round-trip Fuzz target and escaped delimiter/nested pseudo-class seeds to the existing root `css_test.go` (commit `c615c6d5`).
- [ ] Extend `FuzzCSSSelectorParserDeterminism` with round-trip invariants and seeds spanning escaped attribute delimiters, escaped functional pseudo names, nested lists, and malformed boundaries.
- [ ] Review fuzz/CI feedback and fix only demonstrated defects; preserve unsupported-selector rejection behavior.
- [ ] Run focused selector tests, full `CGO_ENABLED=0 go test ./...`, `go vet ./...`, and bounded selector fuzz locally when execution is available.
- [ ] Record exact-head Ubuntu, macOS, and Windows CI plus fuzz results; CI failures remain non-blocking for subsequent stages.

## Baseline findings

- Stage 197 fixed decoded attribute-name delimiters being reinterpreted during selector normalization and added direct DOM coverage plus Fuzz seeds.
- The existing `FuzzCSSSelectorParserDeterminism` checks repeatability of tokenization and serialized selector lists, but it does not verify that serializing and reparsing preserves the same normalized representation.
- The latest known main commit is `523da1d31cebd9e9cb6280112a72a8092ee54423`. Push workflow run [50272429349](https://github.com/jilieryuyi/go-headless/actions/runs/50272429349) is queued. No local Go execution was performed during this GitHub-only pass.

## Implementation update\n\n- Added `FuzzCSSSelectorParserRoundTrip` to root `css_test.go`. It checks that `parseSelectorList` followed by `serializeCSSSelectorList` reaches a fixed point after reparsing.\n- Added seeds for escaped attribute-name delimiters, escaped functional pseudo names, nested functional selector lists, quoted attribute values, and malformed selectors.\n- No production-code change is claimed at this point; the new invariant is intended to expose normalization defects before a targeted fix is made.\n- Code/test commit: `c615c6d5a166434746c057c6207be9a83d657260`. Push workflow run was not yet visible when checked; local Go tests/vet have not been run in this GitHub-only session.\n\n## Constraints

- Keep all CSS tests together in root `css_test.go`.
- Keep this stage incremental; do not rewrite or renumber historical roadmap entries.
- A failed, queued, or unavailable CI run is recorded accurately and must not stop implementation of later stages.


## CI update

- Exact code/test head `c615c6d5a166434746c057c6207be9a83d657260` has selector/dependency Fuzz run [50272723766](https://github.com/jilieryuyi/go-headless/actions/runs/50272723766) in progress; job setup completed and Go setup is running.
- Exact code/test head Go run [50272723816](https://github.com/jilieryuyi/go-headless/actions/runs/50272723816): Ubuntu and Windows jobs are in progress (setup phase); macOS is queued.
- No pass/fail conclusion is available yet. Continue implementation independently of these runs.


## CI failure and correction

- Go run [50272723816](https://github.com/jilieryuyi/go-headless/actions/runs/50272723816) checked out exact test head `c615c6d5`; Ubuntu failed in the new Fuzz seed because the comma-escape fixture contained two literal backslashes (`a\\\\2C b`) rather than one CSS hex escape. This was a test-fixture defect, not a production-code failure.
- Corrected all newly added round-trip Fuzz seeds to use single CSS escape backslashes in commit `33e2040086102eee5318b99dc28fb2c801998e79`.
- Re-run for the corrected head was not yet visible at the time of this update. Windows was still running and macOS queued on the prior head; selector Fuzz run [50272723766](https://github.com/jilieryuyi/go-headless/actions/runs/50272723766) remained in progress.
- CI failure was recorded and did not stop the next corrective commit.


## Corrected-head CI

- Corrected code/test head `33e2040086102eee5318b99dc28fb2c801998e79` now has Go run [50272843684](https://github.com/jilieryuyi/go-headless/actions/runs/50272843684): Ubuntu and Windows jobs in progress; macOS queued.
- Selector/dependency Fuzz run [50272843754](https://github.com/jilieryuyi/go-headless/actions/runs/50272843754) is in progress.


## CI failure analysis and production correction

- Exact-head Go run [50272907009](https://github.com/jilieryuyi/go-headless/actions/runs/50272907009) failed on Ubuntu and Windows in FuzzCSSSelectorParserRoundTrip/seed#10; both failures reproduce the same normalization defect: escaped comma in a type identifier was decoded to a literal comma, then serialized as a selector-list separator (a,b), causing the next parse to normalize it as a, b.
- The defect is in production normalization/serialization, not a platform-specific issue. The serializer now emits an escaped comma for the internal comma marker, and the identifier marker decoder preserves the decoded comma for matching.
- Added TestCSSSelectorEscapedCommaRoundTrip next to the existing CSS selector tests in root css_test.go; retained the Fuzz seed as ongoing regression coverage.
- Production/test correction committed on main as `89260ad20bc2e7ba0f63714841c5b3b18a2e1953`. Exact-head tests/vet, three-platform CI, and bounded selector Fuzz remain pending; Stage 198 stays IN PROGRESS until evidence is recorded.
- The CI failure did not block this correction or the next planned stage.
