# Stage 1486 — CSS whitespace classification in layout

## Scope

Align layout text-node boundary detection with CSS whitespace rather than Go's broader Unicode whitespace definition.

## Finding

The layout pipeline used `strings.TrimSpace` to decide whether text nodes were ignorable whitespace. That function recognizes Unicode whitespace including NO-BREAK SPACE (U+00A0), while CSS whitespace is limited to TAB, LF, FF, CR, and SPACE. Treating NBSP as ignorable could incorrectly allow block-margin adjacency and empty-subtree classification through visible inline content.

## Changes

- [x] Add `isLayoutWhitespaceText`, using the five CSS whitespace characters only.
- [x] Apply the helper to block-flow inline-boundary detection, first/last in-flow block-child discovery, atomic inline emptiness, and empty-block subtree detection.
- [x] Add table-driven tests for empty text, CSS whitespace, NBSP, EM SPACE, and mixed whitespace/NBSP to the existing `layout_test.go`.
- [x] Keep tests colocated; no new test file.

## Validation

- Source changes and regression coverage were reviewed for all five former `strings.TrimSpace(child.Data)` call sites.
- Follow-up: corrected the CSS whitespace fixture to construct actual TAB/LF/FF/CR bytes explicitly; the prior fixture accidentally supplied literal backslash sequences, causing the reported `css_spaces` failure.
- Added NBSP first/last edge regression cases through `display: contents` in the existing inline-edge table.
- Local Go test execution was not available in this GitHub-only editing session. No test pass is claimed.
- CI results are ignored as explicitly requested; they were not consulted for this stage.

## Status

Implementation and corrected test coverage committed. Runtime validation remains pending; the reported fixture failure has been addressed in commit `b197a94`.
