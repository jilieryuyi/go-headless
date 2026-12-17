# Stage 2 — CSS malformed declaration recovery

## Scope

Add bounded recovery points so malformed component values do not unnecessarily hide later valid declarations.

## Implementation

- When a semicolon appears inside an unclosed parenthesis, bracket, or brace sequence, detect whether the following text begins with a plausible CSS property name and colon; if so, recover at that semicolon.
- Treat an unescaped newline inside a quoted declaration value as an invalid CSS string boundary and resume parsing after the newline.
- Keep ordinary nested semicolons protected when the following text does not look like a declaration.
- This is a recovery heuristic for the current subset, not a complete CSS Syntax tokenizer.

## Tests and file organization

- Added regression coverage in the existing `css_test.go`.
- Verify later `width` and `height` declarations survive an unclosed function.
- Verify later `color` and `width` declarations survive an unterminated string ending at an unescaped newline.
- No separate CSS test file was introduced.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/017-stage-2-css-error-recovery.md`

## Verification

- Code and tests are committed on `main`.
- The first CI run exposed an incorrectly escaped newline rune literal in the recovery scanner; this was corrected in commit `3a59a7d`.
- The corrected commit triggered GitHub Actions run #65; it was queued at the time this record was updated.
- No passing test/vet result is claimed until run #65 completes.

## Next step

Continue with malformed comment handling and escaped token boundaries. Keep all CSS tests in `css_test.go`; run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` through the repository CI matrix.
