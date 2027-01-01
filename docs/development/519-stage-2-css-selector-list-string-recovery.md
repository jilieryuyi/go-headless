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
IMPLEMENTED; VALIDATION PENDING.

- [x] Added escaped-quote comma-boundary coverage for attribute strings.
- [x] Added selector-list cases with comments immediately before and after real commas.
- [x] Verified forgiving parsing retains the valid `#valid` branch after malformed branches.
- [x] Verified unforgiving parsing rejects both a trailing empty branch and a malformed branch.
- [x] No production-code change was justified by these regression cases.
- [x] Triggered exact test commit `dbf7644a2be9c683fa49f30fd335675aa37da3d4`: Go [50441071052](https://github.com/jilieryuyi/go-headless/actions/runs/50441071052), CSS Fuzz [50441071028](https://github.com/jilieryuyi/go-headless/actions/runs/50441071028); both queued at last check.
