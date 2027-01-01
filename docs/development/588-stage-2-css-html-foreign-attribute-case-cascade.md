# Stage 588 — HTML/foreign attribute case cascade

## Goal
Verify attribute-name case matching differs correctly between HTML elements and foreign-content SVG/MathML elements, including cascade resolution.

## Scope
- HTML unqualified attribute selectors with mixed-case source names.
- SVG and MathML unqualified attribute selectors with case-sensitive names.
- Competing declarations to prove only the correct case variant wins.
- Keep tests in root `css_test.go`; production changes require a demonstrated defect.

## Progress
- [x] Reviewed existing HTML versus foreign-content attribute case handling in `matchesCSSAttributeSelectorWithNamespaces`.
- [x] Added `TestCSSHTMLAndForeignAttributeCaseCascade` to root `css_test.go`.
- [x] Covered mixed-case HTML attribute storage and selectors, verifying HTML ASCII-case-insensitive matching.
- [x] Covered SVG `viewBox` versus `viewbox` and MathML `mathvariant` versus `MATHVARIANT`, verifying foreign-content case-sensitive matching.
- [x] Asserted computed-style winners and an ID-over-attribute specificity result.
- [x] No production defect demonstrated; existing implementation already branches on the element namespace correctly.
- [x] Test commit: `f1131607e1ef6158317c7a411895a79be942b16c`.
- [ ] Record exact-head Go/CSS Fuzz CI completion and local focused/full Go tests plus vet when an execution environment is available. CI failures/queue delays do not block Stage 589.

## Acceptance
- HTML attribute names match ASCII-case-insensitively where appropriate.
- SVG/MathML attribute names remain case-sensitive.
- Cascade winners reflect only correctly matched selectors.
- Existing specificity and source-order behavior remain intact.

## Status
REGRESSION TEST COMMITTED; CI/LOCAL TEST VALIDATION PENDING.


## CI snapshot
- Go [50451187480](https://github.com/jilieryuyi/go-headless/actions/runs/50451187480): queued.
- CSS relative-selector Fuzz [50451187472](https://github.com/jilieryuyi/go-headless/actions/runs/50451187472): queued.
- Exact-head validation remains pending; CI delay does not block Stage 589.
