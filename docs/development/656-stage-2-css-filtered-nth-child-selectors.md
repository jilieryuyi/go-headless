# Stage 656 — CSS filtered nth-child selector-list boundaries

## Plan
- Expand CSS Selectors Level 4 `:nth-child(An+B of S)` and `:nth-last-child(An+B of S)` regression coverage.
- Verify sibling positions are counted only among elements matching the filter selector list.
- Cover comma-separated filter branches, complex filters, reverse indexing, and nonmatching sibling exclusion.
- Verify selector specificity includes the maximum filter-list specificity, and serialization round-trips preserve match behavior.
- Exercise computed-style cascade and malformed/unsupported filtered nth forms.
- Keep tests in root `css_test.go`; only change production code if the regression tests expose a concrete defect.

## Acceptance criteria
- Filtered forward and reverse indices count only matching element siblings.
- Selector-list filters match as a union and complex selectors retain their meaning.
- Specificity and serialization round-trip are stable.
- Invalid filters do not produce false matches.
- Exact-head Go test/vet and bounded CSS fuzz outcomes are recorded; CI failures do not stop unrelated work.

## Progress
- [x] Record plan before implementation.
- [x] Add focused tests to root `css_test.go`.
- [x] Update master plan and roadmap.
- [ ] Verify CI and archive results.


## CI correction log
- [x] Initial cross-platform Go run `50464317260` failed only because the test expected three type selectors in `#four:nth-child(3 of ul > li.eligible)`; the selector has an ID but no outer type selector, so the correct specificity is IDs=1, classes=2, types=2.
- [x] Corrected the test expectation in `css_test.go` (commit `45de9df`); no production change was warranted.
- [ ] Corrected-head Go/vet run `50464464109` and bounded CSS fuzz run `50464464122` are in progress.


## Corrected-head validation checkpoint
- [x] Ubuntu Go test/vet passed.
- [x] Windows Go test/vet passed.
- [ ] macOS Go test still in progress.
- [ ] Bounded CSS fuzz run `50464464122` still in progress.
- Validation run: `50464464109`.


## Go test/vet result
- [x] Corrected-head Go test/vet steps passed on Ubuntu, macOS, and Windows (run `50464464109`).
- [ ] Bounded CSS fuzz run `50464464122` remains in progress.


## Final validation
- [x] Corrected-head Go test/vet passed on Ubuntu, macOS, and Windows (run `50464464109`).
- [x] All five bounded CSS fuzz steps passed (run `50464464122`).
