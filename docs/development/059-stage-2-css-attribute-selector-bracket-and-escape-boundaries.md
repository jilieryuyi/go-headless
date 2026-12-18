# Stage 059 — CSS attribute selector bracket and escape boundaries

## Goal

Make attribute-selector scanning respect quoted CSS strings and escapes so that a closing bracket inside a quoted value does not prematurely terminate the selector.

## Implementation

- Added a bracket scanner that skips escaped characters and ignores closing brackets inside quoted strings.
- Use the scanner both when normalizing compound selectors and when matching attribute selectors.
- Skip CSS escapes while searching for attribute-selector operators.
- Permit square brackets as ordinary content in quoted attribute values.
- Preserve escaped closing brackets and ignore bracket-like characters while scanning quoted values.

## Regression coverage

- Quoted values containing a closing bracket and bracket pairs.
- Escaped closing bracket inside a quoted string.
- Unterminated quoted values and malformed trailing selector input.
- All CSS selector tests remain together in `css_test.go`.

## Verification

- Exact-head GitHub Actions validation is pending. Do not mark the stage accepted until `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` pass on Ubuntu, macOS, and Windows.
- Stage 058 run [50197323199](https://github.com/jilieryuyi/go-headless/actions/runs/50197323199) exposed an outdated legacy test that still expected unquoted values to be unsupported. The legacy test was updated to assert the newly supported `[data-kind=primary]` form; a fresh CI run is required.

## Follow-up

- Review selector-list parsing and compound-selector boundaries after CI completes.
