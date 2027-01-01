# CSS unicode-range last-resort fallback

Date: 2027-01-01

Status: IMPLEMENTED; the focused local regression suite passed against commit `7274ae0932536c0a71129d7c074615506419848c`. Follow-up hardening isolates each excluded grapheme and avoids cmap/GSUB/GPOS processing for ineligible text; this hardening awaits the next focused local test result.

## Finding

When every registered SFNT face excludes a grapheme through its CSS `unicode-range`, the eligible-face list is empty. The font-set shaper previously returned an error, aborting the text run and screenshot, even though the renderer already supports a last-resort `.notdef` glyph.

## Delivery

- Preserve unicode-range filtering for normal face selection.
- If at least one face is eligible but none contains the glyph, use the final eligible face's `.notdef` glyph as before.
- If no face is eligible, use the final configured SFNT face only as the last-resort `.notdef` source, and force a glyph ID 0 cluster with that face's actual `.notdef` horizontal advance.
- Keep each excluded grapheme isolated as one source cluster; obtain metrics using an empty shaping pass so cmap, GSUB, and GPOS cannot substitute or reposition its last-resort glyph.
- Keep the regression in the existing `font_test.go`; do not add a test file.

## Acceptance

The excluded grapheme no longer aborts shaping or screenshot painting. Each excluded grapheme produces a deterministic glyph-zero cluster from the final configured face. Normal CSS unicode-range eligibility and fallback ordering remain unchanged.

## Validation

The user's root `debug.log` first recorded a duplicate `SFNTFontSet.RasterizeText` declaration for commit `9e81a2e7ddb39e292aef8dc34bd06fbf235c6ee0`; that compile failure was fixed in `afe3e75845c08d910ae46bea262c5c9d0deddcb4`. The next log, after pulling that commit, showed the all-ranges-excluded regression still emitted the fallback face's normal cmap glyph (ID 74). The subsequent log confirmed all three focused tests passed against `7274ae0932536c0a71129d7c074615506419848c`. The later grapheme-isolation hardening is committed as `d3590cdd7f97829273f7b9ab2385c363d66801e6`, with a further correction to use an empty shaping pass committed as `e4ba49aa7593ba5e68e153fca29eaef0d3b9f4bc`; both await local focused validation. CI results are ignored.

## Next focused commands

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)$' -count=1 -v -timeout=180s
```


## Validation update — grapheme-isolated last-resort handling (2027-01-01)

- [x] Read the latest root `debug.log` (blob `812f4ef693924754b683c7c9da5ea9b093f7fd10`); it pulled source commit `bd7aad3c8b0c51a9950dd0833abf45002f83824c` before running tests.
- [x] Confirm the full local `go test ./... -timeout=300s` run passed at that source revision. This includes the last-resort unicode-range regressions already present in the package.
- [x] Confirm the focused CSS descriptor / SFNT stretch and weight regression command also passed.
- [x] Ignore CI results; the evidence above is from the user's local test log.
- [ ] Run the explicit last-resort/unicode-range focused command below on the latest source revision for named-test evidence.

**Status:** Full-suite local validation passed against `bd7aad3`; the explicit focused last-resort test command remains pending.

```bash
go test -p 1 . -run '^(TestSFNTFontSetUsesLastResortWhenUnicodeRangesExcludeEveryFace|TestSFNTFontSetHonorsCSSUnicodeRange|TestSFNTFontSetRasterizeTextRendersLastResortNotdef)$' -count=1 -v -timeout=180s
```
