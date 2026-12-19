# Stage 723 — CSS :dir() invalid attribute fallback

**Status: IMPLEMENTED — Go Test/Vet passed; CSS fuzz pending**

## Context

The :dir() matcher resolves explicit direction, inherited direction, and dir=auto. The remaining boundary worth locking down is how unspecified, empty, and whitespace-padded invalid dir attributes interact with inheritance, especially when HTML and foreign-content attribute-name casing differ.

## Scope and acceptance criteria

- [x] Match :dir(ltr) for elements with no directionality declaration and the document's default LTR direction.
- [x] Verify empty and whitespace-padded invalid dir values do not create a directionality boundary and inherit the nearest valid ancestor's direction.
- [x] Verify HTML dir attribute names and values are ASCII case-insensitive.
- [x] Verify foreign-content dir/Dir attribute names remain distinct in the parsed DOM; Stage 722 establishes that neither form has HTML directionality semantics.
- [x] Exercise direct :dir(), :is(), :not(), :has(), and nth-child(... of ...) matching and cascade.
- [x] Keep all CSS tests in root css_test.go; no production change was required.
- [x] Go Test/Vet passed on Ubuntu, macOS, and Windows in run [50488645826](https://github.com/jilieryuyi/go-headless/actions/runs/50488645826).
- [x] CSS fuzz [50488645796](https://github.com/jilieryuyi/go-headless/actions/runs/50488645796) completed successfully.

## Implementation plan

1. Audit current direction resolution and existing Stage 717–720 fixtures.
2. Add a compact fixture for unspecified, empty, invalid, HTML-uppercase, and foreign-content cases.
3. Assert matching, inheritance boundaries, functional/relational composition, and cascade.
4. Correct production behavior only if a test reproduces a defect.
5. Update master plan, roadmap, and this stage record with exact commits and validation results.

## Progress

- [x] Audited existing :dir() inheritance, bdi, foreign-content, and form-control coverage.
- [x] Archived Stage 723 plan before implementation.
- [x] Added `TestCSSDirInvalidAndUnspecifiedAttributesPreserveDirectionInheritance` to root `css_test.go` (commit `bf45d2b4173746ca3d4a7ba1bbcbc6ffb99841fb`).
- [x] Verified the existing matcher correctly handles default LTR, empty/invalid inheritance, HTML ASCII case-insensitivity, and foreign-content attribute-name case-sensitivity; no production correction was required.
- [x] Go Test/Vet run `50488645826` passed on Ubuntu, macOS, and Windows.
- [x] CSS fuzz [50488645796](https://github.com/jilieryuyi/go-headless/actions/runs/50488645796) completed successfully.
