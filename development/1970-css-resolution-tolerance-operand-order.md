# Stage 1970 — DPCM equality-tolerance operand-order boundaries

## Scope

Complete the dpcm-to-dppx equality-tolerance boundary matrix by checking that feature-first and value-first range comparisons are equivalent.

## Coverage

- Inclusive lower and upper tolerance boundaries in both operand orders.
- Values immediately outside both boundaries remain distinct in either operand order.
- Strict comparisons exclude equality at the tolerance boundary.
- Inclusive comparisons include equality at the tolerance boundary.
- All cases stay in the existing `TestCSSViewportRangeResolutionEquivalentUnitEquality` table in `page_pipeline_test.go`.

## Status

- [x] Regression cases added.
- [x] Development plan and bug tracker updated.
- [ ] Focused local test pending.
- [ ] Full local test suite pending.
- [x] No production changes; no new test file.
- [x] Work directly on `main`; ignore CI results.

## Verification

```powershell
go test . -run '^TestCSSViewportRangeResolutionEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```
