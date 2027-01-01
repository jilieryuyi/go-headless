# Stage 057 — CSS attribute selector escaped string values

## Goal

Make quoted CSS attribute-selector values compare using decoded CSS string contents rather than their raw source spelling. Preserve the bounded selector subset and recover safely from malformed escapes.

## Implementation

- Added a CSS string-content decoder for ordinary escapes and hexadecimal escapes (up to six digits).
- Consume the optional whitespace terminator after hexadecimal escapes.
- Replace null, surrogate, and out-of-range escaped scalar values with U+FFFD.
- Consume escaped LF, CR, CRLF, and form-feed line continuations without adding a character.
- Decode expected values immediately before attribute matching; preserve the original quoted source while normalizing selectors so escaped backslashes remain reversible.

## Regression coverage

- Added cases for escaped whitespace, hexadecimal Unicode escapes, escaped quotes, and escaped newline continuation.
- Added a malformed trailing-escape negative case.
- Kept all CSS selector tests in `css_test.go`.

## Verification

- Exact-head CI has not yet been run for this stage. Do not treat the stage as accepted until `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` pass on Ubuntu, macOS, and Windows.
- Stage 056 remains pending its macOS job in Actions run [50196501313](https://github.com/jilieryuyi/go-headless/actions/runs/50196501313); Ubuntu and Windows test/vet passed for that earlier exact head.

## Follow-up

- Continue with selector boundary and malformed-input regression review after CI results are available.
