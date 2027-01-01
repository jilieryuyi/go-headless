# Stage 2348 — Top-left shared-edge ownership across equivalent vertex orderings

Date: 2026-12-24
Branch: `main`

## Goal

Verify that two adjacent triangles continue to assign every sample on their shared diagonal to exactly one triangle when either triangle is supplied in any of its six vertex permutations.

## Progress

| Item | Status | Progress |
|---|---|---:|
| Exercise all six vertex permutations independently for both adjacent triangles | Implemented | 100% |
| Check multiple interior samples on the shared diagonal | Implemented | 100% |
| Normalize each permuted triangle's winding before applying the top-left predicate | Implemented | 100% |
| Keep the regression in the existing `raster_test.go` | Complete | 100% |
| User-local full-suite verification | Pending | 0% |

## Evidence

- Test: `TestRasterTopLeftSharedDiagonalOwnershipAcrossEquivalentTriangleOrderings`
- Test commit: `d969cf5d5c48689c425f81291edc38bf39bfcd7b`
- No production code changed.
- No additional test file created.

## Validation

Awaiting user-local result:

```sh
go test ./... -count=1 -v -timeout 300s
```

CI is intentionally ignored and is not part of completion criteria.
