# Stage 080 — CSS computed-style ancestor memoization

## Goal

Avoid repeatedly computing the same ancestors during a single computed-style query, especially when several inherited or CSS-wide keyword properties consult the parent.

## Implementation

- Added a per-query cache keyed by DOM node pointer.
- The public internal entry point creates a fresh cache for each query.
- Recursive parent resolution reuses cached computed values.
- Cached maps are treated as immutable; children copy inherited entries into their own map before applying declarations.
- Added a regression ensuring mutations to one returned style do not contaminate a subsequent query.
- Added a 128-level deep-tree benchmark reporting allocations.

## Verification

The commit's CI run is the authority for cross-platform test and vet status. Benchmark numbers are intentionally not asserted because runtime and hardware differ across operating systems.
