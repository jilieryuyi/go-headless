# Stage 073 — CSS :empty pseudo-class edge semantics

## Goal

Lock down the content-node distinctions used by the existing `:empty` matcher.

## Implementation

Added `TestCSSEmptyPseudoClassIgnoresCommentsButNotText` to `css_test.go`. The regression fixture distinguishes four cases: comment-only content must match `:empty`; whitespace text, ordinary text, and child elements must not match.

No matcher behavior change was necessary: the current implementation already ignores comment nodes and treats non-empty text nodes as content. This stage makes that behavior explicit and resistant to regressions.

## Test organization

The test remains alongside all other CSS selector tests in `css_test.go`.

## Verification

Acceptance requires exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. This is a focused semantic regression test, not a claim of full Selectors conformance.
