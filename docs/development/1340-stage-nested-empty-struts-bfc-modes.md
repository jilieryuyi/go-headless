# Stage 1340 — preserve nested empty-block struts across BFC establishment modes

## Goal

Verify that nested empty-block signed margin struts remain inside a parent formatting context regardless of which supported CSS feature establishes that context. Stage 1339 covered the `display: flow-root` form; this stage covers two additional triggers.

## Coverage

The existing three-level empty descendant chain uses these margins:

- Outer: top +30px, bottom -12px.
- Middle: top +18px, bottom -8px.
- Inner: top +25px, bottom -20px.

The collapsed extrema are +30px and -20px, yielding a 10px parent content height. The test repeats this geometry with:

- `overflow: hidden` on the parent.
- `contain: layout` on the parent.

Both cases also assert that the parent's own +7px bottom margin is preserved and that the following sibling is positioned after that boundary, not pulled by descendant margins.

## Implementation

- Added `TestLayoutParentBFCContainsNestedEmptyBlockStrutAcrossBFCTriggers` to `layout_test.go`.
- No production code changes and no new test file.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1340.

## Validation

- [ ] Run Stage 1338–1340 focused tests and adjacent BFC/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- CI results are intentionally ignored per project instruction.
