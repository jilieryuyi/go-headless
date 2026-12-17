# Stage 2 — CSS selector sentinel collision hardening

## Scope

Make the internal representation used for escaped selector punctuation reversible even when an actual DOM identifier contains the private-use sentinel rune.

## Implementation

- Escape literal sentinel runes before encoding escaped `#` and `.` characters.
- Decode marker pairs without converting an unescaped literal sentinel into punctuation.
- Preserve existing escaped punctuation matching for ID and class selectors.

## Tests and organization

- Added a regression test for literal sentinel characters in ID and class values.
- Retained escaped hash/dot matching coverage in the same CSS module test file, `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/025-stage-2-css-selector-sentinel-collision.md`

## Verification

The change was committed directly to `main`. GitHub Actions status must be checked for the exact test commit before claiming tests or vet passed. No local Go execution is claimed.

## Limitations

This is a narrow correctness fix for the currently supported tag, ID, and class selector subset. It does not add attribute selectors, pseudo selectors, namespaces, or full Selectors compatibility.
