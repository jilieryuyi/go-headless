# Stage 730 — CSS `:dir(auto)` Unicode first-strong conformance coverage

**Status: PLANNED**

## Context

Stages 727–729 expanded URL input handling and made first-strong subtree scanning iterative and depth-bounded. The scanner delegates character classification to `bidi.LookupRune`, but current directionality fixtures are concentrated on basic Latin and Hebrew samples. This stage adds direct conformance coverage for Arabic (AL), neutral-only prefixes, supplementary-plane strong characters, and neutral-only/empty strings. Production changes are intentionally out of scope unless a regression exposes a defect.

## Scope and acceptance criteria

- [ ] Add table-driven unit coverage for `cssFirstStrongInText` in root `css_test.go`.
- [ ] Verify neutral punctuation and Arabic-Indic digits do not override the first strong character.
- [ ] Verify Arabic AL and Hebrew R resolve RTL; Latin and a supplementary-plane L character resolve LTR.
- [ ] Verify the first strong character wins when LTR and RTL scripts are mixed in either order.
- [ ] Verify empty and neutral-only strings return no strong direction.
- [ ] Keep tests colocated in root `css_test.go`; no production change absent a reproduced defect.
- [ ] Track exact-head Go Test/Vet and CSS fuzz independently; CI failures or delays do not block subsequent increments.

## Implementation plan

1. Archive this plan before adding tests.
2. Add a focused table-driven test for `cssFirstStrongInText`.
3. Run exact-head Go Test/Vet and bounded CSS fuzz; inspect prior Stage 729 fuzz status.
4. Update the master plan, roadmap, and this stage record.

## Progress

- [x] Stage plan archived before implementation.
- [ ] Add Unicode bidi-class and first-strong ordering test cases.
- [ ] Record exact-head CI outcomes.
