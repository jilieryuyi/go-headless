# Stage 074 — CSS specificity tuple comparison

## Goal

Make cascade specificity comparisons follow the CSS lexicographic component model rather than a decimal-weight approximation.

## Implementation

Replaced integer weights (ID = 100, class/pseudo-class/attribute = 10, type = 1) with a `cssSpecificity` tuple containing inline, ID, class, and type components. Comparisons are lexicographic, so an arbitrary number of lower-priority components cannot outweigh a higher-priority component.

Functional pseudo-class aggregation remains aligned with the existing supported behavior: `:not()` and `:is()` use the maximum argument specificity, `:has()` uses the maximum relative-selector specificity excluding its synthetic anchor, and `:where()` contributes zero. Inline style declarations use the dedicated inline component.

## Regression coverage

Added tests proving one ID outranks ten classes and inline style declarations outrank a long chain of pseudo-classes. All CSS tests remain in `css_test.go`.

## Verification

Acceptance requires exact-head `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on Ubuntu, macOS, and Windows. CI has not yet run for this commit.
