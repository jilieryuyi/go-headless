# Stage 058 — CSS unquoted attribute selector values

## Goal

Support the unquoted identifier form of CSS attribute selectors while retaining quoted strings, CSS escape decoding, and optional value comparison flags.

## Implementation

- Extend attribute-selector parsing to accept unquoted identifier values.
- Decode unquoted values with the existing CSS identifier decoder, including hexadecimal escapes and optional whitespace terminators.
- Apply the same optional ASCII-insensitive (`i`) and sensitive (`s`) flags used by quoted values.
- Reject empty values, malformed identifiers, embedded unescaped whitespace, quote fragments, and invalid flags.
- Keep all selector regression tests together in `css_test.go`.

## Regression coverage

- Added plain unquoted values, hexadecimal escaped values, and both comparison flags.
- Added compound-selector coverage.
- Added malformed unquoted values and invalid flag cases.

## Verification

- Exact-head CI has not yet completed. Do not mark this stage accepted until `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` pass on Ubuntu, macOS, and Windows.
- Stage 057 run [50196993907](https://github.com/jilieryuyi/go-headless/actions/runs/50196993907): Ubuntu and Windows passed; macOS is still queued at the time of this record.

## Follow-up

- Continue attribute-selector syntax and malformed-selector boundary coverage after exact-head CI.
