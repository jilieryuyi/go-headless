# Stage 519 — Selector-list separators, escaped strings, and recovery

## Goal
Verify that commas and malformed branches are handled correctly when quoted strings contain escaped quotes or delimiter-like text, and when comments occur adjacent to selector-list separators.

## Scope
- Ensure commas inside quoted attribute values remain part of that value, including after an escaped quote.
- Ensure comments surrounding real selector-list commas do not swallow or synthesize branches.
- Verify forgiving selector lists discard malformed branches but retain later valid branches.
- Verify unforgiving selector lists reject empty or malformed branches.
- Keep all CSS regression tests in root css_test.go.
- Change css.go only if a regression demonstrates a real defect.

## Status
PLANNED.

- [ ] Add escaped-quote comma-boundary tests.
- [ ] Add selector-list comment/separator tests.
- [ ] Add forgiving and unforgiving recovery assertions.
- [ ] Record CI outcomes for the exact test commit.
