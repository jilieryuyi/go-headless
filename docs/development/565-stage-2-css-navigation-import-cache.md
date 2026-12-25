# Stage 565 — Navigation-wide CSS import cache

## Goal

Avoid refetching the same imported stylesheet when it is referenced by multiple external or embedded stylesheets in one navigation, without collapsing its cascade positions.

## Implementation

- Introduce one import expansion cache scoped to the navigation candidate.
- Reuse the cache for each linked stylesheet and each embedded style block.
- Keep per-root import-count accounting and per-import ancestor cycle detection independent.
- Cached expanded source is inserted at every `@import` occurrence, preserving cascade semantics.

## Progress

- [x] Share the import cache across external and embedded stylesheet expansion.
- [x] Add a consolidated navigation integration test for two linked stylesheets plus one embedded style importing the same URL.
- [x] Assert the shared resource is fetched once and the final embedded declaration wins.
- [ ] Run focused/full Go tests, race, and vet.
- [ ] Inspect exact-head cross-platform CI; fix any demonstrated failures.

## Verification

- Production change: `ea56e8c9e2d288996bb03f022a60c04a9a4be10a`.
- Regression test: `1863f8f1bd46ea3cec36e3f4657e96b42d1871f3`.
- No local Go test execution is claimed; exact-head CI is pending.
