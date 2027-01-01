# Stage 1863 — Nested Media Queries Level 4 unary-not composition

## Goal

Strengthen regression coverage for recursively nested Media Queries Level 4 unary `not` conditions without broadening the supported grammar or changing production behavior.

## Audit

Stage 1862 made unary `not` keyword recognition case-insensitive across nested-condition validation, availability checks, and evaluation. The existing test tables covered several nested negations and boolean groups, but did not isolate recursive double-negation truth tables and their interaction with a query-level `not` modifier.

## Coverage

Extended the existing root `page_pipeline_test.go` with `TestCSSViewportNestedUnaryNotComposition`. It covers:

- Double negation of true and false viewport feature results.
- Nested negation within a conjunction.
- Negation of a nested disjunction.
- A query-level `not` modifier applied to a nested unary condition.
- Mixed-case nested operators.
- Unknown features remaining invalid under double negation and conjunction, rather than becoming true through inversion.

No production code changed. No new test file was created.

## Progress

- [x] Source audit.
- [x] Grouped regression cases added.
- [x] Plan and roadmap updated.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

```powershell
go test . -run '^TestCSSViewportNestedUnaryNotComposition$' -count=50 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

Do not mark validation complete until the user supplies local test results.
