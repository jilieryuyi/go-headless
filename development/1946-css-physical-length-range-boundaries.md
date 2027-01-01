# Stage 1946 — CSS physical-length range comparison boundaries

**Date:** 2026-12-23  
**Status:** Implemented; awaiting local validation  
**Branch:** `main`

## Scope

Strengthen regression coverage for CSS Media Queries Level 4 length range comparisons at exact physical-unit boundaries. This stage is test-only: the existing conversion and comparison implementation is not changed without evidence of a production defect.

## Coverage

The existing `TestCSSViewportRangeLengthEquivalentUnitEquality` table in `page_pipeline_test.go` now covers:

- Strict greater-than and inclusive greater-than at the same physical length boundary.
- Strict less-than and inclusive less-than at an equivalent point-unit boundary.
- Reversed operand order for strict and inclusive comparisons.
- Negative physical-length lower and upper bounds.

The cases use equivalent values (25.4mm = 96 CSS px; 72pt = 96 CSS px) so the assertions isolate operator boundary behavior rather than unit-conversion differences.

## Files

- `page_pipeline_test.go` — extended the existing grouped test table; no new test file.
- `docs/roadmap.md` — recorded Stage 1946 and pending validation.
- `docs/development/000-development-plan.md` — recorded stage progress.

## Validation

No Go tests were run during remote editing. Await the user's local result.

```powershell
git pull --ff-only origin main
go test . -run '^TestCSSViewportRangeLengthEquivalentUnitEquality$' -count=1 -v -timeout 180s
go test ./... -count=1 -v -timeout 300s
```

CI results are intentionally ignored.
