# Stage 076 — CSS rules across style elements

## Goal

Ensure embedded style sheets participate in the cascade in document order while preserving specificity and importance precedence.

## Inspection

`collectCSSRules` walks the parsed document tree in document order and appends each style element's parsed rules with a monotonically increasing order base. Invalid rules are skipped by the parser without preventing subsequent valid rules from being collected.

## Regression coverage

Added tests in the existing root `css_test.go` for:
- Equal-specificity declarations across three style elements: the last valid declaration wins.
- An invalid rule in an intermediate style element does not block a later valid rule.
- A later style element with lower specificity does not override an earlier higher-specificity selector.

No production change was required; the current collection and cascade ordering already satisfy these cases.

## Verification

Acceptance requires exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. CI has not yet run for this commit.
