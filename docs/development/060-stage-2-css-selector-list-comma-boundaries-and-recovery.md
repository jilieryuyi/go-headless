# Stage 060 — CSS selector-list comma boundaries and recovery

## Goal

Ensure commas that occur inside attribute-selector strings or CSS escapes do not split a selector list, and that an invalid alternative does not prevent valid alternatives from matching.

## Regression coverage

Added `TestCSSSelectorListQuotedAndEscapedCommas` to `css_test.go`:

- A quoted attribute value containing a literal comma.
- A quoted attribute value containing an escaped comma.
- A selector list with a valid non-matching branch and a matching branch.
- A selector list with a valid branch and an unsupported pseudo-selector branch, ensuring the valid branch remains usable.

## Verification

Exact-head GitHub Actions tests and vet are pending on Ubuntu, macOS, and Windows. Stage 059 also remains pending until its macOS job completes.

## Follow-up

Inspect selector-list comment handling and malformed-list recovery after the cross-platform run.
