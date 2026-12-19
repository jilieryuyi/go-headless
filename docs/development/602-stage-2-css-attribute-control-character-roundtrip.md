# Stage 602 — Attribute control-character round-trips

## Goal
Verify CSS escapes for control code points in attribute names and values round-trip safely, while raw forbidden controls are rejected.

## Scope
- Escaped tab, form-feed, and other control code points.
- Attribute names and quoted attribute values.
- Raw newline/control characters inside quoted strings.
- Keep tests in root `css_test.go`; production changes require a demonstrated control-character regression.

## Progress
- [x] Reviewed CSS escape parsing and identifier/string decoding for control code points.
- [x] Archived this plan before implementation.
- [ ] Add and validate control-character round-trip cases.
- [ ] Fix serialization only if a demonstrated regression exists.
- [ ] Record focused/full Go, vet, and exact-head Go/CSS Fuzz CI results. CI failures or queue delays do not block Stage 603.

## Acceptance
- Escaped control code points decode to the expected values.
- Raw forbidden control characters remain invalid.
- Matching and specificity remain stable after serialization.

## Status
PLANNED; IMPLEMENTATION IN PROGRESS.
