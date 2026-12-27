## Stage 119 — Add direct coverage for shared ItemVariationStore extent calculation (2026-12-28)

- [x] Add a focused test for the shared extent helper using the existing ItemVariationStore fixture builder.
- [x] Verify that the returned extent includes the complete region and delta-data payload but excludes unrelated trailing table bytes.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Commit the regression directly to `main` (`11ebda69`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** IN PROGRESS — direct shared-helper coverage is committed; full local test validation is pending. CI is ignored.

**Acceptance:** The shared extent helper reports the exact end of the validated ItemVariationStore regardless of trailing sibling bytes; existing HVAR/VVAR/MVAR consumers and malformed-store handling remain unchanged; full local tests pass. CI is ignored.

## Stage 118 — Place shared ItemVariationStore extent logic in the variation module (2026-12-28)

- [x] Move `itemVariationStoreEncodedLength` from the HVAR-specific source file into `font_variations.go`, where HVAR, VVAR, and MVAR can share the utility.
- [x] Clarify that the helper computes the encoded extent of a validated ItemVariationStore rather than an HVAR-specific structure.
- [x] Preserve all existing HVAR, VVAR, and MVAR extent checks and error behavior; no new test file.
- [x] Commit the source relocation directly to `main` (`960f0474`, `81933f25`, `5e4087ab`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user confirmed all tests passed on 2026-12-28.

**Status:** COMPLETED AND LOCALLY VALIDATED — the shared ItemVariationStore extent helper now resides in `font_variations.go` and remains used by HVAR, VVAR, and MVAR. The user confirmed the complete local suite passed after relocation. CI is ignored.

**Acceptance:** HVAR, VVAR, and MVAR continue using one shared ItemVariationStore extent helper; encoded extent and malformed-table behavior remain unchanged; the user's full local suite passes. CI is ignored.

## Stage 117 — Unify HVAR and VVAR storage-range validation (2026-12-28)

- [x] Replace duplicated HVAR/VVAR storage-range types and overlap loops with one shared validator in `font_variations.go`.
- [x] Preserve table-specific diagnostics while enforcing identical map-to-map aliases as the only permitted overlap.
- [x] Consolidate HVAR/VVAR validator unit cases in the existing `font_test.go`; retain parser-level regressions for partially overlapping VVAR maps.
- [x] Commit implementation and tests directly to `main` (`1079a17f`, `56c05f0f`, `a2c475d2`, `1fc650e6`, `cde02a74`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user confirmed all tests passed on 2026-12-28.

**Status:** COMPLETED AND LOCALLY VALIDATED — HVAR and VVAR share one storage-range validator; exact map-to-map aliases are the only permitted overlaps. The user confirmed the complete local test suite passed after the refactor. CI is ignored.

**Acceptance:** HVAR and VVAR use the same pairwise overlap policy; exact aliases are accepted only between map slots; table-specific error messages remain identifiable; parser behavior and existing metric APIs remain unchanged; full local tests pass. CI is ignored.

## Stage 116 — Restrict exact HVAR storage aliasing to metric maps (2026-12-28)

- [x] Replace adjacent-range sorting with pairwise overlap validation for the HVAR header, ItemVariationStore, and three DeltaSetIndexMap slots.
- [x] Permit exact shared storage only between map slots; reject exact cross-structure aliases, partial map overlaps, and nested overlaps.
- [x] Add focused range-validation regressions to the existing `font_test.go`; no new test file.
- [x] Commit implementation and regression coverage directly to `main` (`241a2015`, `96d83a26`, `5f283a91`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user confirmed all tests passed on 2026-12-28.

**Status:** COMPLETED AND LOCALLY VALIDATED — HVAR permits exact aliases only between map slots and rejects all other overlapping structure pairs. The user confirmed the complete local test suite passed after this implementation. CI is ignored.

**Acceptance:** Exact aliases are accepted only for HVAR map-to-map sharing; every other overlapping pair is rejected; existing HVAR implicit/explicit mapping and metric behavior remains unchanged; the full user-local test suite passes. CI is ignored.

## Stage 115 — Restrict exact VVAR storage aliasing to metric maps (2026-12-28)

- [x] Distinguish VVAR header, ItemVariationStore, and DeltaSetIndexMap storage ranges during overlap validation.
- [x] Permit exact range sharing only between DeltaSetIndexMap slots; reject any map/store or map/header alias, even if the byte ranges are identical.
- [x] Add focused regression coverage in the existing `font_test.go`; do not add a new test file.
- [x] Commit implementation and tests directly to `main` (`e665e65d`, `ff21d398`, `e8d86c8a`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user confirmed the complete local suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the parser tags header, ItemVariationStore, and DeltaSetIndexMap storage ranges and permits exact aliases only between map slots; all other overlaps, including exact cross-structure aliases and partial map overlaps, are rejected. Regression coverage remains in the existing `font_test.go`. The user confirmed `go test ./... -json -timeout=300s` passed on 2026-12-28, validating the final main-branch state. CI is ignored.

**Acceptance:** Only identical map-to-map storage ranges are shareable; all cross-structure overlap is rejected; the user's full local suite passes. CI is ignored.

## Stage 114 — Reject partial overlap between VVAR map storage ranges (2026-12-28)

- [x] Add a negative regression with two individually valid DeltaSetIndexMaps whose encoded byte ranges partially overlap.
- [x] Ensure the parser reports the VVAR storage-overlap error rather than accepting ambiguous shared bytes.
- [x] Keep coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`1abf7cf7`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — partially overlapping map ranges are rejected while exact shared map storage remains accepted; the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Exact identical map ranges remain valid, partially overlapping map ranges are rejected, and the user's full local suite passes. CI is ignored.

## Stage 113 — Preserve shared VVAR DeltaSetIndexMap storage (2026-12-28)

- [x] Add a positive parser regression where all four VVAR metric-map offsets reference the same encoded DeltaSetIndexMap bytes.
- [x] Verify parsing retains all four logical map slots and their entries when the encoded storage range is exactly shared.
- [x] Keep coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`59cf2768`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — all four VVAR map slots can share one exact encoded range; the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** VVAR permits multiple metric-map offsets to reuse one identical encoded map range without treating it as an illegal partial overlap; all map slots remain available; the user's full local suite passes. CI is ignored.

## Stage 112 — Harden VVAR header and variation-axis validation coverage (2026-12-28)

- [x] Extend the existing VVAR parser regression with truncated-header lengths from the empty input through a one-byte-short 24-byte header.
- [x] Verify that ItemVariationStore axis counts below and above the font's fvar axis count are rejected with an axis-count diagnostic.
- [x] Keep the cases in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`94529c01`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — truncated headers and both directions of fvar/ItemVariationStore axis-count mismatch are covered; the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** All truncated VVAR headers are rejected before offset reads, mismatched ItemVariationStore/fvar axis counts are rejected explicitly, and the user's full local suite passes. CI is ignored.

## Stage 111 — Validate every VVAR delta-map reference slot (2026-12-28)

- [x] Extend the existing VVAR malformed-table regression to exercise invalid outer and inner delta-set references in all four VVAR map slots: advance height, top side bearing, bottom side bearing, and vertical origin.
- [x] Retain the existing format/version/offset validation cases and ensure each invalid reference is rejected during parsing.
- [x] Keep coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`2dadbcab`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — all four VVAR map slots reject nonexistent outer/inner references; the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Every VVAR DeltaSetIndexMap slot rejects references to nonexistent outer or inner ItemVariationData sets; valid maps remain accepted; the user's full local suite passes. CI is ignored.

## Stage 110 — Enforce VVAR top side bearing int16 result boundaries (2026-12-28)

- [x] Extend the existing `font_test.go` coverage for the public VVAR top-side-bearing API with exact upper/lower int16 boundary cases.
- [x] Add adjacent out-of-range cases on both sides and assert that the API returns an error instead of exposing an invalid design-unit metric.
- [x] Keep all cases in the existing VVAR metric test module; no new test file and no production-code change.
- [x] Commit directly to `main` (`80cbe55a`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — exact signed-16-bit boundaries are accepted and adjacent out-of-range values are rejected. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Results exactly at -32768 and 32767 remain valid; results immediately outside that range are rejected; the user's full local suite passes. CI is ignored.

## Stage 109 — Expose VVAR top side bearing variations (2026-12-28)

- [x] Add `GlyphVerticalTopSideBearingWithVariations` to expose the VVAR TopSideBearing DeltaSetIndexMap (map slot 1) as a focused public metric API.
- [x] Preserve static `vmtx` behavior when VVAR or its optional top-side-bearing map is absent; do not invent implicit mapping for a NULL optional map.
- [x] Preserve fractional ItemVariationStore deltas and reject non-finite or out-of-int16-range adjusted bearings.
- [x] Add static, NULL-map, explicit-map, and fractional-delta regressions in the existing `font_test.go`; no new test file or dependency.
- [x] User reported `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — public VVAR top-side-bearing access and its four regression cases are committed directly to `main`. Commits: `e1f888ca`, `7f1df817`. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Callers can retrieve a VVAR-adjusted top side bearing without losing fractional deltas; absent optional maps preserve the static metric; malformed or out-of-range results are rejected; the user's full local suite passes. CI is ignored.

## Stage 108 — Cover empty ItemVariationData dimensions

- [x] Add a zero-region/zero-column fixture with multiple empty delta rows and verify they decode as empty rows.
- [x] Evaluate an empty delta row and verify it contributes exactly zero without requiring variation coordinates.
- [x] Add a zero-row fixture with a valid region index and verify the parser preserves the empty row set while evaluation rejects a nonexistent inner index.
- [x] Keep all coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`8f7c299f`, `0ac03fe6`, `618af2ff`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — zero-column and zero-row ItemVariationData decoding/evaluation regressions are committed, and the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Zero-column and zero-row subtables are decoded without phantom values or panics, and empty rows evaluate to zero while nonexistent inner indices remain errors. The user's full local suite passes. CI is ignored.

## Stage 107 — Cover mixed-width ItemVariationData delta decoding

- [x] Add regression coverage for ordinary ItemVariationData rows using signed `int16` followed by signed `int8` deltas.
- [x] Add regression coverage for `LONG_WORDS` rows using signed `int32` followed by signed `int16` deltas, including values outside the 16-bit range.
- [x] Verify decoded deltas retain their signed values and region-column order.
- [x] Keep both cases in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`6deb8bd4`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — ordinary and `LONG_WORDS` mixed-width signed delta decoding is covered, and the user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Both ItemVariationData row encodings decode signed values at each width without changing region order, and the user's full local suite passes. CI is ignored.

## Stage 106 — DOM mutation observer delivery under active Runtime callbacks

- [x] Reproduce the reported `TestPageOnChangeObservesDOMMutations` failure and confirm the corrected regression passes in the user's subsequent full-suite run.
- [x] Update the regression test to account for the documented deferred-delivery path when a Runtime-owner callback is active; use an atomic counter and bounded wait so the test remains race-safe and still requires both mutation notifications.
- [x] User local full-suite validation (`go test ./... -json -timeout=300s`) — user reported all tests passed on 2026-12-28.
- [x] Commit test adjustment directly to `main` (`6e1b1c85`).
- Status: COMPLETED AND LOCALLY VALIDATED — the test waits for deferred notifications using an atomic count and bounded deadline, and the user reported the complete suite passed on 2026-12-28. CI is ignored.
- Commit: `6e1b1c85` (test adjustment).

## Stage 105 — Repair complete head-table fixtures for TrueType loca tests (2026-12-28)

- [x] Trace both `invalid glyph location data` failures to the shared metrics fixture's intentionally truncated 20-byte `head` table, which is sufficient for font-wide metrics but not for `glyphData`.
- [x] Restore complete 54-byte `head` records in both affected tests and use explicit long-format `loca` records (`indexToLocFormat = 1`) with byte offsets, avoiding ambiguity in short-format offset encoding.
- [x] Keep unitsPerEm valid and leave production glyph-location validation unchanged.
- [x] Keep both fixes in the existing `font_test.go`; no new test file.
- [x] Commit directly to `main` (`a5860b0e`, `9b4efcaa`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — both TrueType fixtures use complete 54-byte head tables and explicit long-format loca arrays; production glyph-location validation remains unchanged. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** The static and variation-aware TrueType vertical-origin test and the optional-VVAR-map bottom-side-bearing test pass without weakening `head` or `loca` validation. The user's full local suite passes. CI is ignored.

---

## Stage 104 — Cover multi-byte DeltaSetIndexMap index packing (2026-12-28)

- [x] Extend the existing `TestParseDeltaSetIndexMapFormatsAndFallback` table with two-, three-, and four-byte packed entries.
- [x] Verify outer/inner index separation at 8-, 12-, and 16-bit inner-index widths, including nonzero outer indices.
- [x] Retain the existing out-of-range glyph assertion for each new encoding so the final map entry fallback is checked across entry widths.
- [x] Keep all coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`3c2aa5c4`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — DeltaSetIndexMap coverage now verifies two-, three-, and four-byte packed entries, outer/inner index widths, and final-entry fallback. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** DeltaSetIndexMap parsing preserves outer and inner indices for all supported packed entry widths, and out-of-range glyph IDs continue to use the final encoded entry. The user's full local suite passes. CI is ignored.

---

## Stage 103 — Correct vertical-origin regression fixtures for TrueType and VORG paths (2026-12-28)

- [x] Trace the initial malformed simple-glyph fixture and replace the ambiguous empty-contour record with a complete one-point contour, explicit instruction length, coordinate stream, and short-loca offset.
- [x] Trace the optional-VVAR-map failure to a test fixture that retained a zero-length `glyf` table while asserting the CFF/VORG default origin; remove the temporary TrueType outline tables after the bottom-side-bearing assertion so the origin check exercises the intended VORG path.
- [x] Preserve production validation and the distinction between TrueType glyf-derived origins and CFF VORG-derived origins.
- [x] Make variation-aware TrueType origin calculation fall back to the validated glyf header yMax when the varied outline has no enumerable contour points.
- [x] Reuse the original valid `head` table supplied by the shared VVAR fixture; remove the redundant test-local `head` replacement and remove only `glyf` and `loca`.
- [x] Keep both regressions in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported the complete local suite passed on 2026-12-28 after the VORG fixture was corrected to reuse the shared helper's valid `head` table. The variation-aware TrueType origin fallback and both vertical-origin regressions are covered. CI is ignored.

**Acceptance:** The TrueType fixture contains a structurally valid one-point simple-glyph record with yMax represented by its decoded point; the optional-map test exercises the VORG/CFF path after using and removing temporary outline data for its independent bottom-side-bearing check; the user's full local suite passes, including the TrueType variation-aware origin and VORG fallback regressions. CI is ignored.

---

## Stage 102 — Align parsed GVAR intermediate-region validation with scalar evaluation (2026-12-28)

- [x] Find the parser/evaluator validation mismatch: tuple headers rejected only intervals strictly crossing zero, while scalar evaluation also rejects a positive peak with a negative start or a negative peak with a positive end when the opposite endpoint equals zero.
- [x] Apply the same sign-consistency rule during parsed glyph tuple-header validation.
- [x] Add parser-level regressions for both invalid half-crossing cases and both legal zero-boundary cases.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Commit implementation and tests directly to `main` (`52b5761a`, `00260950`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — malformed intermediate regions are rejected as soon as glyph tuple headers are parsed, consistently with `evaluateGvarTupleScalar`; legal zero boundaries remain accepted. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Parser and scalar evaluator agree on all intermediate-region peak-sign constraints; invalid records fail during parsing rather than later outline evaluation, and legal zero boundaries remain supported. The user's full local suite passes. CI is ignored.

---

## Stage 101 — Preserve IUP interpolation precision for adjacent extreme integer coordinates (2026-12-28)

- [x] Identify precision loss caused by converting absolute extreme integer coordinates to `float64` before subtraction: adjacent values can collapse to the same floating-point number.
- [x] Compute nonnegative coordinate distances in the unsigned integer domain before converting those distances to `float64`, avoiding both signed overflow and loss of small differences near integer limits.
- [x] Add positive- and negative-limit adjacent-coordinate regressions to the existing `TestOpenTypeGvarIUPContourInterpolation` table.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Commit implementation and tests directly to `main` (`443a16d3`, `9d53adf4`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — IUP computes numerator and denominator from unsigned coordinate distances before conversion, avoiding both signed overflow and loss of adjacent-coordinate precision at the integer limits. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** IUP interpolation avoids signed overflow and retains representable adjacent-coordinate differences at both integer limits; existing interpolation and rounding behavior remains unchanged. The user's full local suite passes. CI is ignored.

---

## Stage 100 — Prevent integer overflow in GVAR IUP interpolation ratios (2026-12-28)

- [x] Identify and remove integer subtraction before conversion to floating point in the IUP interpolation ratio.
- [x] Compute numerator and denominator after converting each coordinate independently, preventing signed `int` overflow at extreme coordinate values.
- [x] Add a regression to the existing `TestOpenTypeGvarIUPContourInterpolation` using the platform's minimum and maximum `int` coordinates.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Commit implementation and test directly to `main` (`2d30d0ee`, `679d626c`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the original signed-integer-overflow fix and the min/max coordinate regression passed the user's full local suite. A separate follow-up (Stage 101) now addresses precision loss when adjacent extreme integers are converted to `float64`. CI is ignored.

**Acceptance:** IUP interpolation ratios remain finite and correct for all representable `int` coordinates without signed integer overflow; ordinary contour interpolation behavior remains unchanged. The user's full local suite passes. CI is ignored.

---

## Stage 99 — Enforce sign-consistent GVAR intermediate regions (2026-12-28)

- [x] Tighten intermediate-region validation so a positive peak cannot have a negative start coordinate and a negative peak cannot have a positive end coordinate.
- [x] Preserve legal zero boundaries: positive peaks may start at zero, and negative peaks may end at zero.
- [x] Add both invalid half-crossing cases and both legal zero-boundary controls to the existing `TestOpenTypeGvarTupleScalarEvaluation` table.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [x] Commit implementation and tests directly to `main` (`0e65fc25`, `92775de6`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — positive and negative nonzero peaks now enforce sign-consistent intermediate support bounds while preserving legal zero boundaries. Four focused cases cover invalid half-crossing regions and valid zero boundaries. The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Invalid GVAR intermediate regions cannot place a nonzero peak's support boundary on the opposite side of zero; valid regions with a zero start for positive peaks or zero end for negative peaks remain accepted; the full user-local suite passes. CI is ignored.

---

## Stage 98 — Cover multi-axis intermediate GVAR tuple scalar products (2026-12-28)

- [x] Extend the existing `TestOpenTypeGvarTupleScalarEvaluation` table with two-axis intermediate regions whose per-axis support intervals differ.
- [x] Verify that the tuple scalar is the product of the independently interpolated axis scalars.
- [x] Verify that either axis at its lower or upper intermediate boundary makes the complete tuple inactive.
- [x] Keep all coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — multi-axis intermediate tuple scalars multiply independent per-axis interpolation factors; boundary inactivity and asymmetric intervals are covered. The asymmetric fixture uses a strictly negative second-axis interval (`-0.75 → -0.25 → -0.125`) and coordinate `-0.1875`, yielding scalar product `0.25` (`a021f6a4`). The user reported the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** Multi-axis intermediate tuple scalars multiply each axis's independently evaluated support scalar; a zero scalar on any axis deactivates the tuple; malformed dimensions and coordinates continue to be rejected. The user's full local suite passes. CI is ignored.

---

## Stage 97 — Exercise accumulation of multiple parsed intermediate-region tuples on composite glyphs (2026-12-28)

- [x] Extend the existing composite GVAR fixture to encode two independent embedded-peak intermediate-region tuples for the same composite glyph.
- [x] Give the tuples distinct component pseudo-point X/Y deltas and distinct support regions so the regression exercises independent tuple scalar evaluation and accumulation.
- [x] Add coordinate cases for inactive support, one partially active tuple, overlapping partially active tuples, and the second tuple's peak.
- [x] Verify accumulated component placement through the public `GlyphOutlineAtVariation` API against independently varied child outlines.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — the latest full-suite report contains no Stage 97 failure; the sole remaining failure is isolated to Stage 98. CI is ignored.
- [x] Correct the synthetic composite glyph record: its tuple headers begin immediately after the four-byte glyph-variation header; place the serialized payload at the exact declared offset.

**Status:** COMPLETED AND LOCALLY VALIDATED — the latest user full-suite run reports only the Stage 98 asymmetric scalar test failure and no Stage 97 composite multi-tuple failures. The record fixture was corrected to append its two complete tuple headers and payloads sequentially (`f2bdc810`). CI is ignored.

**Acceptance:** Each tuple contributes only within its own support region, contributions add in the component pseudo-point domain with the expected rounding, and the resulting composite outline matches independently varied child outlines. The user's full local suite passes. CI is ignored.

---

## Stage 96 — Verify composite GVAR intermediate-region peak and boundary behavior (2026-12-28)

- [x] Extend the parsed composite intermediate-tuple regression to cover coordinates below the region, at both boundaries, at the peak, and above the region.
- [x] Assert zero component movement outside the active interval and at both endpoints.
- [x] Assert full component pseudo-point deltas at the peak and the expected half-deltas at an interior coordinate.
- [x] Keep all coverage in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main`.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — composite intermediate-region peak, interior interpolation, and inactive lower/upper boundaries are covered through the public composite-outline API. The user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** Parsed GVAR intermediate regions are inactive below/above the interval and at both endpoints, apply the full tuple at the peak, and apply the expected interpolated scalar inside the interval. The user's full local suite passes. CI is ignored.

---

## Stage 95 — Apply parsed intermediate-region GVAR tuples to composite outlines (2026-12-28)

- [x] Add end-to-end coverage through the public `GlyphOutlineAtVariation` API using a parsed composite glyph tuple with explicit start, peak, and end coordinates.
- [x] Verify the lower intermediate-region boundary contributes zero component movement.
- [x] Verify an interior normalized coordinate applies a half scalar to both component pseudo-points, including signed rounding for positive and negative deltas.
- [x] Compare the varied composite against independently varied child outlines with the expected component translations.
- [x] Keep the regression in the existing `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main`.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** The parsed intermediate tuple is inactive at its lower boundary and contributes the expected rounded half-deltas to the two component pseudo-points at an interior coordinate. The user's full local suite passes. CI is ignored.

---

## Stage 94 — Align IgnoreMarks non-contiguous ligature assertion with source-order preservation (2026-12-28)

- [x] Trace the reported failure to the expected `Text` value in the IgnoreMarks extension-wrapped ligature regression.
- [x] Preserve the implementation's source-order representation: the ligature head retains source text `f`, while `LigatureComponents` records the complete logical component sequence `[f, i]`.
- [x] Keep the interstitial mark and consumed `i` source cluster in their original positions; do not concatenate `fi` into the head's source-text field.
- [x] Update the assertion and its rationale in the existing `font_test.go`; no new test file and no production-code change.
- [x] Commit directly to `main` (`60855e1b`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** The IgnoreMarks ligature retains glyph 3 and flattened components `[f, i]`, while the mark and consumed source clusters remain in source order and `ValidateShapedText` accepts the result. CI is ignored.

---

## Stage 93 — Apply parsed GVAR intermediate-region tuples through the simple-outline API (2026-12-28)

- [x] Add an end-to-end simple-glyph regression whose parsed GVAR tuple embeds a peak coordinate and explicit intermediate start/end coordinates.
- [x] Exercise the tuple at its lower region boundary (zero scalar) and at an interior coordinate (one-half scalar).
- [x] Verify the weighted X/Y deltas reach the expected outline points while the four phantom-point entries remain unaffected.
- [x] Keep the regression in the existing `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`108cbd3b`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** The parsed intermediate tuple contributes zero at its start boundary and applies the exact interpolated scalar at an interior normalized coordinate; the simple outline receives the expected rounded point deltas and the user's full local suite passes. CI is ignored.

---

## Stage 92 — Keep the IgnoreMarks ligature fixture's horizontal metrics structurally valid (2026-12-28)

- [x] Trace the reported `invalid horizontal metrics` failure to the nested IgnoreMarks fixture in `TestSFNTShaperExecutesExtensionWrappedTopLevelLigatureSubstitution`.
- [x] Align the fixture's `hhea.numberOfHMetrics` with its five-glyph `maxp` count and five full `hmtx` records.
- [x] Preserve strict production validation; correct only the inconsistent synthetic font fixture.
- [x] Keep the correction in the existing `font_test.go`; no new test file.
- [x] Commit directly to `main`.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** The IgnoreMarks extension-wrapped ligature regression reaches GSUB execution with a structurally valid horizontal metrics table, preserves the mark cluster, and passes the user's full local suite. CI is ignored.

---

## Stage 91 — Keep parsed GVAR IUP interpolation isolated to each contour (2026-12-28)

- [x] Add a public simple-glyph variation regression with two adjacent contours and a shared sparse point stream selecting one point in each contour.
- [x] Give the two selected points different X deltas (+2 and +8), so each contour's untouched point must inherit only its own contour's delta.
- [x] Assert the full varied outline preserves contour boundaries and exact point coordinates.
- [x] Keep the regression in the existing `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`380949ef`; plan entry `4ed98120`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** Sparse GVAR deltas are interpolated independently within each contour; the first contour's untouched point receives +2 and the second contour's untouched point receives +8. The user's full local suite passes. CI is ignored.

---

## Stage 90 — Interpolate omitted simple-glyph points from shared GVAR tuples (2026-12-28)

- [x] Add an end-to-end simple-glyph variation test using a parsed shared sparse point stream that selects only the first and last contour points.
- [x] Use two embedded-peak tuples with independent endpoint X/Y deltas, requiring IUP interpolation for the omitted middle point in each tuple.
- [x] Assert the public simple-outline variation API returns the accumulated endpoint and interpolated middle coordinates.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`1b910fbd`); correct the midpoint expectation to `26` after tracing per-tuple IUP rounding (`254e721b`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed on 2026-12-28. CI is ignored.

**Acceptance:** The shared point stream selects `[0,2]`; each tuple's omitted middle-point delta is interpolated within the contour, tuple contributions accumulate, and the resulting simple outline matches the expected coordinates. The user's full local suite passes. CI is ignored.

---

## Stage 89 — Harden composite shared GVAR point-run fixture after local failure (2026-12-28)

- [x] Revisit the reported `gvar packed point run exceeds declared count` failure in the composite shared-point regression.
- [x] Encode the two sparse point indices using an explicit two-value word run (`0x81`) so the fixture unambiguously carries both run count and two-byte delta values.
- [x] Add an in-test decoder assertion proving the exact encoded stream consumes six bytes and resolves to point indices `[0,1]`.
- [x] Keep the correction and assertion in `font_test.go`; no new test file and no production parser behavior change.
- [x] Commit directly to `main` (`8446c279`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed. CI is ignored.

**Acceptance:** The fixture's exact shared point stream decodes to `[0,1]` without overrun, and the composite shared-point multi-tuple outline test passes as part of the user's full local suite. CI is ignored.

---

## Stage 88 — Apply parsed shared-point GVAR tuples to simple glyph outlines (2026-12-28)

- [x] Extend the existing simple-glyph variation tests with a parsed glyph record containing two embedded-peak tuples and one shared sparse point-number stream.
- [x] Select all three contour points explicitly so the test isolates shared-point decoding and tuple accumulation from IUP interpolation.
- [x] Give both tuples independent X/Y deltas and assert the final simple outline reflects their accumulated contributions.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`bbb4352a`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed. CI is ignored.

**Acceptance:** The shared packed point stream decodes to `[0,1,2]`; both tuples independently contribute to the three selected outline points, and the public simple-outline variation API returns the expected accumulated coordinates. The user's full local suite passes. CI is ignored.

---

## Stage 87 — Correct shared GVAR sparse point run encoding (2026-12-28)

- [x] Trace the reported composite-outline failure to the packed point-number stream in the Stage 85 fixture.
- [x] Encode the two-point run with an explicit run control byte and delta values, matching the GVAR packed-point format.
- [x] Increase the glyph variation payload allocation to account for the additional run-control byte without changing tuple payload sizes.
- [x] Keep the regression correction in `font_test.go`; no production parser behavior change.
- [x] Commit directly to `main` (`f4db72ee`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed. CI is ignored.

**Acceptance:** The shared point stream decodes to sparse indices `[0,1]` and the composite multi-tuple outline regression passes alongside the full local suite. CI is ignored.

---

## Stage 86 — Accumulate parsed GVAR phantom tuples in horizontal and vertical metrics (2026-12-28)

- [x] Extend the existing variation-aware glyph metrics tests with a parsed GVAR glyph record containing two embedded-peak tuples.
- [x] Give the second tuple independent phantom-point deltas for pp1/pp2 and pp3/pp4 while leaving outline-point deltas unchanged.
- [x] Verify both tuples accumulate into horizontal advance/bearing and vertical advance/bearing through the public variation-aware metric APIs.
- [x] Assert the outline remains unchanged by the second tuple's phantom-only contribution.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`69bf291c`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported that `go test ./... -json -timeout=300s` passed. CI is ignored.

**Acceptance:** Parsed tuple deltas accumulate independently across all four phantom points; horizontal and vertical metric APIs return the expected combined metrics, while the phantom-only second tuple does not move outline points. The user's full local suite passes. CI is ignored.

---

## Stage 85 — Apply parsed shared-point GVAR tuples to composite outlines (2026-12-28)

- [x] Extend the existing composite-outline variation tests with a glyph record containing two embedded-peak tuples and one shared sparse point-number stream.
- [x] Give both tuples independent X/Y deltas for both component pseudo-points and verify their contributions accumulate in final component placement.
- [x] Assert the varied composite outline against independently varied child outlines with the expected combined component translations.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`8e0b69d6`; shared point fixture correction in `3f766f01`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passes after parsed shared-point composite-outline coverage was committed. CI is ignored.

**Acceptance:** The parser reads a shared sparse point stream once; both tuples reuse the same component pseudo-points, their independent X/Y deltas accumulate, and the final composite outline matches the expected component placements. The user's full local suite passes. CI is ignored.

---

## Stage 84 — Decode parsed shared GVAR point numbers across multiple tuples (2026-12-28)

- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` with a glyph record using the shared-point-numbers flag and two embedded-peak tuple headers.
- [x] Encode one shared sparse point-number stream followed by two independently sized X/Y delta payloads.
- [x] Assert both decoded tuples reuse the same ordered point domain while retaining their distinct positive and negative X deltas.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`4f991a4b`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passes after parsed shared-point multi-tuple coverage was committed. CI is ignored.

**Acceptance:** Shared point numbers are decoded once from the glyph-level stream and reused by each tuple; each tuple's declared payload remains isolated and decodes its own signed X/Y deltas; the user's full local suite passes. CI is ignored.

---

## Stage 83 — Verify parsed GVAR payloads exclude short-offset alignment padding (2026-12-28)

- [x] Add a case to the existing `TestOpenTypeGvarStructuralParsing` that builds an odd-length glyph variation record using short offsets.
- [x] Assert the table's required zero alignment byte is retained only as record padding and is not consumed as tuple data.
- [x] Decode a complete five-point domain (one outline point plus four phantom points) and verify exact X/Y deltas.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`93569d2d`; fixture correction included).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passes after parsed short-offset alignment-padding coverage was committed. CI is ignored.

**Acceptance:** An odd-length short-offset glyph record is padded to an even boundary; the zero pad remains outside the declared tuple payload, while the tuple decoder consumes exactly its seven declared bytes and returns the expected five X/Y deltas. The user's full local suite passes. CI is ignored.

---

## Stage 82 — Decode independently sized GVAR tuple payloads end to end (2026-12-28)

- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` with a parsed glyph containing two tuple headers and differently sized serialized payloads.
- [x] Decode the parsed payloads through `decodeTupleVariations`, covering an implicit all-points tuple followed by a private-point tuple.
- [x] Assert each tuple receives only its own X/Y deltas and point domain; retain the short-offset alignment-padding check.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`f79df562`; point-domain assertion correction included in `10695ea3`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passes after end-to-end parsed multi-tuple payload coverage was committed. CI is ignored.

**Acceptance:** Parsed tuple payload boundaries remain independent through decoding; the first tuple's implicit all-points stream and the second tuple's private-point stream produce their exact independent deltas; legal glyph-record alignment padding remains accepted; the user's full local suite passes. CI is ignored.

---

## Stage 81 — Verify multiple GVAR tuple payload boundaries (2026-12-28)

- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` with a two-tuple glyph record whose declared payload sizes differ.
- [x] Assert each tuple retains its own `dataSize` and the serialized payload remains in tuple order.
- [x] Keep the regression in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`6a3fc273`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passes after the two-tuple payload-boundary regression was committed. CI is ignored.

**Acceptance:** Multiple tuple headers preserve their individual payload sizes and the concatenated serialized data order; truncated aggregate payloads remain rejected; the user's full local suite passes. CI is ignored.

---

## Stage 70 — Cover shared gvar tuple coordinate limits (2026-12-28)

- [x] Audit shared-tuple coordinate decoding in `parseGvarTable`; each signed F2DOT14 coordinate must remain within [-1, 1].
- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` with acceptance cases for -16384 and +16384.
- [x] Add rejection cases for -16385 and +16385 and verify valid decoded values exactly match signed F2DOT14 normalization.
- [x] Keep all coverage in `font_test.go`; no new test file and no production code change.
- [x] Commit directly to `main` (`1c1aaa54`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation after syncing the latest `main`. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user reported `go test ./... -json -timeout=300s` passed on 2026-12-28 after syncing the latest `main`. Shared tuple F2DOT14 boundary coverage is committed (`1c1aaa54`). CI is ignored.

**Acceptance:** Shared tuple coordinates at the inclusive normalized limits are accepted and decoded correctly; values one F2DOT14 unit outside either limit are rejected. The user's full local test suite passes. CI is ignored.

---

## Stage 69 — Preserve zero scalar semantics across multi-axis gvar regions (2026-12-28)

- [x] Extend the existing `TestOpenTypeGvarTupleScalarEvaluation` table with ordinary and intermediate multi-axis cases where an early axis makes the tuple inactive.
- [x] Assert the complete-axis validation change continues to return a valid zero scalar for well-formed later axes.
- [x] Keep coverage in `font_test.go`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`c0049608`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** Ordinary and intermediate tuples remain inactive when any axis is outside support, without skipping validation of remaining axes; well-formed multi-axis inputs still return scalar zero. The user's full local test suite passes. CI is ignored.

---

## Stage 68 — Validate every axis in inactive gvar tuple scalars (2026-12-28)

- [x] Identify early returns in `evaluateGvarTupleScalar` that stopped validation after an earlier axis made the tuple inactive.
- [x] Preserve a zero scalar while continuing to validate every later axis's peak, normalized coordinate, and intermediate support region.
- [x] Add multi-axis regressions for an inactive first axis followed by a non-finite coordinate, invalid peak, or reversed intermediate region.
- [x] Keep all regressions in the existing `TestOpenTypeGvarTupleScalarEvaluation` in `font_test.go`; no new test file.
- [x] Commit production and test changes directly to `main` (`c6171021`, `894add1a`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** A tuple remains inactive if any axis lies outside support, but invalid values or malformed regions on any other axis are still rejected. Valid multi-axis scalar results remain unchanged; the user's full local test suite passes. CI is ignored.

---

## Stage 67 — Avoid expanding inactive gvar tuples (2026-12-28)

- [x] Revisit Stage 66's zero-scalar validation path: expanding a simple tuple ran full IUP interpolation and allocated the complete delta domain even though the tuple contributes nothing.
- [x] Add a shared point-domain validator that checks all-points lengths, sparse point/delta lengths, index ordering, and point bounds without materializing deltas.
- [x] Use lightweight validation before skipping zero-scalar simple and composite tuples; retain full expansion only for active tuples.
- [x] Preserve Stage 66 regressions for malformed inactive simple and composite tuple indices in the existing `font_test.go`.
- [x] Commit the optimization directly to `main` (`578732c7`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** Inactive tuples still reject malformed point domains but do not allocate expanded delta arrays or execute IUP interpolation. Active tuples retain existing expansion and accumulation behavior; the user's full local test suite passes. CI is ignored.

---

## Stage 66 — Validate inactive gvar tuple point domains (2026-12-28)

- [x] Trace simple and composite tuple application: both previously skipped delta-domain expansion immediately when a tuple scalar evaluated to zero.
- [x] Validate tuple point-domain shape and sparse indices before the zero-scalar fast path, while still excluding inactive tuples from accumulated outline/component deltas.
- [x] Add regressions for out-of-domain sparse points in inactive simple and composite tuples, reusing existing test functions in `font_test.go`.
- [x] Commit production and regression changes directly to `main` (`b0a53d7e`, `52ce51cd`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** A tuple with a zero scalar contributes no deltas, but malformed point-domain lengths, duplicate/out-of-order indices, and out-of-range sparse indices are still rejected for both simple and composite glyphs. Existing valid inactive tuples remain no-ops, and the user's full local test suite passes. CI is ignored.

---

## Stage 65 — Expand gvar IUP interpolation boundary coverage (2026-12-28)

- [x] Audit `iupInterpolateContourDeltas` and its existing table-driven regression cases.
- [x] Cover coincident reference coordinates with untouched points on either side, including the exact-coordinate tie rule.
- [x] Verify positive and negative half-unit interpolation rounds away from zero.
- [x] Verify an all-touched contour preserves every explicit delta and an empty contour is accepted.
- [x] Keep the regression cases in the existing `TestOpenTypeGvarIUPContourInterpolation`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`f9c1ae71`, follow-up empty-slice fixture correction `32acf681`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** Coincident-reference interpolation selects the correct endpoint delta based on coordinate side, exact ties retain the documented lower-side delta, half values round away from zero for both signs, all-touched and empty contours behave correctly, and the user's full local test suite passes. CI is ignored.

---

## Stage 64 — Expand packed gvar delta boundary coverage (2026-12-28)

- [x] Review the existing packed-delta decoder's three run forms: signed byte, signed word, and zero runs.
- [x] Add signed byte minimum/maximum coverage (−128 and 127).
- [x] Add signed word minimum/maximum coverage (−32768 and 32767).
- [x] Exercise the maximum 64-value run length independently for byte, word, and zero runs, including exact consumed-byte counts.
- [x] Keep all cases in the existing `TestOpenTypeGvarPackedDeltaDecoding`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`a3c42a04`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** Signed byte and word extrema decode without sign-extension errors; all three run encodings accept exactly 64 values and report exact input consumption; malformed/truncated runs remain rejected; the user's full local test suite passes. CI is ignored.

---

## Stage 63 — Expand packed gvar point-number boundary coverage (2026-12-28)

- [x] Review the existing `decodeGvarPackedPointNumbers` implementation and its consolidated table-driven regression in `font_test.go`.
- [x] Add a mixed byte/word run case whose first point index is zero and whose subsequent cumulative indices are 16 and 17.
- [x] Add acceptance coverage for the maximum representable point index (65535) with a 65536-entry point domain.
- [x] Add rejection coverage when cumulative point-number deltas exceed the uint16 index range, even if the supplied point domain is larger.
- [x] Keep all cases in the existing `TestOpenTypeGvarPackedPointNumberDecoding`; no new test file and no production behavior change.
- [x] Commit directly to `main` (`81b7ad17`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — user confirmed the complete local test suite passes on 2026-12-28. Changes are committed on `main`; CI is ignored.

**Acceptance:** The decoder accepts zero as the first cumulative point index, correctly combines byte and word runs, accepts point index 65535 when the domain permits it, rejects cumulative overflow beyond uint16, and preserves existing malformed-stream rejection. The user's full local test suite passes. CI is ignored.

---

## Stage 62 — Correct shared-point gvar composite fixture encoding (2026-12-28)

- [x] Trace `TestGlyphOutlineAtVariationAppliesCompositeGvarSharedPointDeltas` to the packed shared-point number stream in its synthetic glyph variation record.
- [x] Confirm the stream format requires a point count, a run-control byte, and the point-index delta; the previous two-byte fixture omitted the run-control byte.
- [x] Correct the existing `font_test.go` fixture from `{1, 0}` to `{1, 0, 0}`; retain the tuple's declared four-byte X/Y delta payload size because shared point numbers are stored outside each tuple's dataSize.
- [x] Preserve strict production truncation checks in `font_gvar.go`; no parser relaxation and no new test file.
- [x] Commit the fixture correction directly to `main` (`72ac9588`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the complete local test suite passes on 2026-12-28. The corrected fixture is committed on `main`; CI is ignored.

**Acceptance:** The shared sparse-point stream decodes one point at index zero; the tuple consumes exactly its four-byte X/Y delta payload; the composite outline shifts only component zero by (+5,+2); malformed/truncated shared-point streams remain rejected; the user's full local test suite passes. CI is ignored.

---

## Stage 61 — Correct composite-glyph point-attachment fixture encoding (2026-12-28)

- [x] Read the current plan and trace the reported failure to `TestParseCompositeGlyphComponentsPreservesVariationPointOrder`.
- [x] Align the second component's flags with the fixture's documented unsigned-byte point-attachment arguments: clear `ARG_1_AND_2_ARE_WORDS`, encode the two point indices as bytes, and retain the final instruction-length/payload bytes.
- [x] Keep the regression in the existing `font_test.go`; no new test file and no production parser relaxation.
- [x] Commit the focused fixture correction directly to `main` (`ac2a11e6`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the fixture's flags and argument widths now agree: the second component uses unsigned byte point-attachment indices, followed by the instruction length and payload. Component order, transforms, attachment indices, and final instructions remain covered; malformed/truncated records continue to be rejected. The user confirmed the full local suite passes on 2026-12-28. Commit: `ac2a11e6`. CI is ignored.

**Acceptance:** The composite fixture's serialized flags and argument widths agree; component order, transforms, point attachment indices, and final instructions remain covered; malformed/truncated component records continue to be rejected; the user's full local test suite passes. CI is ignored.

---

## Stage 60 — Expand VariationRegion scalar boundary coverage (2026-12-27)

- [x] Preserve the corrected one-sided boundary case from Stage 59 and the independent zero-straddling-axis ignore case.
- [x] Add explicit positive-start and negative-end boundary cases to the existing `TestOpenTypeVariationRegionScalarAndDeltaEvaluation`.
- [x] Add degenerate point-support cases: the exact peak has scalar 1, while a coordinate outside the point support has scalar 0.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Commit directly to `main` (`3545612a`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** IN_PROGRESS — edge-case tests committed; full-suite local validation is pending.

**Acceptance:** VariationRegion scalar evaluation is covered at both support boundaries, within interpolation ranges, at degenerate point supports, outside support, and for ignored zero-peak / zero-straddling axes. Full local test suite passes. CI is ignored.

---

## Stage 59 — Align variation-region boundary fixture with ignored-axis semantics (2026-12-27)

- [x] Recheck the reported fvar 1.1 failure against current `main`: `font_variations.go` already accepts minor versions when the major version is 1 (Stage 58, commit `365e6189`). The reported error therefore comes from a local checkout predating that commit.
- [x] Recheck the GPOS FeatureVariations fixture: current `main` writes `wght` name ID 256 and `wdth` name ID 257 and asserts both before parsing (commits `ca41b7c6` and `abe63dfb`). The reported line mapping predates that assertion, indicating the local test file is also stale.
- [x] Correct the variation-region boundary test: its boundary case previously reused a zero-straddling axis that is intentionally ignored, so its expected scalar of zero contradicted the implementation. Use a valid one-sided support region for the boundary assertion; retain the separate zero-straddling ignored-axis case.
- [x] Commit the test correction directly to `main` (`06f4fbc7`).
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** IN_PROGRESS — source and fixture corrections are committed; full-suite local validation is pending.

**Acceptance:** current `main` accepts fvar 1.x minor revisions, validates both GPOS axis name IDs, returns zero at a valid support boundary, ignores zero-straddling nonzero-peak axes, and passes the user's full local test suite. CI is ignored.

---

## Stage 58 — Accept forward-compatible fvar minor versions (2026-12-27)

- [x] Trace `TestFontVariationAxesAcceptsExtendedRecords`: its valid future-minor fixture uses fvar 1.1, but the parser rejected every version except 1.0 before inspecting declared record sizes.
- [x] Keep the fvar major version strict at 1 while accepting minor revisions, relying on the declared axis/instance record sizes to skip extension bytes.
- [x] Retain malformed major-version rejection in `TestFontVariationAxesRejectMalformedFvarTables`; the extended-record test already exercises the 1.1 compatibility path.
- [x] Commit parser correction directly to `main` (`365e6189`).
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** IN_PROGRESS — parser version gate corrected; local full-suite validation is pending.

**Acceptance:** fvar 1.x minor revisions with valid declared record layouts are accepted; unsupported major versions and malformed records remain rejected; all local tests pass. CI is ignored.

---

## Stage 57 — Handle zero-straddling ItemVariationStore support regions (2026-12-27)

- [x] Audit `variationRegionScalar` against the OpenType ItemVariationStore scalar algorithm.
- [x] Correct non-zero-peak support regions whose start is negative and end is positive: treat that axis as non-contributing (scalar 1), rather than linearly interpolating across the origin.
- [x] Add a regression case to the existing `TestOpenTypeVariationRegionScalarAndDeltaEvaluation` covering a zero coordinate inside a zero-straddling support region.
- [x] Keep coverage in `font_test.go`; no new test file.
- [x] Commit directly to `main` (`909350c`, `9398a30`).
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** IN_PROGRESS — scalar behavior and regression coverage are committed; local validation is pending.

**Acceptance:** A non-zero-peak support whose start/end straddle zero does not produce an interpolated scalar; ordinary positive/negative supports and zero-peak ignored axes retain their existing behavior; all local tests pass. CI is ignored.

---

## Stage 56 — Repair remaining two-axis variation fixtures (2026-12-27)

- [x] Trace the remaining FeatureVariations and avar 2.0 failures to two independent test fixtures that still left fvar axis name IDs at reserved value 0.
- [x] Correct `buildTwoAxisAvar2TestFont` with valid `wght`/256 and `wdth`/257 metadata; its existing regression assertion confirms both records.
- [x] Re-check the reported failures against the committed GPOS fixture and discover its `wght` name ID was still zero (the earlier edit had only assigned the `wdth` ID).
- [x] Assign the GPOS FeatureVariations fixture's `wght` axis name ID 256 and retain `wdth` name ID 257.
- [x] Add a direct assertion in `TestSelectedGPOSFeatureVariationsReplaceBaseFeatureLookups` for both fvar axis tags and name IDs.
- [x] Keep all changes in the existing `font_test.go`; no new test files.
- [x] Commit directly to `main` (`ca41b7c`, `abe63df`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation and inspect remaining failures. CI is ignored.

**Status:** IN_PROGRESS — both reported fixture roots now have direct metadata assertions; local full-suite validation is pending.

**Acceptance:** FeatureVariations and avar 2.0 fixtures carry valid fvar axis metadata, malformed reserved IDs remain rejected, and all local tests pass. CI is ignored.

---

## Stage 55 — Repair shared fvar metadata for HVAR/VVAR fixtures (2026-12-27)

- [x] Trace the VVAR failures to `buildVVARMetricsTestFont` inheriting the generic HVAR/avar fixture with reserved axis name ID 0.
- [x] Correct the shared `buildAvarNormalizationTestFont` fixture to assign the `wght` axis a valid user-defined name ID (256), covering downstream HVAR and VVAR variation paths without relaxing parser validation.
- [x] Keep the correction in the existing `font_test.go`; do not add a test file.
- [x] Add a direct regression assertion to `TestFontVariationAxesAndCoordinateNormalization` that the shared fixture exposes exactly one `wght` axis with name ID 256.
- [x] Commit the shared fixture correction directly to `main` (`5be555e`) and its regression assertion (`d2d4e24`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation and inspect any remaining failures. CI is ignored.

**Status:** IN_PROGRESS — shared fvar fixture corrected and committed; local full-suite validation is pending.

**Acceptance:** Generic avar/HVAR/VVAR test fonts use valid fvar axis name IDs; reserved IDs remain rejected by production parsing; all local tests pass. CI is ignored.

---

## Stage 54 — Repair MVAR test-font fvar metadata after name-ID validation (2026-12-27)

- [x] Read the current plan and trace the reported MVAR failures through the shared `buildMVARMetricsTestFont` fixture helper.
- [x] Confirm the failures are caused by the helper inheriting an intentionally minimal HVAR/avar fixture whose `wght` axis has reserved name ID 0, which the Stage 52 parser correctly rejects.
- [x] Give the MVAR fixture its own standards-valid one-axis fvar table (`wght`, name ID 256) without weakening production validation or changing the shared generic fixture.
- [x] Commit the focused fixture correction directly to `main` (`4fe82b9`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation; inspect any remaining failures from the reported batch. CI is ignored.

**Status:** IN_PROGRESS — shared MVAR fixture metadata corrected and committed; local full-suite validation is pending.

**Acceptance:** MVAR metric regressions use valid fvar axis metadata; strict rejection of reserved fvar name IDs remains covered; the full local test suite passes. CI is ignored.

---
## Stage 53 follow-up — Fix fvar instance-size identifier scope (2026-12-27)

- [x] Reproduce the reported compile-stage issue by inspecting the `VariationAxes` declaration/use sites.
- [x] Give the table-level minimum instance prefix a dedicated name and compute the PostScript-name offset within the instance-validation loop, eliminating cross-block identifier coupling.
- [x] User reports `go test ./... -json -timeout=300s` passed after the Stage 70 parser and fixture commits. CI is ignored.

**Status:** IN_PROGRESS — compile fix committed directly to `main`; awaiting user-local full-suite feedback.

**Acceptance:** `font_variations.go` compiles and the full local test suite passes. CI is ignored.
---

## Stage 53 — Support forward-compatible fvar record extensions (2026-12-27)

- [x] Audit the fvar parser's declared axis and instance record-size handling.
- [x] Accept axis records at least as large as the currently defined 20-byte prefix and skip declared extension bytes.
- [x] Accept instance records at least as large as the defined coordinate prefix; parse the optional PostScript name ID when present and skip later extension bytes.
- [x] Add a future-minor-version fixture with extended axis and instance records to the existing `font_test.go`.
- [x] User reports `go test ./... -json -timeout=300s` passed after the packed point/delta decoder commits. CI is ignored.

**Status:** IN_PROGRESS — parser and regression updates are committed directly to `main`; local validation is pending.

**Acceptance:** Valid extended fvar records are accepted without misreading their extension bytes; truncated known prefixes remain rejected; full local tests pass. CI is ignored.
---

## Stage 52 — Validate fvar variation name IDs (2026-12-27)

- [x] Re-read the OpenType fvar axis and instance name-ID requirements.
- [x] Reject axis name IDs outside 256–32767.
- [x] Validate instance subfamily IDs (2, 17, or 256–32767) and optional PostScript IDs (6, 0xFFFF, or 256–32767).
- [x] Extend the existing malformed-fvar regression test in `font_test.go`; no new test file.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — fvar variation name-ID validation and regression coverage are committed directly to `main`; the user reports the full local suite passes. CI is ignored.

**Acceptance:** Invalid reserved name IDs are rejected while permitted special IDs and custom IDs remain accepted; full local tests pass. CI is ignored.
---

## Stage 51 — Preserve MVAR minor-version forward compatibility (2026-12-27)

- [x] Re-read the MVAR header parser and the existing malformed-header regression cases.
- [x] Validate the major version as 1 while retaining forward-compatible minor versions; `recordSize` controls how newer ValueRecord tails are skipped.
- [x] Preserve the existing extended-record regression, which exercises a future minor version and larger ValueRecord layout.
- [x] Diagnose the reported `unsupported MVAR version 1.1` failure against the current `main`: it came from the strict parser present before commit `2459a3c`; verify the current parser no longer rejects minor versions.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27 with the compatibility correction present.

**Status:** COMPLETED — the user reports the full local suite passes with the MVAR minor-version compatibility correction present. CI is ignored.

**Acceptance:** Unsupported major versions are rejected; newer minor versions with compatible record layouts remain readable; full local tests pass. CI is ignored.
---

## Stage 50 — Correct the avar 2.0 forward-overlap regression fixture (2026-12-27)

- [x] Re-check the byte layout generated by makeAvar2Table and the offset fields in the avar 2.0 header.
- [x] Correct the map-before-store overlap test to mutate `varStoreOffset` at bytes 26–29, rather than corrupting the DeltaSetIndexMap payload.
- [x] Assert the specific overlap error so the regression cannot pass merely because the mutated map becomes malformed.
- [x] Keep the reverse-order overlap and valid store-before-map coverage in the same existing test.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — the forward-overlap regression now mutates the actual varStoreOffset field and asserts the specific overlap error; the user reports the full local test suite passes. CI is ignored.

**Acceptance:** The forward-overlap case reaches the intended range-overlap check and fails specifically for overlap; reverse-overlap and valid reverse-order layouts remain covered; full local tests pass. CI is ignored.
---

## Stage 49 — Validate both avar 2.0 offset orderings and extents (2026-12-27)

- [x] Re-read the avar 2.0 parser and existing synthetic coverage for axis-index maps and ItemVariationStore.
- [x] Measure the parsed ItemVariationStore's encoded extent with the shared validated extent helper.
- [x] Reject an axis-index map whose offset begins inside the ItemVariationStore before attempting to parse the bytes as a map.
- [x] Reject map/store interval overlap regardless of which structure begins first; preserve support for null optional offsets.
- [x] Extend the existing avar 2.0 regression in font_test.go to cover overlap in both offset orderings and confirm a valid store-before-map layout remains accepted.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — both offset orderings reject overlapping structures, a valid store-before-map layout remains accepted, and the user reports the full local test suite passes. CI is ignored.

**Acceptance:** avar 2.0 axis-index map and ItemVariationStore byte ranges cannot overlap in either offset ordering; valid independent and null-offset layouts continue to work; full local tests pass. CI is ignored.
---

## Stage 4y — Fix DejaVu Sans real-font test variable redeclaration (2026-12-27)

- [x] Re-read the current `main` plan and the complete `TestSFNTShaperDejaVuSansGSUBRealFont` scope.
- [x] Trace the compile failure to the second `markScale :=` declaration: `markScale` was already declared for the preceding MarkToBase assertions in the same test function.
- [x] Replace the conflicting declaration with a dedicated MarkToLigature scale variable; the initial reassignment-only correction was subsequently superseded by the isolated variable described below.
- [x] Commit the focused test-source correction directly to `main`.
- [x] Further isolate the MarkToLigature expected-coordinate scale as `markToLigatureScale` (a fresh declaration) rather than reassigning the earlier MarkToBase `markScale`; update all dependent anchor and advance expectations to use the dedicated variable.
- [x] Commit the follow-up scope-isolation change directly to `main`.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — MarkToBase and MarkToLigature expected-coordinate calculations use independent scale variables; the user reports the full local suite passes. CI is ignored.

**Acceptance:** The package compiles; the DejaVu Sans GSUB/GPOS real-font regression and full local test suite pass.
---

## Stage 4x — Correct OS/2 typographic MVAR tag semantics (2026-12-27)

- [x] Re-read the current MVAR parser and OS/2 metric application paths.
- [x] Verify against the OpenType MVAR specification that `hasc`, `hdsc`, and `hlgp` target OS/2.sTypoAscender, OS/2.sTypoDescender, and OS/2.sTypoLineGap; `tasc`, `tdsc`, and `tlgp` are not standard MVAR tags.
- [x] Correct the production mapping: apply `hasc`/`hdsc`/`hlgp` to OS/2 typographic metrics, not hhea-derived `Ascent`/`Descent`/`LineGap`; retain `hcla`/`hcld` for Windows clipping metrics.
- [x] Remove unsupported pseudo-standard `tasc`/`tdsc`/`tlgp` tags from the registry and tests.
- [x] Update the existing MVAR regressions: fonts without OS/2 retain unchanged hhea metrics; OS/2 typographic metrics vary through the documented tags.
- [x] Extend malformed-tag coverage to explicitly reject the nonstandard lowercase spellings `tasc`, `tdsc`, and `tlgp`.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — standard MVAR tag semantics now match the OpenType specification; production mapping, registry, and regressions are committed to main; the user reports the full local suite passes. CI is ignored.
---

## Stage 4w — Reconcile GPOS aliased LangSys regression report (2026-12-27)

- [x] Re-read the current `main` implementation of `selectOpenTypePositioningFeaturesForScriptLanguage`: it retains each LangSysRecord tag independently while allowing exact shared LangSys byte-range aliases; partial/nested overlaps remain rejected.
- [x] Re-read `validateOpenTypeScriptList`: it deduplicates equal LangSys offsets only for boundary calculation, then validates every referencing record against the shared immutable table.
- [x] Confirm the existing `font_test.go` regression `TestOpenTypeScriptAndLanguageSelectionForGSUBAndGPOS/GPOS_aliased_language_records_retain_each_tag` exercises ENG/FRA aliases selecting Feature 1 independently, plus default and absent-language fallback to Feature 0.
- [x] Extend that same regression to run `validateOpenTypeScriptList` over the aliased GPOS Script/LangSys fixture before testing independent ENG/FRA selection; keep the coverage in the existing `font_test.go`.
- [x] Reconcile the reported failure: the aliased-LangSys fixture incorrectly advertised a default LangSys while the failing expectation requires no default fallback. The selector correctly returned Feature 0 for the present default table; the fixture now sets `defaultLangSysOffset` to zero and expects no features for the empty/unmatched language.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed after correcting the fixture.

**Status:** COMPLETED — ENG and FRA aliases independently select the shared LangSys feature list; the fixture verifies absent-default behavior; the user's full local suite passes. CI is ignored.

**Acceptance:** ENG and FRA aliases independently select the shared LangSys feature list; default and missing-language fallback remain correct; malformed overlapping LangSys ranges and unsorted/duplicate tags remain rejected; focused and full local tests pass.
 
---

## Stage 4v — Order GPOS mark attachment dependencies (2026-12-27)

- [x] Re-read the current Stage 4 plan and the selected GPOS execution pipeline on `main`; identified that MarkToMark was executed inline in Feature iteration order.
- [x] Split ordinary attachment execution into dependency phases: MarkToBase and MarkToLigature are resolved before the ordinary MarkToMark pass, while preserving LookupList order within each phase.
- [x] Add a regression in the existing `font_test.go` with the selected Feature order deliberately listing MarkToMark before MarkToBase; assert that the child mark includes the parent's completed base-anchor displacement.
- [x] Revisit the previous child-offset accumulation change after contextual and real-font regressions showed that MarkToMark must replace the child's old placement rather than add it a second time.
- [x] Restore parent-origin-based MarkToMark positioning; retain finite checks for the parent origin, anchor additions/subtractions, and advance adjustment.
- [x] Update the filtered-intermediate and overflow regressions in the existing `font_test.go`, plus contextual and real-font expectations in the existing `font_gdef_test.go`, to verify replacement semantics and a genuine parent-origin/anchor overflow.
- [x] User reports `go test ./... -json -timeout=300s` passes on 2026-12-27 after the corrected replacement semantics.
- [x] Add a regression in the existing `font_test.go`: a contextual PosLookupRecord first applies MarkToBase to the parent mark, then MarkToMark to its child; assert the child offset is computed from the resolved parent origin.
- [x] User reported `go test ./... -json -timeout=300s` passed after the contextual MarkToBase → MarkToMark parent-origin regression.
- [x] User reported `go test ./... -json -timeout=300s` passed after the contextual MarkToLigature → MarkToMark parent-origin regression.

**Status:** COMPLETED — contextual MarkToBase → MarkToMark and MarkToLigature → MarkToMark parent-origin regressions both passed the user's full local suite. CI is ignored.

**Acceptance:** A child mark receives the already-computed parent MarkToBase/MarkToLigature offset regardless of selected Feature record order; existing lookup filtering, anchor validation, and atomicity behavior remain intact; focused and full local tests pass.

---

## Stage 4i — Resolve stale GPOS FeatureTag failure report (2026-12-27)

- [x] Re-read current `main`: `font_gpos.go` now permits equal adjacent FeatureTags and reports the distinct error `GPOS FeatureRecords are not sorted by FeatureTag` only for descending tags.
- [x] Re-read current `main` generic FeatureList validation in `font_layout.go`: it also rejects only descending tags, not repeated tags.
- [x] Confirm the reported exact error string `GPOS FeatureRecords are not sorted by unique FeatureTag` is absent from both current GPOS feature-selection and generic FeatureList validation implementations.
- [ ] Obtain the user's exact `git rev-parse HEAD` and confirm it includes commit `1bae9022` (and the follow-up test/plan commits) before making further parser changes.
- [ ] If the user is on the current revision and the same obsolete error is still emitted, locate the remaining call path or vendored/generated duplicate using the exact full error string and stack context.

**Status:** IN_PROGRESS — CURRENT MAIN HAS THE REPEATED-TAG FIX; USER TEST OUTPUT STILL REPORTS A REMOVED ERROR STRING, INDICATING A REVISION/PATH MISMATCH.

**Acceptance:** Test output comes from current `main`; DejaVu Sans passes GPOS FeatureList validation; descending FeatureTags remain rejected. CI is excluded.

## Stage 4h — Accept repeated sorted GPOS FeatureTags (2026-12-27)

- [x] Inspect the pinned DejaVu Sans v0.3.2 GPOS FeatureList: it contains sorted records with repeated `kern`, `mark`, and `mkmk` tags (9 records total).
- [x] Correct `selectOpenTypePositioningFeaturesForScriptLanguage` to reject descending FeatureTags while permitting equal adjacent tags; uniqueness is not a FeatureList ordering requirement.
- [x] Update the existing GPOS FeatureList regression test to accept repeated sorted tags while retaining rejection of descending tags, shared Feature table offsets, invalid offsets, and overlapping Feature payloads.
- [ ] Wait for user local full-suite validation; investigate any new real-font failure without weakening unrelated structural checks.

**Status:** IN_PROGRESS — GPOS FEATURE TAG ORDERING FIX COMMITTED; AWAITING LOCAL VALIDATION.

**Acceptance:** DejaVu Sans shaping passes FeatureList validation; descending FeatureTags and malformed Feature table ranges remain rejected. CI is excluded.

## Stage 4g — Verify source revision and isolate DejaVu Sans GPOS absolute offset (2026-12-27)

- [x] Re-fetch current `main` and verify the regression test source now accepts later-point OVERLAP_SIMPLE and uses a genuine partial ClassDef overlap fixture. The repeated user failure messages still describe the superseded test assertions, so the local checkout/reported run is not testing the latest committed test source.
- [x] Add absolute Lookup/subtable offset diagnostics to the GPOS/GSUB LookupList bounds failure, including Lookup start, relative offset, absolute target, LookupList bound, and minimum required bytes.
- [ ] Have the user verify the checked-out commit is at least `9acfed0`; capture `git rev-parse --short HEAD` with the next test report.
- [x] Independently inspect the pinned `github.com/go-fonts/dejavu` v0.3.2 DejaVuSans.ttf GPOS binary: all 16 first-level Lookup records and their subtable targets fit inside the 40,586-byte GPOS table; Lookup 0 starts at table offset 638 and its subtable target is 778 (relative offset 140), safely within bounds. The reported Lookup 0 out-of-bounds error therefore does not reproduce from the pinned fixture bytes under the current offset model; preserve strict bounds and use the new diagnostic to identify a stale checkout, changed fixture, or divergent runtime data.
- [ ] Have the user run the focused tests after updating to current `main`, including the enriched error if it still fails; compare the checked-out dependency version and fixture bytes if the diagnostic contradicts the pinned binary inspection.
- [ ] Re-run the focused tests and full suite locally after updating to current `main`.

**Status:** IN_PROGRESS — CURRENT MAIN VERIFIED; STALE TEST OUTPUT IDENTIFIED; GPOS BOUNDS ROOT CAUSE NEEDS ABSOLUTE OFFSETS.

**Acceptance:** The reported test run corresponds to current main; both revised regressions pass; DejaVu Sans shaping proceeds with strict, correctly scoped GPOS bounds. CI is excluded.

## Stage 4f — Reconcile regression expectations and GPOS real-font payload bounds (2026-12-27)

- [x] Update the existing `TestSimpleGlyphOutline` regression: both public outline APIs now assert that OVERLAP_SIMPLE on a later point flag is accepted; retain bit-7 rejection coverage.
- [x] Tighten the Format 2 malformed-overlap fixture to create a genuine partial ClassDef overlap. Exact byte-for-byte ClassDef aliases remain accepted; partial overlaps remain rejected.
- [x] Remove the GPOS-only subtable target check against the owning Lookup's local header slice. Resolve absolute subtable targets against the complete LookupList region, matching GSUB's payload-interleaving behavior while preserving sibling-header collision checks and global bounds.
- [ ] Obtain user-reported focused and full-suite local validation, especially `TestSimpleGlyphOutline`, `TestParseOpenTypeChainContextSubstitutionFormat2`, and `TestSFNTShaperDejaVuSansGSUBRealFont`.
- [ ] If GPOS still fails, inspect the specific Lookup/subtable absolute target and enclosing LookupList boundary before adjusting any further validation.

**Status:** IN_PROGRESS — STALE REGRESSION EXPECTATIONS CORRECTED; GPOS LOOKUP PAYLOAD BOUNDS FIXED; LOCAL VALIDATION PENDING.

**Acceptance:** Both outline APIs accept later-point OVERLAP_SIMPLE metadata; malformed partial ClassDef overlaps fail while exact immutable aliases parse; DejaVu Sans `office` GSUB ligature shaping proceeds through GPOS without a false local-Lookup-boundary rejection. CI is excluded.

## Stage 4e — Pinpoint remaining real-font GSUB overlap and checkout divergence (2026-12-27)

- [x] Re-inspect current `main`: `font_outline.go` accepts bit 6 on every encoded point flag and rejects only reserved bit 7; remove the contradictory comment that described the obsolete restriction.
- [x] Enrich ChainContextSubst Format 2 overlap diagnostics with both byte intervals, so the next local report identifies the exact structures and offsets instead of only their names.
- [ ] Confirm the user's local checkout includes commit `64c6ccf` or later for the OVERLAP_SIMPLE decoder; the reported rejection string is absent from the current `font_outline.go` implementation.
- [ ] Use the reported GSUB byte intervals to identify whether DejaVu Sans exposes a parser length-calculation defect, an intentional shared-table layout, or genuinely malformed overlapping structures; preserve rejection of invalid partial overlaps.
- [ ] Add regression coverage in existing `font_test.go` for the exact valid/invalid layouts identified, then obtain user-reported focused and full-suite validation.

**Status:** IN_PROGRESS — MAIN BRANCH SOURCE RE-VERIFIED; DIAGNOSTICS IMPROVED; REAL-FONT ROOT CAUSE AWAITS EXACT BYTE RANGES.

**Acceptance:** The later-point OVERLAP_SIMPLE case passes against current main; DejaVu Sans standard-ligature shaping succeeds without accepting malformed GSUB ClassDef overlap; the focused and full local test suites pass. CI is excluded.

## Stage 4d — Restore real-font glyph compatibility and tighten GSUB record validation (2026-12-27)

- [x] Accept OVERLAP_SIMPLE (bit 6) on later encoded point flags; preserve rejection of reserved bit 7.
- [x] Reject GSUB subtable targets that enter a sibling Lookup's actual header, subtable-offset array, or MarkFilteringSet field while preserving legal payload interleaving.
- [x] Permit exact immutable Coverage/ClassDef range aliases in ChainContextSubst Format 2; continue rejecting partial overlaps.
- [ ] Obtain focused and full-suite user-reported local validation for all three regressions.
- [ ] If the DejaVu Sans ChainContextSubst case still fails, inspect its actual ClassDef offsets and refine alias/overlap handling without weakening partial-overlap checks.

**Status:** IN_PROGRESS — THREE IMPLEMENTATION FIXES COMMITTED; LOCAL VALIDATION PENDING.

**Acceptance:** The later-point OVERLAP_SIMPLE fixture decodes; malformed GSUB subtable offsets into sibling Lookup records are rejected; DejaVu Sans "office" shaping accepts valid shared ClassDef data while malformed partial overlaps remain rejected. CI is excluded.

## Stage 4c
- [x] Separate simple-glyph alignment padding tests from long-delta decoding by using explicit positive short-vector flags; cover one through four trailing bytes without ambiguous coordinate-stream prefixes.
- [x] Reject GSUB subtable offsets that land exactly on a sibling Lookup record start, while continuing to permit legitimate interleaved payloads elsewhere in Lookup record byte ranges.

- [x] Correct signed-delta alignment fixtures to encode the second point's X/Y long deltas as four big-endian bytes before testing 0–4 trailing bytes.
- [x] Resolve ordinary contextual GSUB subtable offsets against the parent GSUB table, allowing payloads interleaved beyond the owning Lookup's bounded record slice.

- [x] Remove the remaining GSUB execution-time rejection based solely on another Lookup's physical byte interval; retain LookupList bounds and format-specific parsing.
- [x] Correct the trailing-glyph regression fixture to leave exactly four unconsumed zero bytes after decoding both X and Y coordinate streams (10 bytes total in this two-point fixture).

- [x] Correct GSUB overlap validation to reject only targets inside another Lookup's actual header/offset-array/MarkFilteringSet record, not its following payload region; preserve the expected `offset out of bounds` diagnostic for targets outside LookupList data.
- [x] Correct the four-trailing-zero glyph regression fixture: include four bytes after the decoded coordinate stream (the prior fixture contained only two trailing bytes because the final point consumed four coordinate bytes).

- [x] Replace the affected `fmt.Errorf` diagnostic with explicit integer-to-string construction after the same vet format-count error persisted on the next local run; this removes format-string arity from the diagnostic entirely.

- [x] Fix the GSUB Lookup-record diagnostic format argument mismatch reported by `go test` vet/build checks; include both the target offset and owning Lookup index.
 — Correct simple-glyph flag placement and GSUB subtable bounds (2026-12-27)

- [x] Accept advisory OVERLAP_SIMPLE metadata on later encoded simple-glyph point flags; continue rejecting reserved bit 7 and malformed repeat runs.
- [x] Allow GPOS LangSys records to alias one validated immutable LangSys table while preserving sorted unique language tags and physical overlap checks.
- [x] Resolve GSUB subtable offsets against the enclosing LookupList region when subtable bytes follow Lookup records; reject targets inside other Lookup records and keep non-GSUB bounds unchanged.
- [x] Reuse existing regressions in font_test.go for advisory OVERLAP_SIMPLE point flags, named/default LangSys aliasing, and the DejaVu Sans real-font GSUB ligature path.
- [ ] Obtain user-reported focused and full-suite local validation for this fix batch.
- [ ] Re-run validation from the current `main` commit `2d0cf88`; the latest reported GPOS duplicate-offset error and GSUB `targetHeaderError` diagnostic are absent from the committed source, indicating the test checkout may not include the fixes yet. Capture the five omitted failures from that same checkout.

**Status:** IN_PROGRESS — IMPLEMENTATION COMMITTED; LOCAL VALIDATION PENDING.

**Acceptance:** Both simple-glyph APIs accept advisory OVERLAP_SIMPLE on later point flags while rejecting reserved bits; GPOS accepts legal LangSys aliases without accepting overlapping tables; DejaVu Sans GSUB shapes "office" without false Lookup-boundary rejection. CI is excluded.

## Stage 4b — Correct real-font padding, LangSys aliasing, and timer recovery (2026-12-27)

- [x] Accept bounded zero-filled alignment bytes at the end of simple glyf records while continuing to reject nonzero or oversized suffixes.
- [x] Treat multiple Script/LangSys records that reference the same immutable LangSys table as aliases; preserve strict bounds and overlap validation.
- [x] Publish the Runtime owner's idle execution marker before replying to a completed top-level request, preventing a caller-visible stale executing state after timer callback recovery.
- [x] Update the existing GPOS LangSys regression to cover a legal named/default alias; keep tests in font_test.go and javascript_test.go.
- [x] Extend the existing simple-glyph regression table to accept one-to-three zero alignment bytes and reject nonzero or four-byte suffixes; no new test file.
- [x] Add a regression for multiple named LangSys records aliasing the same immutable table, in the existing `font_test.go`.
- [ ] Obtain user-reported focused and full-suite local validation for this fix batch.

**Status:** IN_PROGRESS — IMPLEMENTATION AND REGRESSION UPDATE PREPARED; LOCAL VALIDATION PENDING.

**Acceptance:** Real Go Fonts glyph outlines with bounded zero alignment padding rasterize successfully; DejaVu Sans GSUB accepts shared LangSys references without accepting out-of-bounds or overlapping table bodies; timer callback panics leave the owner reusable and visibly idle before a request result is returned. CI is excluded.

## Stage 3xzzc — Verify CursivePos pair-match state is transactional (2026-12-27)

- [x] Extend the mid-lookup Anchor format-2 failure regression to pass a caller-owned `matchedCursivePairs` map.
- [x] Seed the map with a pre-existing pair key and assert it remains unchanged when a later CursivePos pair fails.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [x] User-reported full local validation: `go test ./... -json -timeout=300s` passed.

**Status:** COMPLETED — REGRESSION TEST COMMITTED; USER-REPORTED FULL LOCAL TEST SUITE PASSED.

**Evidence:** The test uses the public CursivePos wrapper and an invalid format-2 exit anchor on a later pair, after an earlier pair can be staged. It asserts both the complete cluster slice and caller-owned pair-match map remain unchanged after the error. Test commit: `b50cc9c2c47da32d329b74df3e03295432bbc5ff`. User-reported validation: `go test ./... -json -timeout=300s` passed on 2026-12-27. CI is excluded.

**Acceptance:** CursivePos returns an error without committing either cluster offsets or pair-match bookkeeping from earlier pairs; focused and full local test suites pass.

## Stage 3xzzb — Preserve atomicity when GPOS Anchor format 2 fails mid-lookup (2026-12-27)

- [x] Add a MarkToLigature regression where an earlier mark can attach before a later mark's invalid format-2 point is encountered.
- [x] Add a MarkToMark regression where a later parent-mark anchor fails after an earlier attachment has been staged.
- [x] Add a CursivePos regression where the second pair's invalid exit point follows a successfully staged first pair.
- [x] Assert each public wrapper leaves the complete original cluster slice unchanged on error.
- [x] Stage and commit MarkToLigature/MarkToMark occurrence-match maps only after successful positioning.

# Next phase — OpenType shaping conformance and real-font integration

## Stage 4a — Establish a reproducible real-font shaping baseline (IN_PROGRESS)

- [x] Fix package-resolution failure for the DejaVu Sans test fixture by adding the missing direct module requirement; existing go.sum checksums are retained.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with the direct DejaVu test dependency.
- [x] Accept repeated, lexicographically sorted GSUB/GPOS FeatureTags: real DejaVu Sans contains repeated `aalt`, `ccmp`, `liga`, and other FeatureTags. Preserve rejection of descending tags and duplicate Script/LangSys tags.
- [x] Add stage-specific simple-glyph decoder errors so the remaining Go Fonts outline failures identify the exact rejected structure instead of returning an undifferentiated `invalid glyph outline`.
- [x] Upgrade the DejaVu fixture module to v0.3.2 after the same unresolved package-resolution error persisted with the declared v0.1.0 requirement; verify package presence in the published v0.3.2 source tree.

- [x] Relax simple-glyph OVERLAP_SIMPLE (bit 6) validation to accept the advisory flag on later points, matching real-world font data; continue rejecting reserved bit 7.
- [x] Add a focused regression to the existing `TestSimpleGlyphOutlineSignedCoordinateDeltas` table; no new test file.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with later-point OVERLAP_SIMPLE coverage.

**Latest failures addressed:** DejaVu Sans GSUB FeatureList records repeat feature tags (for example `aalt`, `ccmp`, and `liga`) while remaining lexicographically sorted; validation now requires nondecreasing rather than strictly increasing FeatureTags. Script and LangSys record uniqueness checks remain strict. The remaining Go Fonts simple-glyph failures now report the exact failing parser stage for targeted correction.


- [x] Inventory existing font fixtures and their redistribution licenses: no standalone TTF/OTF/WOFF fixtures were present in the repository tree; selected upstream Go Regular from `golang.org/x/image/font/gofont/goregular` with its BSD-style font notice.
- [x] Expand the initial real-font baseline from Go Regular to 12 redistributable Go Fonts family variants, exercising the same parser/cmap/metrics/shaping/rasterization assertions across regular, bold, italic, medium, monospace, and small-caps designs.
- [x] Add an independently licensed DejaVu Sans real-font fixture with GSUB/GPOS tables and a standard-ligature integration case; preserve upstream font and wrapper license notices.
- [x] Declare `github.com/go-fonts/dejavu v0.3.2` in the root module's direct requirements so the test-only package import resolves during `go test ./...`.
- [ ] Extend real-font coverage with independently verified GPOS pair positioning, mark attachment, cursive positioning, Script/LangSys alternatives, and variable-font metrics.
- [x] Remove the unsupported DejaVu Sans Arabic CursivePos real-font test; the fixture has no selected `arab` CursivePos Exit/Entry pair.
- [x] Extend the existing selected-GPOS CursivePos regression to cover both LTR and `RIGHT_TO_LEFT` behavior for direct and ExtensionPos lookups, including RTL cross-stream YOffset placement.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with selected-GPOS LTR/RTL CursivePos coverage across direct and ExtensionPos lookups.
- [x] Make `TestPageAppendAndPrependMoveChildrenOnce` wait safely for deferred `Page.OnChange` delivery and use an atomic callback count instead of assuming callbacks are synchronous.
- [x] Add real-font integration assertions to the existing `font_test.go`; no per-feature test file.
- [x] Strengthen the DejaVu Sans real-font ligature integration case to assert the exact full shaped glyph sequence (o, f-f-i ligature, c, e), using the parsed real-font ligature output glyph as the independent expected value.
- [x] Strengthen the DejaVu Sans real-font PairPos integration case to validate the shaped text and exact A/V glyph identity before asserting the first glyph's final GPOS-adjusted advance.
- [x] Assert real DejaVu Sans MarkToBase attachment leaves the base glyph's hmtx advance and origin offsets unchanged while positioning the combining mark.
- [x] Fix MarkToBase regression compilation: move the base hmtx advance and scale declarations outside the anchor-lookup loop so the subsequent base-metric assertions use values in scope.
- [x] Make the MarkToBase base-metric invariant self-contained by retrieving its own hmtx advance and UPEM scale at the assertion site, avoiding reliance on values from the anchor-discovery scope.
- [x] Extend the optional real DejaVu Sans MarkToLigature case to assert the ligature's hmtx advance/origin remain unchanged and the attached mark retains its hmtx advance.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with MarkToBase base-glyph hmtx/zero-offset assertions.
- [x] Verify the second DejaVu Sans A/V glyph retains its unadjusted hmtx advance and zero positioning offsets, preventing first-glyph PairPos adjustments from leaking to the second glyph.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with the second A/V glyph hmtx/zero-offset assertions.
- [x] Document Go Fonts and DejaVu Sans fixture provenance, the baseline coverage, and the complex-shaping limitations in `development/p1-font-shaping-metrics-contract.md`.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed after the expanded 12-font family regression.

**Status:** IN_PROGRESS — REAL-FONT GSUB, GPOS PAIR, MARK-TO-BASE, AND MARK-TO-LIGATURE COVERAGE EXISTS. The user reports the full local suite passes after exact A/V glyph identity checks. The user reported a repeated compile failure for MarkToBase metric variable visibility. The invariant now retrieves hmtx advance and UPEM scale locally at the assertion site, removing those outer-variable dependencies; this correction awaits local validation. The exact `office` output sequence (o, ffi ligature, c, e) is now asserted. The user reports the full local suite passes after this assertion. Selected-GPOS CursivePos tests cover LTR/RTL and direct/ExtensionPos paths. Script/LangSys alternatives, automatic Unicode-script selection, and variable-font real-font metrics remain.

**Rationale:** Repository inventory found no standalone font files. The baseline exercises 12 Go Fonts family variants and now adds DejaVu Sans as a real GSUB/GPOS-table fixture. The DejaVu regression checks standard-ligature shaping and source preservation without copying binary font files into the repository. It does not yet claim broad GPOS positioning or script/language conformance.

**Prior validation evidence:** User reported `go test ./... -json -timeout=300s` passed after the initial single-font baseline and dependency updates. The later expansion to 12 family variants requires a fresh local run. This is user-reported local validation, not a test run performed through GitHub tooling. CI remains excluded.

**Acceptance:** The baseline real-font regression and fixture provenance are committed; follow-up licensed fonts exercise implemented GSUB/GPOS features with documented expected glyph output and positioning; focused tests and the full local suite pass.

## Stage 4j — Preserve repeated GPOS FeatureRecord identity (2026-12-27)

- [x] Extend the existing GPOS FeatureList regression fixture to assert that a LangSys selecting the first of two equal, sorted `kern` records returns feature index `0`.
- [x] Reuse the same fixture to select the second equal-tag record and assert that selection returns index `1`; repeated FeatureTags do not collapse distinct Feature tables.
- [x] Keep the test in the existing `font_test.go` module test file; no new test file.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed; repeated GPOS FeatureTag identity coverage is included.

**Status:** IN_PROGRESS — regression coverage committed; local execution is pending. CI is excluded.


## Stage 4k — Select the Latin Script for the DejaVu real-font shaping fixture (2026-12-27)

- [x] Trace the six-cluster result through `SFNTShaper.ShapeText` and GSUB feature selection: the fixture left `ScriptTag` empty, so the selector chose the font's `DFLT` Script before `latn`.
- [x] Make the DejaVu `office` ligature regression explicitly request `ScriptTag: "latn"`, matching the Latin text under test and exercising the actual Latin `liga` feature set.
- [x] Keep the regression in `font_test.go`; no new test file and no change to GSUB feature filtering or ligature execution semantics.
- [x] User-reported full-suite validation: `go test ./... -json -timeout=300s` passed with the explicit `latn` fixture selection.
- [ ] Track automatic Unicode-script detection as a separate shaping capability; an empty `ScriptTag` currently follows the documented DFLT-then-latn policy and is not text-sensitive script detection.

**Status:** IN_PROGRESS — fixture now selects the appropriate Latin Script explicitly; local validation is pending. CI is excluded.


## Stage 4l — Isolate DejaVu Latin `liga` lookup selection from execution (2026-12-27)

- [x] Audit the pinned DejaVu Sans binary: its `latn` default LangSys selects FeatureRecord 19 (`liga`), which references GSUB LookupList index 18 (LookupType 4).
- [x] Inspect Lookup 18's LigatureSubst Format 1 payload: Coverage contains glyph 73 and its LigatureSet contains the three-component rule with following glyphs 73 and 76, matching the expected `f`-`f`-`i` sequence in the font's glyph map.
- [x] Add a focused assertion to the existing real-font test that independently parses the selected Latin GSUB lookups and verifies the `f-f-i` rule is present before exercising `ShapeText`.
- [ ] Await local test output to determine whether failure occurs in Feature/Ligature lookup selection or in the GSUB execution pipeline; use the new assertion as the boundary.
- [ ] If the direct lookup assertion passes but shaping still returns six clusters, instrument the execution-plan operation for Lookup 18 and correct the execution path rather than changing feature selection.

**Status:** IN_PROGRESS — the fixture now separates parser selection from execution; local test execution is pending. CI is excluded.



## Stage 4m — Diagnose DejaVu Latin ligature execution after parser isolation (2026-12-27)

- [x] Confirm the current TestSFNTShaperDejaVuSansGSUBRealFont first parses the selected latn GSUB ligature entries and asserts LookupList index 18 contains the expected f-f-i rule; the reported failure occurs after this parser assertion.
- [x] Trace ShapeText into applyGSUBSubstitutions, buildOpenTypeGSUBExecutionPlan, and the LookupType 4 executor. The plan merges contextual and ligature lookups by LookupList index; LookupType 4 dispatches to applyOpenTypeNestedLigatureFiltered.
- [x] Re-inspect the current executor: it matches subsequent component glyph IDs while honoring the lookup's GDEF filter, merges contiguous source clusters, and removes consumed clusters. The current user report does not yet identify which predicate prevents Lookup 18 from matching.
- [x] Enrich the existing real-font regression failure with the final shaped glyph IDs and the cmap glyph IDs for f/i, so the next local run distinguishes a changed input glyph sequence from a missed LookupType 4 dispatch. Keep the change in font_test.go; no new test file.
- [ ] Add a focused execution-boundary regression in the existing font_test.go that asserts Lookup 18 survives execution-plan construction with its rules and that applying its real parsed rules to the initial office glyph stream produces the expected ligature.
- [ ] If the isolated executor succeeds, capture the glyph IDs immediately before Lookup 18 during full shaping and identify which earlier Lookup changes the f-f-i input; correct lookup ordering or feature execution only when confirmed by the font's selected feature records.
- [ ] Obtain the user's git rev-parse --short HEAD alongside the next focused test output to ensure the failure is from current main commit 5fedff3 or a later commit.
- [ ] Run the focused real-font test and full local suite after the execution fix; CI remains excluded.

**Status:** IN_PROGRESS — FEATURE SELECTION AND REAL LIGATURE RULE ARE CONFIRMED; EXECUTION-PLAN/INPUT-GLYPH BOUNDARY IS THE REMAINING ISOLATION TARGET.

**Acceptance:** The real DejaVu Sans office run forms at least one standard ligature using selected Latin GSUB features; source text remains unchanged; lookup filtering and LookupList ordering remain conformant; the focused and full local test suites pass.


## Stage 4n — Restore Go real-font test fixture compilation (2026-12-27)

- [x] Reproduce the reported compile failure from the current main source: TestSFNTShaperGoRegularRealFont parsed each fixture but called shaper.ShapeText without declaring a shaper in that scope.
- [x] Initialize SFNTShaper with the parsed Go font inside each fixture subtest, preserving the existing per-font isolation and all shaping assertions.
- [x] Keep the correction in the existing font_test.go; no new test file and no production behavior change.
- [ ] Await user-local focused compilation/test and full-suite results before marking this regression task completed.
- [ ] Resume Stage 4m DejaVu GSUB execution diagnosis once the package compiles; do not conflate this independent test-fixture compile error with the unresolved real-font ligature failure.

**Status:** IN_PROGRESS — source correction committed; local validation pending. CI is excluded.


### Stage 4n follow-up — eliminate the unresolved identifier at the call site

- [x] Changed the Go real-font test to construct `SFNTShaper{Font: font}` directly at the `ShapeText` call, removing reliance on a separately scoped `shaper` identifier.
- [x] Verified the current `main` source contains the direct construction; this supersedes the earlier local-variable-only repair.
- [ ] User-local compile and full-suite validation pending. If the same line-level error persists, first compare local `git rev-parse HEAD` with `eea1939bab751a1681767980ffa5bfecb70a9e01` because the reported output may come from an older checkout.


### Stage 4o — Diagnose DejaVu Sans GPOS lookup bounds

- [x] Trace the real-font ShapeText failure to parseSelectedGPOSPairLookupsForScriptLanguage while validating selected Lookup subtable offsets.
- [x] Expand the error with the source LookupList index, lookup type, subtable ordinal, decoded offset, computed header end, and bounded Lookup length. This preserves strict bounds validation and avoids accepting malformed offsets without evidence.
- [ ] Await the focused DejaVu Sans test output with the expanded diagnostic to identify whether the issue is an invalid font offset or an incorrect LookupList sibling boundary.
- [ ] Fix the underlying parser/bounds calculation with a regression assertion in the existing font_test.go; keep the GSUB ffi failure as a separate follow-up once GPOS parsing proceeds.

**Status:** IN_PROGRESS — diagnostic commit pushed; local test validation pending. CI remains ignored.


### Stage 4n follow-up — remove stale local variable

- [x] Confirmed the Go real-font test already constructs SFNTShaper inline at ShapeText, leaving the earlier local `shaper` declaration unused.
- [x] Removed that stale declaration from the existing font_test.go; no test behavior or production code changed.
- [ ] Await user-local full-suite compile/test feedback. GPOS offset diagnosis from Stage 4o remains pending independently.

**Status:** IN_PROGRESS — compile hygiene correction committed; local validation pending. CI ignored.


### Stage 4p — Honor Lookup-relative GPOS payload offsets across sibling records

- [x] Trace the DejaVu Sans failure to Lookup 14, PairPos, whose subtable offset 29534 is valid relative to its owning Lookup but lies beyond the next sibling Lookup header.
- [x] Align selected GPOS parsing with the generic layout validator: bound Lookup headers by sibling starts, while resolving subtable payloads against the full LookupList region.
- [x] Preserve duplicate-offset and LookupList-bound checks; prevent subtable slices from consuming later sibling Lookup headers.
- [x] Extend the existing DejaVu Sans real-font regression to parse selected Latin GPOS lookups independently before ShapeText, covering the real Lookup 14 payload stored beyond a later sibling Lookup record.
- [ ] Await focused DejaVu Sans and full local test results before marking real-font compatibility complete.

**Status:** IN_PROGRESS — parser correction and focused real-font regression committed; local validation pending. CI is ignored.


### Stage 4q — Isolate DejaVu Sans GSUB ligature execution

- [x] Add a direct real-font execution assertion for the selected Lookup 18 f-f-i ligature before the full GSUB execution plan.
- [x] Verify the direct matcher result and full DejaVu Sans office shaping result through the user's passing full-suite report.
- [x] Keep the fixture in the existing DejaVu Sans test in font_test.go; no new test file.

**Status:** COMPLETED — user reported `go test ./... -json -timeout=300s` passed. CI is ignored.


### Stage 4r — Verify real-font GPOS PairPos effects in shaped advances

- [x] Extend the existing DejaVu Sans real-font test to require a selected Latin GPOS A/V PairPos adjustment with a non-zero first-glyph XAdvance.
- [x] Compare the shaped A advance against hmtx, legacy kern, and the selected GPOS XAdvance contributions, proving that PairPos is applied during full shaping.
- [x] Keep the regression in the existing font_test.go file; no new test file.
- [x] User-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — real-font PairPos is verified through the final shaped advance; full local suite passed. CI is ignored.

**Acceptance:** A/V GPOS PairPos is not only parsed but demonstrably contributes its non-zero XAdvance to the shaped first glyph; the focused integration test and full local suite pass.

### Stage 4s — Extend real-font GPOS coverage to mark attachment

- [x] Inspect the pinned DejaVu Sans GPOS MarkToBase lookup data and select the lowercase `a` plus combining acute U+0301 pair.
- [x] Extend the existing `TestSFNTShaperDejaVuSansGSUBRealFont` in `font_test.go` to require a selected MarkToBase lookup containing both glyphs and the matching anchor class; no new test file.
- [x] Derive expected X/Y offsets from the real base and mark anchors plus the base advance, and compare them with the complete `ShapeText` result.
- [x] Verify source-text preservation, the two-cluster base/mark sequence, and a non-zero anchor displacement.
- [x] Preserve existing GDEF LookupFlag filtering and MarkToBase execution semantics; the regression checks the real feature-selected lookup rather than bypassing filtering.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed after commit `c753df3`.

**Status:** COMPLETED — real-font MarkToBase integration regression passed the user's full local test suite. CI is ignored.

**Acceptance:** DejaVu Sans proves that a selected MarkToBase lookup is parsed and applied to a combining mark with independently derived, non-zero anchor displacement; source text and cluster integrity remain valid, and focused plus full local tests pass.

### Stage 4t — MarkToLigature coverage and real-font fixture handling

- [x] Add synthetic MarkToLigature coverage for lookup parsing, component anchor selection, and mark displacement in the existing font tests.
- [x] Add runtime discovery for a compatible real-font GSUB ligature/MarkToLigature pair in `TestSFNTShaperDejaVuSansGSUBRealFont`.
- [x] Make real-font end-to-end assertions conditional on the font actually exposing a cmap-addressable ligature and matching final-component anchor; absence of fixture data is logged rather than treated as an implementation failure.
- [x] Preserve strict assertions whenever a compatible real-font pair is discovered; do not add a test file.

**Status:** COMPLETED — synthetic coverage remains mandatory; DejaVu Sans Latin does not provide the discovered MarkToLigature fixture, so the real-font subcase is explicitly conditional. The user's earlier full-suite pass validates the prior implementation; the fixture-absence correction is awaiting the next local run. CI is ignored.

**Acceptance:** MarkToLigature behavior is covered by deterministic synthetic tests, and real-font tests assert the complete path when the selected font exposes a suitable fixture without requiring unsupported font data.
### Stage 4u — Verify GPOS MarkToMark attachment

- [x] Add runtime discovery of a cmap-addressable parent mark, child mark, and matching class anchors from a selected DejaVu Sans Latin MarkToMark lookup.
- [x] Extend the existing `TestSFNTShaperDejaVuSansGSUBRealFont` in `font_test.go` to shape a base followed by two combining marks through the full pipeline when the fixture exists; no new test file.
- [x] Independently resolve parent/child anchor coordinates and verify the child mark offset includes the parent's already-computed offset and intervening advance.
- [x] Make the real-font subcase conditional when DejaVu Sans Latin lacks a cmap-addressable MarkToMark pair; retain strict assertions if one is found.
- [x] User-reported `go test ./... -json -timeout=300s` passed after the MarkToMark duplicate short-declaration fix `1fe9f4f` and composite zero-padding fixes `11ebe79`, `c7891af`, and `f86ecd9`.

**Status:** IN_PROGRESS — MarkToMark real-font discovery and conditional end-to-end coverage committed; fixed the MarkToMark class-count comparison and lifted its anchor context/scale above the fixture conditional in `b1470d6` to make them visible throughout the remaining test body; fixed composite metric/outline parsing to accept up to three zero alignment bytes after component payloads, added padded composite metric fixtures (`11ebe79`, `c7891af`, `f86ecd9`), and removed a duplicate `fontMetrics, metricsErr :=` declaration in the MarkToMark section by reusing the test's existing font metrics (`1fe9f4f`); local validation is pending. CI is ignored.

**Acceptance:** Synthetic MarkToMark tests remain mandatory, and a real-font MarkToMark pair is fully shaped and checked when the selected font provides one, without failing solely because the fixture lacks such a pair.

### Stage 4v follow-up — align MarkToMark filtering fixtures with replacement semantics

- [x] Recalculate the synthetic MarkAttachmentType traversal expectation from parent origin + parent anchor − child anchor − intervening advance; the child's seeded (1,2) placement is replaced, not added.
- [x] Recalculate the parsed GDEF MarkToMark fixture using its encoded anchors; expected child offset is (17,36), with the filtered intermediate mark unchanged and advance preserved.
- [x] Keep both regressions in the existing font_gdef_test.go; no new test file and no production behavior change.
- [x] User reported `go test ./... -json -timeout=300s` passed with both corrected filtering expectations.

**Status:** IN_PROGRESS — corrected stale expectations; local validation pending.

### Stage 4v follow-up — verify ordered repeated PosLookupRecord execution

- [x] Confirmed contextual matching returns original cluster indices after LookupFlag filtering, and PosLookupRecords are dispatched in their encoded array order.
- [x] Added an order-sensitive regression in the existing font_gdef_test.go: two records target the same SequenceIndex, with SinglePos and MarkToMark producing distinct results when reversed.
- [x] The test checks that a later MarkToMark replaces earlier placement, while a later SinglePos adds to the already-resolved MarkToMark origin.
- [x] User reported `go test ./... -json -timeout=300s` passed after the repeated-SequenceIndex order regression.
- [x] Added cycle, maximum-depth, and late-missing-lookup rollback regressions in the existing font_gdef_test.go; no new test file.
- [x] User reported `go test ./... -json -timeout=300s` passed after cycle, depth-limit, and late-failure rollback guard regressions were added. CI results remain ignored.

**Status:** IN_PROGRESS — order regression committed; local validation pending.


### Stage 4v follow-up — contextual MarkToLigature parent dependency

- [x] Add an ordered PosLookupRecord regression that attaches a parent mark to the final ligature component, then attaches a child mark to that resolved parent.
- [x] Derive expected offsets independently from the ligature component anchor, mark anchors, and ligature advance.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [x] Obtain user-reported full-suite validation: `go test ./... -json -timeout=300s` passed.

**Status:** COMPLETED — contextual MarkToLigature → MarkToMark parent dependency regression is covered by the passing full local suite.

### Stage 4v follow-up — nested contextual LookupFlag and source-index preservation

- [x] Add a three-level dispatch regression: outer ContextPos → nested ContextPos → SinglePos.
- [x] Verify the inner LookupFlag filters an intermediate mark while backtrack matching and SequenceIndex dispatch retain original cluster indices.
- [x] Verify the inner LookupFlag is independently applied to the referenced start glyph; a filtered start becomes a clean non-match.
- [x] User reported `go test ./... -json -timeout=300s` passed after nested LookupFlag/source-index regressions were added. CI results remain ignored.

**Status:** IN_PROGRESS — nested flag/index regressions validated by the user's full-suite pass; ChainContextPos execution edge cases are next.


### Stage 4v follow-up — execute ChainContextPos backtrack/lookahead with LookupFlag filtering

- [x] Add executable ChainContextPos coverage for nearest-first backtrack order and ordered lookahead after the input sequence.
- [x] Exercise filtered marks inside backtrack and input while asserting PosLookupRecord SequenceIndex still updates the original target cluster.
- [x] Add negative regressions for reversed backtrack order and mismatched lookahead; neither may dispatch PosLookupRecords.
- [x] Obtain user-reported full-suite validation: `go test ./... -json -timeout=300s` passed. CI results remain ignored.

**Status:** COMPLETED — ChainContextPos backtrack/lookahead, LookupFlag filtering, and negative dispatch cases are covered by the passing full local suite.

### Stage 4w — Preserve aliased GPOS LangSys language tags

- [x] Trace explicit GPOS language selection and confirm that deduplicating shared LangSys offsets discarded subsequent language tags.
- [x] Preserve every LangSysRecord tag when records reference the same immutable LangSys bytes; continue rejecting partial/nested table overlaps while accepting exact aliases.
- [x] Add regression coverage for ENG/FRA records aliasing one named LangSys, with distinct default-vs-named feature selection and absent-language fallback, in the existing font_test.go.
- [x] User reported `go test ./... -json -timeout=300s` passed after the GPOS alias-preservation fix and ENG/FRA shared-LangSys regression were committed.
- [x] Full-suite validation confirms the alias handling preserves default-language fallback and does not regress existing GPOS/GSUB selection coverage; CI results remain ignored.

**Status:** COMPLETED — every LangSysRecord tag is retained even when records share the same immutable LangSys bytes; exact aliases are accepted, partial/nested overlaps remain rejected, and the user's full local suite passes.

### Stage 4x — Validate reserved fvar named-instance flags

- [x] Inspect the OpenType fvar instance record layout and confirm that the 16-bit flags field is reserved and must be zero.
- [x] Reject nonzero named-instance flags during VariationAxes parsing, before retaining any instance metadata.
- [x] Add malformed-instance regression coverage to the existing TestFontVariationAxesRejectMalformedFvarTables table; no new test file.
- [x] Obtain user-reported full-suite validation: `go test ./... -json -timeout=300s` passed. CI remains ignored.

**Status:** COMPLETED — reserved fvar named-instance flags are rejected and the malformed-table regression passes in the full local suite.

### Stage 4w correction — Model an absent default LangSys in alias regression

- [x] Trace the reported `[0]` result to the fixture: its default LangSys explicitly contained FeatureIndex 0, so an empty-selection expectation did not match the encoded table.
- [x] Correct the fixture itself by setting `defaultLangSysOffset` to zero; retain ENG/FRA expectations of `[1]` and expect no features for the empty and unmatched DEU language tags.
- [x] Obtain user-reported full-suite validation: `go test ./... -json -timeout=300s` passed.

**Status:** COMPLETED — the regression now accurately exercises named LangSys aliases without a default LangSys; selector behavior is unchanged. CI is ignored.


### Stage 4y — Apply HVAR advance-width deltas during shaping (2026-12-27)

- [x] Add bounded parsing for the OpenType HVAR 1.0 header, ItemVariationStore, and optional AdvanceWidth DeltaSetIndexMap; preserve implicit glyph-index mapping when the advance map is absent. Parse formats 0/1, repeat the final map entry for glyphs beyond mapCount, and allow exact shared map aliases while rejecting partial overlap.
- [x] Reuse fvar/avar normalization and the existing ItemVariationStore delta evaluator; validate axis-count agreement, map formats and entry widths, every explicit map entry's outer/inner index bounds, offsets, table extents, and overlapping HVAR structures before applying a delta.
- [x] Add `GlyphHorizontalMetricsWithVariations` while preserving the static `GlyphHorizontalMetrics` contract; route initial glyph advances and post-GSUB metric recomputation through the variation-aware API.
- [x] Add synthetic HVAR tests to the existing `font_test.go` for default coordinates, positive/negative deltas, explicit/implicit mappings, format 0/1 maps, repeated final map entries, out-of-range indices, malformed offsets/entry formats, and unchanged static-font behavior. Extend the existing GSUB→GPOS pipeline regression to verify HVAR-adjusted advances after both SingleSubst and ReverseChainSingleSubst. No new test file.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed after the HVAR implementation and regression tests were committed.

**Status:** COMPLETED — HVAR parsing, variation-aware horizontal metrics, and initial/post-GSUB shaping integration are covered by synthetic regressions; the user reports the full local suite passes. CI is ignored.

**Acceptance:** HVAR advance-width deltas affect initial and post-GSUB shaped advances at requested normalized coordinates; explicit and implicit mapping behavior and malformed-table rejection are covered; fonts without HVAR and the existing static metrics API remain unchanged; focused and full local tests pass. CI is ignored.


### Stage 4z — Apply VVAR vertical metric variations (2026-12-27)

- [x] Parse VVAR 1.0's ItemVariationStore and AdvanceHeight, TopSideBearing, BottomSideBearing, and VerticalOrigin DeltaSetIndexMaps; reuse the bounded DeltaSetIndexMap and ItemVariationStore helpers introduced for HVAR.
- [x] Validate VVAR offsets, table extents, axis count, map encodings, all explicit delta-set references, and overlapping structures before applying any variation.
- [x] Add variation-aware vertical metric and vertical-origin APIs while preserving GlyphVerticalMetrics and GlyphVerticalOriginY static behavior.
- [x] Apply VVAR advance-height and top-side-bearing deltas to vertical glyph metrics; apply vertical-origin deltas to VORG-based origins. Parse and validate the bottom-side-bearing map for consumers with glyph bounds.
- [x] Add synthetic VVAR regressions in the existing font_test.go for positive/negative deltas, explicit/implicit maps, final-entry fallback, origin adjustment, malformed offsets and indices, and no-VVAR compatibility. Do not add a new test file.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed after VVAR implementation and regression tests were committed.

**Status:** COMPLETED — VVAR 1.0 parsing, all four map validations, variation-aware vertical metrics, and VORG vertical-origin adjustment are covered by synthetic regressions; the user reports the full local suite passes. CI is ignored.

**Acceptance:** VVAR variation deltas are evaluated at fvar/avar-normalized coordinates; vertical advance, top side bearing, and VORG vertical origin are adjusted correctly; all four VVAR maps are structurally validated; existing static vertical metric APIs and fonts without VVAR remain unchanged. CI is ignored.


### Stage 40 — Apply MVAR global font metric variations (2026-12-27)

- [x] Parse MVAR 1.0 header, value-record array, and ItemVariationStore with strict version, reserved-field, record-size/count, offset, and extent validation.
- [x] Validate sorted unique ValueTags and every ValueRecord outer/inner VariationIndex against the ItemVariationStore; preserve unknown valid tags for forward compatibility.
- [x] Reuse fvar/avar coordinate normalization and the shared ItemVariationStore delta evaluator.
- [x] Add FontMetricsWithVariations while preserving Metrics; apply `hasc`, `hdsc`, and `hlgp` to OS/2 typographic ascender, descender, and line gap with signed-range validation (not hhea-derived horizontal metrics).
- [x] Add synthetic MVAR regressions in existing font_test.go for positive/negative deltas, unknown tags, multiple value records, extended record sizes, axis mismatch, invalid indices/offsets/record sizes, and fonts without MVAR. Do not add a new test file.
- [x] Obtain user-reported focused and full local validation: go test ./... -json -timeout=300s passed after MVAR implementation and regression tests were committed. CI remains ignored.

**Status:** COMPLETED — MVAR 1.0 parsing, sorted record validation, normalized delta evaluation, and variation-aware horizontal global metrics are covered by synthetic regressions; the user reports the full local suite passes. CI is ignored.

**Acceptance:** MVAR global horizontal metrics reflect normalized variation coordinates; unknown valid records remain parseable; malformed records and references are rejected; Metrics and fonts without MVAR retain static behavior. CI is ignored.

### Stage 41 — Apply MVAR deltas to OS/2 global metrics (2026-12-27)

- [x] Extend the variation-aware global metrics result with OS/2 typographic ascender/descender/line gap and Windows ascent/descent, applying the standard `hasc`, `hdsc`, `hlgp`, `hcla`, and `hcld` tags.
- [x] Apply xhgt and cpht to OS/2 version 2+ x-height and cap-height fields, preserving whether those optional metrics are present.
- [x] Validate OS/2 version-dependent lengths and signed/unsigned metric ranges; leave the static Metrics API and original font tables unchanged.
- [x] Add synthetic MVAR/OS2 coverage in existing font_test.go for positive/negative deltas, absent OS/2, older OS/2 versions, malformed lengths, and range overflow. Do not add a new test file.
- [x] Obtain user-reported focused and full local validation: go test ./... -json -timeout=300s passed after Stage 41 implementation and regression tests were committed. CI remains ignored.

**Status:** COMPLETED — OS/2 typographic, Windows, x-height, and cap-height MVAR deltas, version-aware field availability, malformed-table checks, and range validation are covered by synthetic regressions; the user reports the full local suite passes. CI is ignored.

### Stage 42 — Apply MVAR deltas to vertical global metrics (2026-12-27)

- [x] Parse vhea 1.0 global ascender, descender, and line-gap fields with strict version and table-length validation.
- [x] Extend VariableFontMetrics with explicit vertical-metric availability and apply vasc, vdsc, and vlgp using normalized MVAR coordinates and signed-range validation.
- [x] Preserve behavior when vhea is absent and keep the static Metrics API and original vhea bytes unchanged.
- [x] Add synthetic regressions in existing font_test.go for positive/negative vertical deltas, absent vhea, truncated vhea, unsupported versions, and signed-range overflow. Do not add a new test file.
- [x] Obtain user-reported focused and full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — vhea global metrics reflect vasc/vdsc/vlgp at normalized coordinates; malformed vhea tables and out-of-range adjusted metrics are rejected; fonts without vhea retain explicit unavailable state; static metrics remain unchanged. The user reports the full local suite passes. CI is ignored.

**Acceptance:** vhea global metrics reflect vasc/vdsc/vlgp at normalized coordinates; malformed vhea tables and out-of-range adjusted metrics are rejected; fonts without vhea retain explicit unavailable state; static metrics remain unchanged. CI is ignored.

### Stage 43 — Apply remaining OS/2 MVAR subscript, superscript, and strikeout metrics (2026-12-27)

- [x] Extend `VariableFontMetrics` with explicit availability and fractional values for OS/2 subscript/superscript sizes and offsets plus strikeout size/position.
- [x] Parse the ten corresponding signed OS/2 fields from the existing validated version-0+ OS/2 header without changing static APIs or source table bytes.
- [x] Apply MVAR tags `sbxs`, `sbys`, `sbxo`, `sbyo`, `spxs`, `spys`, `spxo`, `spyo`, `strs`, and `stro` only when OS/2 metrics are present; reject non-finite or signed-16-bit overflow results.
- [x] Add positive/negative delta coverage and strikeout signed-overflow coverage to the existing `font_test.go`; do not add a new test file.
- [x] Obtain user-reported focused and full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — all ten OS/2 subscript, superscript, and strikeout MVAR tags are applied in normalized variation space; signed-range overflow is rejected; static metrics and fonts without OS/2 remain unchanged. The user reports the full local suite passes. CI is ignored.

**Acceptance:** All ten MVAR tags adjust the corresponding OS/2 fields in normalized variation space; signed-range overflow is rejected; static metrics and fonts without OS/2 remain unchanged; focused and full local tests pass. CI is ignored.

### Stage 44 — Complete MVAR caret and underline metrics; correct clipping tags (2026-12-27)

- [x] Expose and parse hhea caret slope rise/run and offset, and apply `hcrs`, `hcrn`, and `hcof` when hhea is present.
- [x] Expose and parse vhea caret slope rise/run and offset, and apply `vcrs`, `vcrn`, and `vcof` when vhea is present.
- [x] Parse post underline position/thickness and apply `undo` and `unds` when post is present.
- [x] Correct Windows clipping metric tags from non-standard `wasc`/`wdsc` to the OpenType-defined `hcla`/`hcld`; update sorted MVAR fixtures and overflow coverage.
- [x] Add positive/negative caret and underline regressions plus malformed hhea/post table tests in existing `font_test.go`.
- [x] Obtain user-reported focused and full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27.

**Status:** COMPLETED — caret, underline, and clipping metric MVAR support is implemented and the user reports the full local test suite passes. CI is ignored.

**Acceptance:** All six caret tags and both underline tags update their corresponding hhea/vhea/post metrics; malformed tables and signed-range overflow are rejected; OS/2 clipping values use standard hcla/hcld tags; static APIs remain unchanged. CI is ignored.

### Stage 45 — Apply MVAR gasp range variations (2026-12-27)

- [x] Parse and expose GASP version 0/1 rangeMaxPPEM entries and behavior flags with strict count, extent, ordering, behavior-bit, and final-sentinel validation.
- [x] Apply MVAR tags `gsp0` through `gsp9` to matching non-final GASP ranges, preserving fractional normalized deltas and behavior flags.
- [x] Reject GASP MVAR records without a GASP table, records targeting absent/final ranges, adjusted thresholds outside the finite uint16 range, and thresholds that cease to be strictly increasing.
- [x] Add ten-tag positive/negative/fractional coverage, unchanged final sentinel and behavior flags, absent-table/range and overflow/order regressions, malformed-table cases, and no-MVAR preservation tests in existing `font_test.go`.
- [x] Preserve the OS/2 clipping-tag fixture's intended inner indices 7/8 and expand its variation store to nine entries, so every ValueRecord resolves even though the fixture font omits the OS/2 table.
- [x] Require exact GASP table extent and cover trailing-byte rejection.
- [x] Obtain user-reported focused and full local validation: `go test ./... -json -timeout=300s` passed after the final fixture and GASP extent fixes on 2026-12-27. CI remains ignored.

**Status:** COMPLETED — GASP range thresholds are varied through `gsp0`–`gsp9`; the final sentinel and behavior flags remain fixed; malformed tables and invalid targets are rejected. The user reports the full local suite passes. CI is ignored.

**Acceptance:** GASP ranges reflect normalized MVAR deltas only for existing non-final entries; the final 0xFFFF sentinel and behavior flags remain unchanged; thresholds remain strictly increasing and within range; malformed tables and invalid MVAR targets are rejected; static GASP tables remain unchanged without MVAR. CI is ignored.

**Acceptance:** All listed OS/2 metrics use normalized MVAR deltas when their corresponding fields exist; absent/version-inapplicable fields remain explicitly unavailable; malformed OS/2 data and out-of-range adjusted values are rejected; static font metrics remain unchanged. CI is ignored.


### Stage 46 — Accept valid empty MVAR tables (2026-12-27)

- [x] Follow the OpenType MVAR rule that a zero `valueRecordCount` requires `itemVariationStoreOffset == 0` and has no ItemVariationStore to parse.
- [x] Require a nonzero `valueRecordSize`; require the full eight-byte ValueRecord layout only when records are present.
- [x] Make absent ValueRecords evaluate as zero deltas while still rejecting a missing ItemVariationStore when a record actually references one.
- [x] Add parser regressions for valid empty tables, nonzero store offsets with zero records, zero store offsets with records, and variation-aware metrics using an empty MVAR; keep tests in existing `font_test.go`.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27. CI remains ignored.

**Status:** COMPLETED — valid zero-record MVAR tables are accepted without an ItemVariationStore and leave metrics unchanged; invalid offset combinations are rejected; ordinary MVAR records continue to require and evaluate a valid store. The user reports the full local suite passes. CI is ignored.


### Stage 47 — Honor MVAR private-use ValueTags (2026-12-27)

- [x] Enumerate the standardized OpenType MVAR ValueTags implemented by the metrics pipeline.
- [x] Ignore unknown private-use tags matching the required four-byte syntax: first character A–Z, remaining characters A–Z or 0–9.
- [x] Reject unknown non-private tags and malformed private-use tag syntax rather than interpreting them as standardized metrics.
- [x] Skip delta-set index validation for ignored private-use records, whose semantics and variation data are not consumed by this implementation; continue validating every recognized standardized record.
- [x] Add regression tests for ignored private-use tags with sentinel indices and rejection of malformed/non-private unknown tags in existing `font_test.go`.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27. CI remains ignored.

**Status:** COMPLETED — standardized MVAR tags continue to resolve and validate delta sets; unknown private-use tags are ignored per the OpenType specification; unknown non-private tags are rejected. The user reports the full local suite passes. CI is ignored.


### Stage 48 — Forward-compatible MVAR records and tag registry (2026-12-27)

- [x] Accept future MVAR minor versions while requiring the supported major version 1.
- [x] Continue requiring a nonzero ValueRecordSize and at least the base eight-byte record; skip compatible extension bytes using ValueRecordSize.
- [x] Verify extension bytes do not affect base delta-set lookup and a future minor version can be parsed.
- [x] Add an explicit regression for duplicate ValueTags, which must fail the strict binary-order requirement.
- [x] Add registry tests covering all standardized tags currently supported and private-use classification boundaries.
- [x] Obtain user-reported full local validation: `go test ./... -json -timeout=300s` passed on 2026-12-27. CI remains ignored.
- [x] Correct legacy metric fixtures: remove the obsolete unknown `zzzz` record and replace unsupported `tasc`/`tdsc`/`tlgp` fixture entries with no synthetic records; preserve unused delta rows required by the existing index layout.

**Status:** COMPLETED — forward-compatible MVAR record sizing, minor-version handling, duplicate-tag rejection, and standard/private tag registry regressions pass the user's full local suite.

**Acceptance:** MVAR major version 1 tables with compatible minor-version extensions parse without misreading ValueRecords; malformed duplicate tags are rejected; all currently implemented standard tags remain classified as standard. CI is ignored.

## Stage 61 — Reconcile zero-straddling VariationRegion boundary report (2026-12-27)

- [x] Compare the reported failing tuple `Start=-1, Peak=0.5, End=1, coordinate=1` with the current `variationRegionScalar` rule introduced in Stage 57.
- [x] Confirm that a non-zero-peak support whose start/end straddle zero is intentionally ignored for that axis, so its scalar contribution is 1 even at either endpoint; the reported expected value 0 is inconsistent with this rule.
- [x] Preserve production behavior and add an explicit end-boundary regression beside the existing zero-coordinate ignored-axis case in `TestOpenTypeVariationRegionScalarAndDeltaEvaluation`.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation after syncing the latest `main`. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing the boundary regression commit.

**Acceptance:** zero-straddling non-zero-peak axes contribute scalar 1 at interior and boundary coordinates; valid one-sided support boundaries still contribute zero; full local suite passed per user feedback.

## Stage 62 — Bound ItemVariationData overlap validation cost (2026-12-27)

- [x] Audit ItemVariationStore parsing for adversarial input complexity; found a nested scan over all previously decoded ItemVariationData ranges, yielding O(n²) comparisons for up to 65,535 subtables.
- [x] Replace incremental pairwise overlap scans with one range sort and adjacent-interval validation, preserving overlap rejection and allowing arbitrary offset-table order.
- [x] Add a 4,096-entry reverse-ordered, physically non-overlapping ItemVariationData regression to the existing `TestOpenTypeItemVariationStoreRejectsOverlappingSubtables` test group.
- [x] Keep the implementation in `font_variations.go` and coverage in the existing `font_test.go`; no new files.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing the parser optimization and 4,096-entry regression.

**Acceptance:** valid ItemVariationData subtables in arbitrary offset order are accepted; any overlapping pair remains rejected; range validation is O(n log n) rather than O(n²); full local test suite passed per user feedback.

## Stage 63 — Bound ItemVariationStore decoded allocation costs (2026-12-27)

- [x] Audit parser allocations against encoded input size; identified that many ItemVariationData records can each declare up to 65,535 empty delta rows, causing large `[][]int32` allocations from a tiny input.
- [x] Add a cumulative decoded-value budget that accounts for row headers, region-index entries, and delta cells before allocating each ItemVariationData record.
- [x] Reject stores that exceed the explicit 1,048,576-value budget with a stable parser error; keep all parsing changes in `font_variations.go`.
- [x] Add a regression using 17 repeated tiny subtable offsets with 65,535 empty rows each to prove oversized decoded allocations are rejected before unbounded growth.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing the decoded allocation budget.

**Acceptance:** ordinary stores within the decoded-value budget continue to parse; hostile stores cannot amplify a tiny encoded input into unbounded row/index/delta allocations; full local suite passed per user feedback. CI is ignored.

## Stage 64 — Include VariationRegion allocations in the decoded-value budget (2026-12-27)

- [x] Extend the ItemVariationStore decoded-value accounting to include the top-level region records, each region's axis slice, and the Data/range bookkeeping slices before allocating them.
- [x] Reuse the existing 1,048,576-value cap so the same resource policy covers both delta rows and VariationRegion dimensions.
- [x] Add a regression with 16,132 regions and 64 axes (a valid-size encoded region list whose decoded axis slices exceed the budget) to prove rejection occurs before allocation.
- [x] Keep code in `font_variations.go` and tests in `font_test.go`; no new test files.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing the region/axis allocation budget.

**Acceptance:** all ItemVariationStore-owned decoded slices are covered by a cumulative allocation budget before allocation; ordinary valid stores remain accepted; full local suite passed per user feedback. CI is ignored.

## Stage 65 — Validate MVAR ValueTags before decoding the variation store (2026-12-27)

- [x] Move ValueTag ordering and supported/private-tag validation ahead of ItemVariationStore parsing, avoiding expensive store decoding for malformed MVAR metadata.
- [x] Preserve forward-compatible private-use tags and the existing strict sorted/unique ValueTag requirement.
- [x] Build the known-record map only after the store has passed structural validation; private-use records do not consume map entries.
- [x] Add a regression combining an unsupported public ValueTag with a malformed store and assert the metadata error is returned first.
- [x] Keep implementation in `font_mvar.go` and regression coverage in the existing `font_test.go`; no new test files.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing early MVAR ValueTag validation.

**Acceptance:** malformed MVAR ValueTags are rejected before ItemVariationStore decoding; valid standard/private tags and valid delta references retain their behavior; full local suite passed per user feedback. CI is ignored.

## Stage 66 — Validate HVAR/VVAR maps before decoding their variation stores (2026-12-27)

- [x] Parse and structurally validate each non-zero HVAR/VVAR DeltaSetIndexMap before decoding the potentially larger ItemVariationStore.
- [x] Preserve post-decode axis-count and delta-set reference checks, and perform final range-overlap checks after the store extent is known.
- [x] Add HVAR and VVAR regressions where both the map and store are malformed, asserting that the map error is reported first.
- [x] Keep implementation in `font_hvar.go` / `font_vvar.go` and tests in existing `font_test.go`; no new test files.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing HVAR/VVAR map pre-validation.

**Acceptance:** malformed HVAR/VVAR maps are rejected before ItemVariationStore decoding; valid maps, shared maps, overlap checks, axis counts and delta references retain their behavior; full local suite passed per user feedback. CI is ignored.

## Stage 67 — Validate avar 2.0 axis maps before decoding the variation store (2026-12-27)

- [x] Decode and validate the avar 2.0 DeltaSetIndexMap before parsing the potentially larger ItemVariationStore, regardless of physical table ordering.
- [x] Preserve both map-before-store and store-before-map layouts, including complete extent overlap rejection after the store extent is known.
- [x] Add a regression combining an invalid axis map with a malformed store in the store-before-map layout and assert that the map error is reported first.
- [x] Keep implementation in `font_variations.go` and regression coverage in existing `font_test.go`; no new test files.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing avar 2.0 map pre-validation.

**Acceptance:** malformed avar 2.0 maps are rejected before ItemVariationStore decoding; both legal physical layouts and overlap checks remain supported; full local suite passes. CI is ignored.

## Stage 68 — Preflight ItemVariationData extents before decoded allocations (2026-12-27)

- [x] Preflight every ItemVariationData offset, header, region-index array, and delta-row byte extent before allocating VariationRegion axis slices or delta rows.
- [x] Reject ItemVariationData ranges that overlap the VariationRegionList or another ItemVariationData subtable before decoding.
- [x] Keep O(n log n) range validation and preserve unsorted-but-disjoint physical subtable layouts.
- [x] Strengthen existing overlap regressions to assert the specific preflight overlap errors; keep all tests in `font_test.go`.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing this stage. CI is ignored.

**Status:** COMPLETED — the user reported `go test ./... -json -timeout=300s` passed after syncing ItemVariationData range preflight.

**Acceptance:** malformed overlapping/truncated data subtables are rejected before decoded region/delta allocations; valid out-of-order non-overlapping subtables and decoded-value budgets remain supported; full local suite passes. CI is ignored.

## Stage 69 — Preflight ItemVariationStore decoded budgets and region references (2026-12-27)

- [x] Validate every ItemVariationData region index before allocating decoded VariationRegion axis slices or delta rows.
- [x] Accumulate the complete decoded-value budget during the structural preflight, before any large decoded region/delta allocations.
- [x] Preserve the existing decoded-value cap and reject malformed region references with a specific error.
- [x] Strengthen the existing malformed-store regression in `font_test.go`; no new test files.
- [x] Correct regression fixtures so truncated region-list overlap is detected before header interpretation, and budget exhaustion is tested with distinct non-overlapping subtables.
- [x] User reported `go test ./... -json -timeout=300s` passed after syncing current `main`. CI is ignored.
- [x] Compare the reported `data_overlaps_region_list` failure with current `main`: commit `5a4c0318` adds a six-byte header-range overlap check before reading ItemVariationData fields; the checked-in regression fixture has its offset inside the VariationRegionList and must return the overlap diagnostic before region-index parsing.
- [ ] If the same failure reproduces at or after commit `5a4c0318`, capture the exact checked-out source around the preflight and the failing fixture before changing parser behavior.

**Status:** COMPLETED — after syncing current `main`, the user reports the full local test suite passes. The previously reported overlap diagnostic was consistent with a stale or mismatched local revision; no duplicate parser change was necessary.

**Acceptance:** the user's checkout is confirmed at or after `5a4c0318`; the overlap fixture returns `overlaps VariationRegionList` before index decoding; malformed region references and aggregate decoded-budget overflows remain rejected before decoded allocations; full local suite passes. CI is ignored.

## Stage 70 — Establish bounded OpenType gvar structural parsing (2026-12-27)

- [x] Parse and validate the 1.0 `gvar` header against the font's `fvar` axis count and `maxp` glyph count; add a FontContainer validation path that also requires TrueType `glyf`/`loca` companions.
- [x] Validate short/long glyph-data offset arrays, monotonic ranges, shared-tuple extents, and non-overlapping top-level regions before decoding tuple headers.
- [x] Decode shared peak tuples and per-glyph tuple headers, including embedded peaks and intermediate start/end tuples; reject reserved bits and invalid shared-tuple references.
- [x] Bound shared tuple and tuple-header allocations and validate serialized-data extents; parse per-glyph records on demand rather than eagerly decoding every glyph.
- [x] Add valid and malformed synthetic fixtures to the existing `font_test.go`; do not add a separate test file.
- [x] Keep this stage structural only: do not claim that glyph deltas are applied to outlines until packed point/delta decoding and IUP interpolation are implemented.
- [x] Commit the parser, bounded payload handling, synthetic regression coverage, and FontContainer companion-table checks directly to `main` (`28ac3d9a`, `e6abadfc`, `238f6c9d`, `2e73a463`, `334408f3`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED — bounded directory and tuple-header parsing and FontContainer companion-table validation are committed; user-local full-suite validation passed. Packed point/delta decoding, IUP interpolation, and outline application remain follow-up work. No variation deltas are applied by this stage.

**Specification reference:** [OpenType gvar table](https://learn.microsoft.com/en-us/typography/opentype/spec/gvar) and [common tuple variation formats](https://learn.microsoft.com/en-us/typography/opentype/spec/otvarcommonformats).

**Acceptance:** valid `gvar` headers and tuple descriptors are decoded lazily with checked extents; malformed offsets, reserved flags, tuple indices, and coordinate tuples are rejected without oversized allocations; the full local test suite passes. CI is ignored.

## Stage 71 — Decode bounded gvar packed point numbers and delta runs (2026-12-27)

- [x] Implement packed point-number decoding, including the all-points sentinel, byte/word run selection, cumulative point indices, and strict glyph-point bounds.
- [x] Implement packed delta decoding for zero, signed-byte, and signed-word runs with exact output counts and truncation checks.
- [x] Enforce per-call decoded-value budgets before allocation and reject invalid run encodings.
- [x] Add valid boundary and malformed-run fixtures to the existing `font_test.go`; do not add a new test file.
- [x] Keep tuple-to-outline application and IUP interpolation out of scope until tuple payload boundaries and point domains are wired end-to-end.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** COMPLETED — packed point and delta primitives are committed and the user-local full suite passed; tuple payload integration and IUP/outline application remain follow-up work.

**Acceptance:** packed point lists and delta runs decode deterministically with bounded allocations, exact consumed-byte reporting, and rejection of truncated or out-of-range streams; the full local suite passes. CI is ignored.

## Stage 72 — Decode gvar glyph tuple payloads end to end (2026-12-27)

- [x] Decode the optional shared packed-point-number stream once per glyph and reuse its point domain for tuples that do not declare private points.
- [x] Decode private point-number streams per tuple; treat the all-points sentinel and the absence of any point-number stream according to gvar semantics.
- [x] Decode X and Y packed delta streams independently within each tuple's declared `variationDataSize`, requiring exact payload consumption.
- [x] Preserve tuple peak/intermediate-region metadata and expose decoded point domains and deltas as a structured result for later scalar/IUP processing.
- [x] Bound aggregate decoded point and delta allocations across all tuples in a glyph; avoid copying shared point lists and tuple coordinate metadata.
- [x] Add shared/private/all-points, multiple-tuple, signed-delta, truncation, out-of-domain and trailing-payload regressions to existing `font_test.go`; no new test file.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation. CI is ignored.

**Status:** IMPLEMENTED — shared/private/all-points tuple payload decoding, exact per-tuple X/Y delta boundaries, aggregate allocation limits, and alignment-padding handling are committed with regression coverage. Local validation exposed malformed test Run Control bytes in the packed-point and implicit/all-points fixtures; those fixtures have been corrected without weakening production decoder checks. Awaiting rerun. Tuple scalar evaluation, IUP interpolation, and outline application remain separate stages.

**Acceptance:** each tuple returns its exact point domain and X/Y deltas without crossing tuple boundaries; malformed or over-budget payloads are rejected; the full local test suite passes. CI is ignored.

## Stage 73 — Evaluate gvar tuple variation scalars (2026-12-28)

- [x] Implement normalized-coordinate scalar evaluation for ordinary peak tuples, including zero-peak axes and sign/magnitude interpolation.
- [x] Implement intermediate-region scalar evaluation using start/peak/end coordinates and strict dimensional/range validation.
- [x] Reject non-finite or out-of-range normalized coordinates and malformed tuple coordinate metadata.
- [x] Add multi-axis, positive/negative, zero-peak, intermediate-boundary, and malformed-input tests to existing `font_test.go`; do not add a new test file.
- [x] Keep sparse-point IUP interpolation and glyph outline mutation out of scope until scalar behavior is independently validated.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation. User reported the complete suite passed on 2026-12-28; CI is ignored.

**Status:** VALIDATED — user reported `go test ./... -json -timeout=300s` passed on 2026-12-28. Ordinary and intermediate tuple scalar evaluation follows the OpenType scalar rules: ordinary coordinates outside the zero-to-peak interval yield zero, and zero-peak axes are ignored. Intermediate-region ordering and invalid cross-origin regions are checked. The latest local feedback exposed two remaining inconsistent test fixtures, not production defects: the ordinary multi-axis case placed its second coordinate beyond the negative peak (now changed to an in-range coordinate, with the product expectation corrected to `0.25`), and the decoded intermediate tuple used a region crossing zero (now changed to a valid `[0.25, 0.5, 1]` support region). Corrected in commit `bb83def8`; confirmed by user-local `go test ./... -json -timeout=300s` passing on 2026-12-28. Stage 72 fixture corrections remain committed in `6c1814d1`. The subsequent local failure identified one remaining assertion-coordinate mismatch: the decoded tuple's support starts at `0.25`, but the fixture evaluated it at `0`, outside the region while expecting `0.5`. Corrected the evaluation coordinate to `0.375` (halfway from start `0.25` to peak `0.5`) in commit `4472028f`; production scalar logic is unchanged. User-local full-suite validation subsequently passed on 2026-12-28.

**Acceptance:** tuple scalars match OpenType peak and intermediate-region rules across axes, remain in [0,1], and reject malformed coordinates; full local suite passes. CI is ignored.


## Stage 74 — Implement contour-level gvar IUP interpolation (2026-12-28)

- [x] Add a bounded, contour-local IUP interpolation primitive for one coordinate axis; it accepts parallel original-coordinate, delta, and touched-point slices.
- [x] Implement the OpenType no-reference and single-reference cases, cyclic interpolation between consecutive touched points, endpoint clamping, and descending-coordinate handling.
- [x] Keep interpolation isolated to one contour so points are never interpolated across contour boundaries; the caller must invoke it independently for X and Y.
- [x] Add focused coverage to the existing `font_test.go` for no touched points, one touched point, linear interpolation, endpoint clamping, descending coordinates, cyclic intervals, and mismatched inputs.
- [x] Integrate the primitive with decoded tuple point-number/delta payloads and simple-glyph contour point domains; interpolate each contour independently and preserve the four phantom-point deltas only when explicitly supplied.
- [x] Add tuple-expansion tests for independent contours, all-points tuples, sparse phantom-point deltas, and invalid point indices.
- [x] Integrate expanded tuple deltas into non-mutating simple-glyph outline generation; weight each tuple by its support scalar, accumulate deltas, and apply rounded coordinates with safe-range checks.
- [x] Retain the four weighted phantom-point deltas alongside the varied simple outline so metric APIs can consume the same decoded tuple result.
- [x] Derive horizontal advance width and left side bearing from pp1/pp2 plus the base/varied outline xMin values when HVAR is absent.
- [x] Derive vertical advance height and top side bearing from pp3/pp4 plus the base/varied outline yMax values when VVAR is absent.
- [x] Keep HVAR/VVAR authoritative when present; add end-to-end synthetic glyf/gvar coverage for both fallback and dedicated-table precedence.
- [x] Validate tuple accumulation-before-rounding, positive/negative half-unit rounding, phantom-only empty glyphs, and final-coordinate overflow rejection in focused regression tests.
- [x] Apply pp1/pp3 bearing deltas to empty glyphs using their zero-sized origin bounds; reject a variation that changes outline emptiness.
- [x] User confirmed `go test ./... -json -timeout=300s` passed on 2026-12-28 after the GVAR phantom-metric overflow and VVAR mapping regression fixes. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — contour-local interpolation is wired into bounded tuple expansion and tuple deltas are scalar-weighted, accumulated, rounded, and applied to a copied simple-glyph outline through `SimpleGlyphOutlineAtVariation`. The same tuple application now returns all four accumulated phantom-point deltas. When HVAR/VVAR is absent, the horizontal metric API derives advance width from pp2−pp1 and left side bearing from the varied xMin/pp1; the vertical metric API derives advance height from pp3−pp4 and top side bearing from pp3/varied yMax. HVAR and VVAR remain authoritative when present. Focused helper tests and an end-to-end synthetic TrueType font fixture cover both metric directions, varied outline points, empty-outline behavior, invalid metric ranges, and HVAR/VVAR precedence. Focused edge coverage now verifies accumulation before rounding, symmetric positive/negative half-unit rounding, phantom-only empty glyphs, empty-glyph bearing changes, and final-coordinate overflow rejection. Remaining work is broader cross-font/OpenType reference comparison and composite-glyph GVAR application, tracked as the next stage. CI results are ignored.

**Acceptance:** sparse tuple deltas are expanded independently per contour and per axis, phantom points are handled outside contour interpolation, malformed input is rejected, and end-to-end variable glyph outlines match expected deltas; full local suite passes. CI is ignored.


## Stage 61 — Correct GVAR phantom-metric overflow and VVAR precedence fixtures (2026-12-28)

- [x] Trace `TestOpenTypeGvarPhantomMetricsRejectInvalidResults`: the previous horizontal case varied pp2 only, which changes advance but leaves the maximum int16 left bearing unchanged; it did not actually construct a bearing overflow.
- [x] Change the regression input to move pp1 left by one design unit while retaining pp2 movement, making the adjusted bearing exceed 32767 and exercising the intended rejection path.
- [x] Trace `TestGlyphMetricsWithHVARAndVVARPreferDedicatedVariationTables`: its VVAR fixture left the top-side-bearing DeltaSetIndexMap absent, which correctly invokes implicit glyph mapping and reuses the same nonzero delta as the advance map.
- [x] Give the VVAR fixture an explicit top-side-bearing map to a zero-delta row, retaining a nonzero advance delta; this makes the test verify dedicated VVAR metrics are authoritative over GVAR phantom metrics without relying on an incorrect implicit-map expectation.
- [x] Keep both regressions in the existing `font_test.go`; no new test file.
- [x] Commit the fixture corrections directly to `main` (`68bd3321`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation after syncing the latest `main`; inspect any remaining failures. CI is ignored.

**Status:** IN_PROGRESS — both reported failures have been traced to invalid regression inputs and corrected; full-suite local validation is pending.

**Acceptance:** The horizontal phantom-metric test genuinely produces an out-of-range bearing and is rejected; VVAR explicitly maps its top-side-bearing delta independently from its advance delta and remains authoritative over GVAR; the full local test suite passes. CI is ignored.


## Stage 62 — Make GVAR overflow and VVAR map regressions unambiguous (2026-12-28)

- [x] Revisit the repeated local failures against the committed Stage 61 fixtures rather than assuming the first correction was sufficient.
- [x] Strengthen the horizontal overflow case: keep the base outline at x=0, move the varied outline minimum to x=1, and use zero pp1 delta. This directly computes bearing 32768 from a base bearing of 32767, independently of phantom-array literal interpretation.
- [x] Correct the VVAR Top Side Bearing DeltaSetIndexMap byte stream. The prior six-byte stream encoded a one-byte map entry of zero followed by an unused trailing byte; the parser therefore selected implicit-like delta set (0,0), yielding +100. The corrected five-byte stream encodes one entry with inner index 1, selecting the zero-delta row.
- [x] Keep both cases in the existing `font_test.go`; no new test file.
- [x] Commit the strengthened fixtures directly to `main` (`404ea95e`).
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation against this exact commit and address any subsequent failures. CI is ignored.

**Status:** IN_PROGRESS — both fixture defects are corrected at the byte/geometry level; local full-suite validation remains pending.

**Acceptance:** The horizontal test derives 32768 from the actual varied outline bound and is rejected; the VVAR TSB map decodes to outer=0, inner=1 and selects a zero delta while advance remains +100; full local tests pass. CI is ignored.


## Stage 63 — Isolate VVAR top-side-bearing map selection (2026-12-28)

- [x] Re-check the persistent (1000, 130) result against the current main implementation and the actual VVAR header/map layout.
- [x] Replace the compact one-byte DeltaSetIndexMap entry in the precedence regression with an explicit two-byte entry (entryFormat=0x10, packed value 0x0001) selecting outer=0, inner=1.
- [x] Add direct assertions that the parsed VVAR TSB map selects (0,1) and that evaluating that mapped delta at the requested normalized coordinates returns zero. These assertions distinguish fixture/offset decoding from the metric-precedence path.
- [x] Keep the diagnostic assertions in the existing font_test.go; no new test file.
- [x] Commit directly to main (8ad91058).
- [x] User confirmed local `go test ./... -json -timeout=300s` passes against the updated main commit. The explicit map and zero-delta assertions, plus final VVAR metrics assertion, all pass. CI results remain ignored.

**Status:** COMPLETED — local full-suite validation passed.

**Acceptance:** Parsed VVAR TSB mapping is exactly (outer=0, inner=1), its evaluated delta is zero, VVAR returns the unchanged 30-unit bearing while applying the +100 advance delta, and the full local suite passes. CI is ignored.


## Stage 75 — Apply gvar tuple deltas to composite glyph components (2026-12-28)

- [x] Add an independent serialized component-record model preserving component order, child glyph ID, transform matrix, signed XY arguments versus unsigned point-attachment indices, and instruction payload boundaries.
- [x] Add a bounded composite point-domain expander for component pseudo-points plus four phantom points; validate all-points lengths, sparse point ordering/ranges, component limits, and packed point-domain limits. Keep sparse component pseudo-points untouched rather than applying contour IUP.
- [x] Add weighted tuple accumulation with one final rounding pass for the complete component-plus-phantom domain; retain the point-domain result so callers can apply component offsets and metrics consistently.
- [x] Add a translation helper that applies component pseudo-point deltas after XY offset scaling/grid rounding or after point-attachment translation, in parent coordinates; keep sparse component points out of contour IUP.
- [x] Wire the weighted tuple deltas into recursive composite outline expansion through a new `GlyphOutlineAtVariation` entry point; apply each component pseudo-point delta after base XY offset scaling/grid rounding or after point-attachment translation.
- [x] Add end-to-end synthetic variable-font fixtures for component deltas, nested composites, point attachment, and phantom metrics; validate exact OpenType ordering in Stages 76–78.
- [x] Propagate variation coordinates recursively to child glyphs; preserve point-to-point attachment, scaled/unscaled offsets, and grid rounding while applying the parent component delta.
- [x] Verify horizontal USE_MY_METRICS and nested composite phantom metric behavior through Stage 76; vertical composite phantom metrics remain a follow-up.
- [x] Add `GlyphOutlineAtVariation`; simple child glyphs use the existing simple-outline variation path, while composite glyphs use the component-plus-phantom tuple domain. Existing `GlyphOutline` explicitly retains the non-variation path.
- [x] Expose/route accumulated horizontal phantom metrics for composite glyphs and verify `USE_MY_METRICS` through Stage 76. Vertical composite phantom metric routing remains open.
- [x] Add focused unit coverage to the existing `font_test.go` for sparse component/phantom indices, no-IUP behavior, all-points weighted accumulation, invalid point indices, duplicate indices, and component budget rejection; no new test file.
- [x] Add parser tests to the existing `font_test.go` for multiple component records, non-uniform transforms, signed XY offsets, unsigned point-attachment indices, instruction payloads, and malformed/truncated records; no new test file.
- [x] Add focused offset-rule tests to the existing `font_test.go` for unscaled/scaled offsets, grid rounding, and point-attachment translations; no new test file.
- [x] Correct the parser fixture's final byte-argument component: clear WORD_ARGS, encode both unsigned 8-bit attachment indices, then retain the 16-bit instruction length and payload.
- [x] Extend synthetic glyf fixtures to exercise end-to-end nested component variation, point attachment, phantom metrics, and overflow; do not add a test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation after the composite parser fixture correction; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — composite component pseudo-point tuple decoding, weighted accumulation, recursive outline expansion, offset/attachment ordering, and horizontal/vertical phantom metric inheritance are implemented. End-to-end and malformed-input coverage was completed across Stages 76–79, including nested composites, point attachment, transformed/grid-rounded offsets, `USE_MY_METRICS`, point-domain validation, and bounded expansion. The user confirmed the full local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** composite component offsets and phantom metrics reflect the requested normalized coordinates; nested components and point attachment remain correct; malformed data is rejected within budgets; existing non-variable composite output remains unchanged; full local suite passes. CI is ignored.

## Stage 76 — Route composite gvar phantom metrics through USE_MY_METRICS inheritance (2026-12-28)

- [x] Resolve the metric-contributing glyph for horizontal metrics by reusing the existing recursive last-USE_MY_METRICS resolver; no-flag composites remain their own metric source.
- [x] Add a shared simple/composite outline-and-phantom loader; composite tuple decoding uses the component pseudo-point count and extracts the final four phantom deltas. Horizontal metrics select the resolved metric-source glyph, so composite phantom deltas are ignored when a component supplies metrics.
- [x] Route the no-HVAR horizontal fallback through the selected metric-source glyph's base/varied outline and phantom deltas; keep HVAR authoritative and preserve the no-gvar static fast path.
- [x] Add synthetic tests for composite-without-USE_MY_METRICS, direct and nested USE_MY_METRICS, last-flagged-component precedence, and composite-local phantom deltas being ignored when metrics are inherited; tests live in the existing `font_test.go`.
- [x] Cover an empty simple glyph selected through USE_MY_METRICS, including its four-phantom-point GVAR domain and horizontal advance/bearing adjustment.
- [x] Keep tests in the existing `font_test.go`; no test file was added.
- [x] Validate empty selected metric glyph and the complete composite metric regression suite; user reported `go test ./... -json -timeout=300s` passed on 2026-12-28. Existing composite recursion/cycle, component-budget, glyph-bound, and outline overflow guards remain in force. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — `glyphOutlineAndPhantomAtVariation` returns base/varied outlines and phantom deltas for simple or composite glyphs. Composite tuple data uses the component pseudo-point count. The no-HVAR horizontal fallback resolves the recursive last-USE_MY_METRICS source, so inherited component phantoms are used and composite-local phantom deltas are ignored. HVAR and the no-gvar static fast path remain unchanged. Regression tests cover last-component precedence, nested inheritance, no-flag composites, conflicting composite-local phantom deltas, and an empty selected metric glyph. The user confirmed `go test ./... -json -timeout=300s` passed on 2026-12-28, including these newly added tests. CI is ignored.

**Acceptance:** GVAR phantom metrics for composites are read from the correct metric-contributing glyph and correct point-number domain; nested/last-component USE_MY_METRICS behavior matches OpenType; HVAR remains authoritative; malformed data and out-of-range metrics are rejected; the full local suite passes. CI is ignored.

## Stage 77 — End-to-end composite outline variation conformance (2026-12-28)

- [x] Extend the existing synthetic glyf/gvar fixture builder in `font_test.go` with independent nonzero X/Y component pseudo-point deltas and verify exact translated child contours through `GlyphOutlineAtVariation`.
- [x] Add a nested composite case proving child component variations and the nested parent's component-placement delta accumulate in the correct coordinate space.
- [x] Add point-attached component coverage proving attachment translation is resolved from already-expanded parent/child points before the parent component pseudo-point delta is applied.
- [x] Add a transformed, scaled-offset, and grid-rounded XY case verifying the component variation delta is applied after base transform/rounding; retain the static `GlyphOutline` regression assertion.
- [x] Add public-entry rejection tests for out-of-range component glyph references, recursive cycles, maxp component-element limits, and expanded-point limits. A malformed serialized gvar tuple-domain case remains a follow-up.
- [x] Keep all tests in the existing `font_test.go`; no test file added.
- [x] User confirmed the full local `go test ./... -json -timeout=300s` suite passed after explicitly aligning `head.indexToLocFormat` with both short-loca fixtures. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the user confirmed the full local suite passed after both composite variation fixtures explicitly installed a head table with `indexToLocFormat=0`, matching their short-format loca offsets. Nonzero component deltas, nested composites, point attachment ordering, transformed/scaled/grid-rounded offsets, and malformed expansion limits are covered. The F2Dot14 scale fixture remains positive `0x7fff`. Commits: `47fcbbcd`, `7e67a23d`, `3fb15c62`. CI is ignored.

**Acceptance:** Public variation-aware outline calls apply nonzero component deltas in parent coordinates after base placement rules; nested and point-attached components preserve OpenType ordering; transforms and rounding remain stable; malformed/budget-exceeding structures fail safely; static outlines remain unchanged; full local suite passes. CI is ignored.

## Stage 78 — Route composite gvar vertical phantom metrics through USE_MY_METRICS (2026-12-28)

- [x] Inspect the existing no-VVAR vertical metric fallback; it used the requested glyph's simple-outline path and did not resolve composite USE_MY_METRICS sources.
- [x] Reuse the shared composite metric-source resolver and outline/phantom loader for vertical metrics, preserving pp3/pp4 ordering and existing advance/bearing sign conventions.
- [x] Keep VVAR authoritative when present; preserve static vertical metrics when gvar is absent.
- [x] Add synthetic direct, nested, last-component-precedence, no-flag, and empty-source vertical metric cases to the existing font_test.go.
- [x] Add conflicting composite-local vertical phantom deltas to prove inherited metric-source phantoms take precedence.
- [x] Keep all tests in font_test.go; no test file added.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user confirmed the full suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — the no-VVAR path now resolves the recursive last-USE_MY_METRICS source and uses the shared simple/composite outline-and-phantom loader. VVAR remains authoritative and the no-gvar static path is unchanged. Tests cover last-component precedence, nested inheritance, no-flag composites with conflicting local phantom deltas, and empty inherited metric glyphs. The user confirmed the full suite passed on 2026-12-28.

**Acceptance:** no-VVAR vertical metrics use the correct inherited glyph's varied vertical phantom points, including nested and last-component precedence; VVAR remains authoritative; empty glyphs and malformed data are handled safely; static/no-gvar behavior remains unchanged; full local suite passes. CI is ignored.


## Stage 79 — Validate malformed serialized composite GVAR point domains (2026-12-28)

- [x] Construct a valid composite variation record with a private sparse point index outside the component-plus-four-phantom domain.
- [x] Exercise the malformed record through the public `GlyphOutlineAtVariation` API rather than only testing the low-level decoder.
- [x] Add a malformed shared sparse-point stream through `GlyphOutlineAtVariation`, referencing index 9 outside the six-entry component-plus-phantom domain.
- [x] Add a tuple payload truncated between its X and Y delta streams through the same public API; keep the glyph record and tuple header otherwise in bounds.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for private/shared sparse-point domain rejection and truncated tuple payload rejection; user confirmed the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — public `GlyphOutlineAtVariation` calls reject out-of-domain private and shared sparse-point indices and tuple payloads truncated between X and Y deltas. The user confirmed the full local suite passed after these regressions were added. Existing decoder-level tests continue to cover duplicate indices, packed-stream truncation, and trailing bytes. CI is ignored.

**Acceptance:** malformed composite tuple point indices and truncated tuple streams return errors without partial outlines or panic; valid sparse/all-points tuples preserve the component-plus-phantom indexing; full local suite passes. CI is ignored.


## Stage 80 — Exercise valid shared-point composite GVAR tuples through the public API (2026-12-28)

- [x] Build a serialized composite glyph variation record with the shared-point-numbers flag and a sparse shared point list selecting the first component pseudo-point.
- [x] Provide matching packed X/Y delta streams and assert the resulting child contour receives the exact parent-space translation while the other component remains unchanged.
- [x] Keep the regression in the existing `font_test.go`; no additional test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation; user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — valid serialized shared-point tuple decoding is exercised end-to-end through `GlyphOutlineAtVariation`, complementing Stage 79's malformed shared-point rejection test and the existing all-points composite fixture. The user confirmed the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** valid serialized shared-point tuples map component pseudo-point indices to the correct parent-space component placement; unselected components and phantom metrics remain unaffected; malformed shared-point records continue to fail; full local suite passes. CI is ignored.

## Stage 81 — Repair alternate-substitution GDEF test fixture compilation (2026-12-28)

- [x] Fix the malformed `binary.BigEndian.PutUint32` invocation in `TestSFNTShaperExecutesAlternateSubstitutionLookup`; pass the destination byte slice and value, rather than an unsupported offset argument.
- [x] Scan all `binary.BigEndian.PutUint32` calls in the existing `font_test.go` and confirm this was the sole three-argument invocation.
- [x] Keep the repair in the existing `font_test.go`; no test file added.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation after the compile fix — user reported the complete suite passed on 2026-12-28.

**Status:** COMPLETED AND LOCALLY VALIDATED — the malformed `binary.BigEndian.PutUint32` invocation is corrected and committed to `main` (`056b0d18855980a270286ca39d31aa1b6adb2cc5`). A source scan found no other three-argument calls, and the user confirmed the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** the test package compiles; alternate-substitution tests and the complete local suite pass; no existing tests are removed or weakened.


## Stage 82 — Cover zero-length GVAR glyph records across offset formats (2026-12-28)

- [x] Add table-driven regressions for all-empty glyph variation arrays, leading/interior/terminal empty records, and a terminal empty record following a populated record.
- [x] Exercise both short (Offset16, half-offset) and long (Offset32) glyph-data offset encodings.
- [x] Assert each zero-length record is exposed as an empty variation record without tuple headers, serialized payload, or shared-point flags.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for Stage 82 — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — regression coverage is committed to `main` (`e9b9adda817c3dd75bca78105b8c23fc75126ce5`). The user confirmed the complete local suite passed after these cases were added. CI is ignored.

**Acceptance:** zero-length glyph records remain valid at every offset-array boundary in both encodings; populated neighboring records remain addressable; full local suite passes. CI is ignored.

## Stage 83 — Preserve byte-exact GVAR long-offset record boundaries (2026-12-28)

- [x] Confirm from the OpenType GVAR offset definition that Offset32 entries are byte offsets, while Offset16 entries encode half-offsets; do not impose short-offset alignment on the long format.
- [x] Add an odd-sized first GlyphVariationData record followed immediately by a valid second record at an odd byte offset.
- [x] Assert exact decoded Offset32 boundaries and independently parse both records to detect accidental padding or boundary drift.
- [x] Keep the regression in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for Stage 83 — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — regression coverage is committed to `main` (`1ef229937b5b53f9d69d17283972cfb5f507e99b`; fixture expectation correction `bbbdacfff2b1125d28bcd7ffbfef43293c2c1940`). The user confirmed the complete local suite passed after the Stage 83 test was added. CI is ignored.

**Acceptance:** Offset32 offsets remain byte-exact for odd-sized records; adjacent glyph records parse independently without implicit padding; short-offset alignment behavior remains unchanged; full local suite passes. CI is ignored.

## Stage 84 — Honor optional VVAR delta-set index maps (2026-12-28)

- [x] Cross-check VVAR processing against the OpenType specification: advance-height variation may use implicit glyph-ID mapping when its map is absent; optional side-bearing and vertical-origin variation data require explicit maps.
- [x] Change VVAR delta resolution so only the advance-height map (index 0) falls back to implicit glyph-ID indices; absent optional maps contribute zero delta.
- [x] Update the VVAR implicit-mapping fixture so top-side-bearing and vertical-origin values remain static without their maps.
- [x] Add regression coverage proving absent top-side-bearing, bottom-side-bearing, and vertical-origin maps do not apply unrelated implicit delta-set rows.
- [x] Keep all coverage in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for Stage 84 — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — implementation and regression coverage are committed to `main` (`8878866dd019f08f56537b981437907bd18bc93d`, `cbe2096fc971499df89be79c6a9ade28976c3fa7`, `50e6ded228ee0b8fddce9577c04e10431bfe355a`). The user confirmed the full local suite passed after the optional-map correction. CI is ignored.

**Acceptance:** VVAR advance-height implicit mapping remains functional; absent optional maps leave their metrics unchanged; explicit maps continue to apply their deltas; full local suite passes. CI is ignored.

## Stage 85 — Enforce the VVAR DeltaSetIndexMap format restriction (2026-12-28)

- [x] Verify the VVAR-specific OpenType rule: VVAR mapping subtables use DeltaSetIndexMap format 0 only, although the shared DeltaSetIndexMap parser supports formats 0 and 1 for other tables.
- [x] Reject format 1 in each of the four VVAR map slots before invoking the shared parser.
- [x] Add regression coverage for format 1 in advance-height, top-side-bearing, bottom-side-bearing, and vertical-origin map slots.
- [x] Keep all regression coverage in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for Stage 85 — user reported the complete suite passed on 2026-12-28. CI is ignored.

- [x] Correct the pre-existing negative-delta fixture: only advance-height has implicit mapping, so the absent top-side-bearing and vertical-origin maps leave their base values unchanged.
- [x] Complete the absent-map bottom-side-bearing test fixture with valid empty-outline `head`, `loca`, and `glyf` tables; the API legitimately requires glyph bounds to calculate the base bottom side bearing.

**Status:** COMPLETED AND LOCALLY VALIDATED — parser change and four-slot regression coverage are committed to `main` (`4a1cbb82789188d3774d0b1632bfb65946448dba`, `68ffaa44b50bde91f680fedcb4cb294ae1acc070`); fixture expectation/setup corrections are committed in `683f7586beafbfd7e7c0832870141e47bf6a7c1c`. The user confirmed the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** VVAR accepts valid format-0 mappings and rejects format-1 mappings in every slot; HVAR's shared format-1 support remains unaffected; full local suite passes. CI is ignored.


## Stage 103 — Apply outline-specific vertical-origin rules (2026-12-28)

- [x] Verify that TrueType vertical origins are derived from the glyph bounding-box maximum Y plus the vmtx top side bearing; a VORG table must be ignored when TrueType glyf outlines are present.
- [x] Derive TrueType vertical origins from the glyph header and vertical metrics, including empty glyphs, while rejecting truncated or reversed bounds and out-of-range results.
- [x] Ignore VVAR vertical-origin mapping data for TrueType outlines; retain VORG/VVAR origin processing for non-glyf outlines.
- [x] Add a regression using a TrueType glyph, a deliberately malformed VORG table, and an explicit VVAR origin map to prove both are ignored.
- [x] Keep coverage in the existing `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation for Stage 103 — user reported the complete suite passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — implementation and regression coverage are committed directly to `main` (`ea05a18a450b438c7183e9cd22d2e9501c14c076`, `7ab2f1399bc8758ed48e9dd84f82a39a7a69aa44`, `2cfd64669b36bee7cb539ba4dd9717211d76bf15`, `100e127d77aced3e218bf6f82b8886b00fe48353`). The user confirmed the complete local suite passed on 2026-12-28. CI is ignored.

**Acceptance:** TrueType vertical origins use `glyf.yMax + vmtx.topSideBearing`; TrueType VORG and VVAR vertical-origin mappings do not override that result; CFF/CFF2 VORG behavior and VVAR origin mappings remain intact; full local suite passes. CI is ignored.


## Stage 104 — Derive varied TrueType vertical origins from GVAR (2026-12-28)

- [x] Keep VVAR vertical-origin mappings ignored for TrueType outlines, as required by the OpenType VVAR specification.
- [x] Calculate the instance-specific TrueType vertical origin from the varied glyph outline maximum Y and the variation-aware top side bearing derived from GVAR phantom points.
- [x] Preserve CFF/CFF2 VORG and VVAR vertical-origin mapping behavior by restricting this path to fonts with a `glyf` table.
- [x] Add a regression using the existing GVAR phantom-metrics fixture; independently calculate the expected varied origin from the public varied-outline and varied-metrics APIs.
- [x] Keep coverage in `font_test.go`; no new test file.
- [x] Obtain user-local `go test ./... -json -timeout=300s` validation — user reported all tests passed on 2026-12-28. CI is ignored.

- [x] Update the earlier absent-VVAR-map regression to compare against the TrueType base origin returned by `GlyphVerticalOriginY`; the prior hard-coded VORG value (800) was invalid once Stage 103 correctly made glyf outlines authoritative (base origin 40 for this empty glyph).
- [x] Re-run user-local `go test ./... -json -timeout=300s` after the fixture correction and Stage 104 — user reported all tests passed on 2026-12-28. CI is ignored.

**Status:** COMPLETED AND LOCALLY VALIDATED — varied TrueType vertical origins use the varied outline maximum Y plus GVAR-derived top side bearing; the stale VORG assertion was corrected without weakening validation. The user reported the complete local suite passed on 2026-12-28. Commits: `64eff2f1`, `b7d2b994`, `6e9c0681`. CI is ignored.

**Acceptance:** For TrueType instances, the reported vertical origin equals varied outline `yMax` plus varied top side bearing; static origins remain unchanged; VVAR origin maps are ignored; CFF/CFF2 behavior remains unchanged; full local suite passes. CI is ignored.
