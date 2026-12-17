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

- The first CI run for the initial test commit exposed a regression: encoding `#` and `.` as marker-plus-literal punctuation still collided with the selector matcher's structural delimiters.
- Corrected the representation to use distinct private-use marker pairs for hash and dot, while doubling literal marker runes.
- The corrective implementation is committed on `main` as `f6cc76b`.
- GitHub Actions run `50089815556` for implementation commit `f6cc76b`: Ubuntu `CGO_ENABLED=0 go test ./...` passed; Ubuntu vet was still running at the latest check; Windows was setting up Go and macOS remained queued.
- Cross-platform CI is therefore still in progress; do not mark the stage fully verified yet.
- No local Go execution is claimed.

## Limitations

This is a narrow correctness fix for the currently supported tag, ID, and class selector subset. It does not add attribute selectors, pseudo selectors, namespaces, or full Selectors compatibility.
