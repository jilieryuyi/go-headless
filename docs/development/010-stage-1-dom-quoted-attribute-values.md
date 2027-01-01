# Stage 1 DOM selectors: quoted attribute values

## Scope

Harden the attribute selector parser introduced in stage 009. Quoted exact values may contain characters such as `]` and `=` without being mistaken for selector delimiters. Malformed quotes, duplicate unquoted equality delimiters, empty unquoted values, and unsupported escapes remain rejected.

## Implementation

- Split attribute-selector parsing into a dedicated bounded parser.
- Track single- and double-quoted values while locating the equality delimiter.
- Keep attribute presence and exact-value matching semantics unchanged.
- Preserve the limited selector contract; no operators, escapes, selector lists, or combinators are added.
- Tests remain in `document_test.go`, beside `document.go`.

## Tests

Added cases for closing brackets and equality signs inside quoted values, plus malformed quote and repeated unquoted-equality rejection.

## Verification

- Focused test cases added.
- The preceding selector implementation passed Linux and Windows `go test ./...` and `go vet ./...`.
- This parser-hardening commit requires a fresh CI run; macOS for the preceding commit was still queued at the time of this record.
