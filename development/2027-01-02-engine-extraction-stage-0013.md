# Engine extraction stage 0013 — horizontal glyph metrics

Date: 2027-01-02

## Changes

- Moved hhea/hmtx glyph metric decoding into `font.GlyphHorizontalMetrics`.
- Kept SFNT table ownership, glyph index prevalidation, loca validation, and composite `USE_MY_METRICS` resolution in the root adapter.
- Added focused tests to the existing `font/engine_test.go`; no new test file.
- Updated the extraction plan and explicitly documented why the remaining root adapter cannot yet be deleted.

## Validation

Run package tests and root font integration tests after gofmt. CI is ignored.
