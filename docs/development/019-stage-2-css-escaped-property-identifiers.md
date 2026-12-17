# Stage 2 — CSS escaped property identifiers

## Scope

Decode CSS escapes in declaration property names before validating and normalizing them.

## Implementation

- Added `decodeCSSIdentifier` for escaped code points and hexadecimal escapes of one to six digits.
- Consume one optional whitespace terminator after a hexadecimal escape, including CRLF as one terminator.
- Reject trailing backslashes, escaped newlines, and invalid UTF-8.
- Normalize decoded property names to lowercase before storing declarations.
- Validate the decoded name, so escapes cannot bypass the supported property-name character rules.
- Declaration scanning already skips escaped delimiters; tests ensure escaped colons do not become declaration separators.
- This increment covers declaration property names only; it is not a complete CSS tokenizer or escaped selector implementation.

## Tests and organization

- Added escaped ordinary and custom property-name cases in `css_test.go`.
- Added invalid escape and decoded invalid-character cases.
- Added an escaped-colon boundary regression test.
- All CSS tests remain in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/019-stage-2-css-escaped-property-identifiers.md`

## Verification

- Implementation commit: `f324542`.
- Regression tests and corrected single-backslash fixtures: `718f2f0`, `0a4c306`.
- CI run #76 caught invalid multi-character rune literals in the initial escape decoder. These were corrected in `f75e0f4` and `d23bb7c`.
- CI run #83 also caught an older comment-normalization fixture that incorrectly expected an identifier to concatenate across a comment; the fixture now places the comment at a valid property/colon boundary in `f7baa71`.
- The fresh CI run for `f7baa71` is required before this increment is marked verified.
- No passing test or vet result is claimed.

## Next step

Review escaped values and escaped delimiter boundaries, then run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Linux, macOS, and Windows CI.
