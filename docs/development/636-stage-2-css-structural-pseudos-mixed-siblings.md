# Stage 636 — Structural sibling pseudo-classes with mixed node siblings

**Status: IMPLEMENTED; GO TESTS/VET PASSED; CSS FUZZ PENDING**

## Goal
Lock down the element-only sibling semantics of `:first-child`, `:last-child`, `:only-child`, and their `of-type` counterparts when text and comment nodes are interleaved, including use inside `:has()` and functional selector lists.

## Plan
- [x] Added `TestCSSStructuralPseudoClassesIgnoreNonElementSiblings` in root `css_test.go`.
- [x] Constructed sibling lists containing text nodes, comments, different element types, and repeated same-type elements.
- [x] Asserted first/last child, first/last-of-type, and only-child ignore non-element siblings.
- [x] Covered structural pseudos nested in `:has()`, `:is()`, and `:where()`.
- [x] Asserted selector specificity, serialization round-trip, and computed-style application.
- [ ] Inspect exact-head Go/vet/CSS Fuzz CI; failures or queue delays do not block Stage 637.

## Implementation
- Test commits: `522b69bf64b5f97c6d056459238ac905f8d79fb0`, `4525b913e6c5aa01fa1051d4b003c444f883aa61`, and `587c604a1f4771a8c16e96fa724a3ecf38ae5f3a` (fixture and specificity expectation refinements).
- No production change was required; structural sibling matching already skips non-element nodes.
- Tests remain colocated in root `css_test.go`.

## Validation policy
CI failures and queue delays are recorded but do not block continued development.


## CI follow-up — duplicate test name correction

- Initial CI on `522b69bf64b5f97c6d056459238ac905f8d79fb0` failed at compile time because the new test name duplicated the existing `TestCSSStructuralPseudoClassesIgnoreNonElementSiblings` at line 4366.
- Renamed the new coverage to `TestCSSStructuralPseudoClassesIgnoreInterleavedNonElementSiblings`.
- Correction commit: `e092eaf06ab18a56a814df38c2f17b062defc5c3`.
- The CSS fuzz workflow failure on the earlier commit had the same compile-time cause; exact-head reruns are pending.


## CI follow-up — fixture and duplicate-name corrections

- Subsequent CI showed the first rename had changed the pre-existing test declaration instead of the new declaration, leaving the duplicate in place. Restored the original test name at line 4366 and renamed the appended regression to `TestCSSStructuralPseudoClassesIgnoreInterleavedNonElementSiblings`.
- CI also exposed unsupported computed-style lookups for `border-top-color` via the `border-color` shorthand and `text-decoration-line` via `text-decoration`. Replaced those assertions with directly declared `outline-color` and `color` properties.
- Corrective commit: `e380e38139647a2c46221b80dc482df54eb7e2cd`.
- Exact-head Go/vet/CSS Fuzz validation pending.


## Validation update

- Go tests and `go vet` passed on Ubuntu, Windows, and macOS for cumulative test commit `fd2487d907f3539fabb66b713535e1de59bf1559` (workflow run `50459426196`).
- CSS relative-selector fuzz workflow for this commit remained in progress at the last check.
