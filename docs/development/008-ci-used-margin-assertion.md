# CI regression: assert the used right margin

## Context

After correcting the root-child index, Linux CI reached the remaining layout tests and failed `TestBoxModelShorthandsAndSizing`. The test expected the authored right margin (2px), but the fixture also specifies a fixed 200px border-box width inside an 800px containing block with fixed left and right margins. Under the implemented CSS 2.1 LTR over-constraint rule, the used right margin absorbs the remaining inline space and is 596px.

## Change

- Updated the assertion to validate the used margins: top 1px, right 596px, bottom 3px, left 4px.
- Documented why the computed right margin differs from the authored shorthand value.
- No production layout code changed.

## Verification

- Linux CI for the parent commit failed only at this assertion after the root-child indexing fix.
- A fresh cross-platform CI run is required; this record does not claim that it has passed.
