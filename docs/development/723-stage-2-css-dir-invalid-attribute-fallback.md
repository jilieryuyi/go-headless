# Stage 723 — CSS :dir() invalid attribute fallback

**Status: IN PROGRESS — plan archived before implementation**

## Context

The :dir() matcher resolves explicit direction, inherited direction, and dir=auto. The remaining boundary worth locking down is how unspecified, empty, and whitespace-padded invalid dir attributes interact with inheritance, especially when HTML and foreign-content attribute-name casing differ.

## Scope and acceptance criteria

- [ ] Match :dir(ltr) for elements with no directionality declaration and the document's default LTR direction.
- [ ] Verify empty and whitespace-padded invalid dir values do not create a directionality boundary and inherit the nearest valid ancestor's direction.
- [ ] Verify HTML dir attribute names and values are ASCII case-insensitive.
- [ ] Verify foreign-content dir attribute names remain case-sensitive while valid exact-name values are ASCII case-insensitive.
- [ ] Exercise direct :dir(), :is(), :not(), :has(), and nth-child(... of ...) matching and cascade.
- [ ] Keep all CSS tests in root css_test.go; production changes require a reproduced defect.
- [ ] Track exact-head Go Test/Vet and bounded CSS fuzz independently; CI failures do not block development.

## Implementation plan

1. Audit current direction resolution and existing Stage 717–720 fixtures.
2. Add a compact fixture for unspecified, empty, invalid, HTML-uppercase, and foreign-content cases.
3. Assert matching, inheritance boundaries, functional/relational composition, and cascade.
4. Correct production behavior only if a test reproduces a defect.
5. Update master plan, roadmap, and this stage record with exact commits and validation results.

## Progress

- [x] Audited existing :dir() inheritance, bdi, foreign-content, and form-control coverage.
- [x] Archived Stage 723 plan before implementation.
- [ ] Add invalid/unspecified directionality regression cases to root css_test.go.
- [ ] Review matcher behavior and correct only a reproduced defect.
- [ ] Record exact-head Go Test/Vet and CSS fuzz outcomes.
