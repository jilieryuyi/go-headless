# Stage 712 — HTML enumerated attribute operator case matching

**Status: IMPLEMENTED — corrected CI validation pending**

## Context

The CSS attribute matcher applies ASCII-insensitive value comparison by default to HTML enumerated attributes and honors explicit `i` and `s` modifiers. Existing coverage verifies this mainly with exact-value selectors. This stage extends the regression surface across the complete attribute-operator set and checks the computed cascade, while ensuring the default HTML behavior does not leak into foreign-content attributes.

## Scope and acceptance criteria

- [ ] Exercise `=`, `~=`, `|=`, `^=`, `$=`, and `*=` against HTML enumerated attributes with mixed-case values.
- [ ] Verify explicit `s` disables the HTML default folding and explicit `i` remains enabled.
- [ ] Verify ordinary non-enumerated HTML attributes remain case-sensitive without `i`.
- [ ] Verify SVG/foreign-content attributes remain case-sensitive without `i`.
- [ ] Verify the expected declarations survive the integrated cascade.
- [ ] Keep all CSS tests in root `css_test.go`; change `css.go` only if a test demonstrates a defect.
- [ ] Track exact-head Go test/vet and CSS fuzz independently; neither blocks continued development.

## Implementation plan

1. Recheck the HTML enumerated-attribute helper and current focused tests.
2. Add a table-driven operator matrix to root `css_test.go`.
3. Add negative controls for `s`, ordinary attributes, and foreign-content nodes.
4. Run focused and repository-wide validation through CI.
5. Correct production behavior only if the new regression matrix exposes a mismatch.
6. Update the total plan, roadmap, and this stage record with commit and CI outcomes.

## Progress

- [x] Inspected current matcher and existing exact-value HTML enumerated-attribute coverage.
- [x] Archived Stage 712 plan before implementation.
- [x] Added `TestCSSHTMLEnumeratedAttributeOperatorsUseASCIICaseInsensitiveValues` to root `css_test.go` (commit `a1c28b62947bb695a5a432262a0cb04b71b45edb`).
- [x] Reviewed existing matcher semantics; test-only coverage was appropriate, with no production change required.
- [x] Initial CI run `50484842633` exposed only a fixture assertion problem: `opacity` is present in computed default styles, so its presence did not prove selector matching.
- [x] Replaced `opacity`/`visibility` with `word-spacing`/`letter-spacing`; follow-up CI showed computed styles still include initial `word-spacing`, so the negative assertion now checks that the value is not the selector's distinctive `1px` declaration (commit `46c928cfb1945137cc9b5cab92d409751c6da3f`).
- [ ] Fresh exact-head Go test/vet and CSS fuzz runs for `46c928cfb1945137cc9b5cab92d409751c6da3f` are awaiting workflow dispatch.
