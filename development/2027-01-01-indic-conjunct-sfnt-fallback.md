# Indic conjunct-safe SFNT fallback segmentation — 2027-01-01

## Plan

- [x] Add an Indic linker–consonant scan to the existing SFNT grapheme segmentation path.
- [x] Keep common Devanagari, Bengali, and Tamil conjuncts intact as one fallback unit.
- [x] Cover an intervening combining mark, repeated linkers, and a negative Latin boundary in the existing `font_test.go`.
- [ ] Run gofmt and focused Indic/grapheme/font-set tests locally.
- [ ] Run the full local Go suite after focused tests pass.
- [ ] Inspect every root `debug*.log` and correlate the pulled source revision; ignore CI results.
- [ ] Expand property coverage against Unicode GraphemeBreakTest and IndicConjunctBreak data before claiming full UAX #29 conformance.

## Implementation

`font_raster.go` now recognizes a linker followed by a consonant when the intervening sequence contains only Extend/Linker characters. The scan is limited to Indic script blocks and Unicode letters, and requires at least one known virama/linker. This prevents a linker from incorrectly joining a following Latin letter.

`font_test.go` adds Devanagari, Bengali, Tamil, combining-mark, repeated-linker, and negative-boundary cases. No new test file or dependency was added.

**Production commit:** `04dd2331314f3c0c49fc0653dbb25c1575bcec3c`.
**Test commit:** `dd128f9e8320f700f11c5982435e411fc3ca7bb2`.

**Status:** Committed to `main`; local formatting and test validation are pending. This is a targeted GB9c-style increment, not complete UAX #29 conformance. CI results are ignored.

## Next local validation

```bash
gofmt -w font_raster.go font_test.go
go test -p 1 . -run '^(TestSFNTGraphemeFallbackKeepsIndicConjunctsIntact|TestSFNTGraphemeFallbackDoesNotJoinIndicLinkerToLatinLetter|TestSFNTGraphemeFallback.*|TestSFNTFontSet.*)$' -count=1 -v -timeout=180s
```


## Test feedback and correction

- The submitted debug log contained only `debug.log` (blob `5c7233967a0111cfa331d8324e8b70f55aab42ba`); no other root `debug*.log` files exist.
- The log confirms the previous focused and full test runs failed because the new test strings contained literal backslash-u text (`\\u0915`) instead of Go Unicode escape literals (`\u0915`). The production algorithm was therefore not being exercised by those cases.
- Corrected only the newly added test block in commit `761b81048692667c9ca99c12efe4e0fc5a52aebe`. No test success is claimed yet; rerun formatting and focused tests below.


## Unicode property precision follow-up — 2027-01-01

- [x] Audit the broad script-block + Unicode-letter approximation against Unicode 17.0.0 DerivedCoreProperties.txt.
- [x] Replace the approximation with sorted, binary-searched InCB=Consonant ranges (911 code points, 76 ranges).
- [x] Restrict InCB=Linker to the 20 code points assigned Linker in Unicode 17.0.0; Tamil and Gurmukhi viramas are not Linker in this property version.
- [x] Add regression coverage for independent vowels, combining marks, script representatives, newly assigned scripts, non-Linker viramas, and the Tamil GB9c boundary.
- [ ] Run formatting, focused grapheme/font-set tests, and the full local Go suite.
- [ ] Inspect the next root debug*.log and record its exact blob SHA and tested revision.

**Implementation note:** This increment aligns the Consonant and Linker values with Unicode 17.0.0. The backward scan still uses the existing generic grapheme-Extend predicate; complete InCB=Extend conformance remains a separate follow-up. Tamil conjuncts are intentionally not treated as GB9c linker cases under this Unicode property version.

**Source:** Unicode 17.0.0 DerivedCoreProperties.txt, Indic_Conjunct_Break=Linker and Indic_Conjunct_Break=Consonant.


## Unicode 17 InCB=Extend completion — 2027-01-01

- [x] Replace the generic grapheme-Extend scan in GB9c with exact InCB=Extend membership.
- [x] Generate sorted binary-search ranges from the official Unicode 17.0.0 DerivedCoreProperties.txt (source blob SHA: f327784bf3956436efeb85e213fc637d7b3c0207).
- [x] Add checks for combining marks, spacing marks assigned InCB=Extend, Tamil virama, ZWJ, variation selectors, emoji modifiers, Linker/Consonant exclusions, and InCB=None spacing marks.
- [ ] Run formatting, focused Indic/fallback tests, and the full local Go suite.
- [ ] Inspect the next root debug*.log and record its exact blob SHA and tested revision.

The GB9c backward scan now accepts only code points explicitly assigned InCB=Extend or InCB=Linker by Unicode 17.0.0. This avoids treating every generic grapheme extension as an Indic conjunct extension. The generated table contains 409 ranges covering 2217 code points.

**Source:** Unicode 17.0.0 DerivedCoreProperties.txt, section Indic_Conjunct_Break=Extend, official source mirror unicode-org/unicodetools.


## Unicode 17 Extended_Pictographic-aware ZWJ fallback — 2027-01-01

- [x] Audit the existing grapheme splitter's unconditional ZWJ-next joining.
- [x] Add exact Unicode 17.0.0 Extended_Pictographic ranges from emoji-data.txt (source blob SHA: 450252c4df3fc9477f6df6635f7b4aaf61db5a0f); adjacent ranges are coalesced for a compact lookup table.
- [x] Restrict the post-ZWJ no-break rule to Extended_Pictographic Extend* ZWJ × Extended_Pictographic (GB11).
- [x] Add emoji ZWJ, modifier/variation-selector, ordinary-letter, and non-pictographic target regressions in the existing font_test.go.
- [ ] Run gofmt and focused SFNT grapheme/font-set tests locally.
- [ ] Run the full local Go suite after focused tests pass.
- [ ] Inspect the next root debug*.log and correlate it with the exact tested commit; ignore CI results.

**Implementation note:** ZWJ itself still attaches to the preceding cluster under the existing GB9 behavior. The following code point now joins only when the full GB11 Extended_Pictographic pattern matches; ordinary text no longer gets merged merely because it follows ZWJ. This is a targeted rule correction, not a claim of complete UAX #29 conformance.


## GB11 negative-path and range-table regression coverage — 2027-01-01

- [x] Add a negative case where a non-pictographic base plus combining mark precedes ZWJ and an emoji; the emoji must remain a separate fallback cluster.
- [x] Add family-sequence and multi-Extend positive cases to exercise repeated GB11 joining.
- [x] Add table invariants for sorted, disjoint, searchable Extended_Pictographic ranges and negative lookup behavior.
- [ ] Run the focused GB11/Indic/SFNT fallback tests locally.
- [ ] Run the full local Go suite and inspect the next root debug*.log.


## Unicode 17 GCB Extend precision for GB11 — 2027-01-01

- [x] Separate General_Category=Mc from Grapheme_Cluster_Break=Extend in the GB11 backward scan.
- [x] Add the 46 Unicode 17.0.0 Mc code points explicitly classified as GCB=Extend; remaining Mc code points are treated as SpacingMark for GB11.
- [x] Add a regression proving U+093E (SpacingMark) cannot be skipped by GB11 while U+09BE (Extend) can.
- [ ] Run focused grapheme tests and the full local Go suite; inspect the next root debug*.log against the tested commit.

The general cluster attachment path still accepts Mc characters as before (GB9a-compatible fallback behavior). Only GB11's Extend* scan now distinguishes GCB=Extend from SpacingMark. Source: Unicode 17.0.0 GraphemeBreakProperty.txt (official unicode-org/unicodetools mirror).


## Unicode 17 Prepend property completion — 2027-01-01

- [x] Compare the hand-maintained Prepend predicate against Unicode 17.0.0 GraphemeBreakProperty.txt.
- [x] Add the omitted U+113D1 TULU-TIGALARI REPHA range member.
- [x] Add regression coverage for U+113D1, U+11F02, and the existing U+11A3A entry.
- [ ] Run focused grapheme tests and the full local Go suite; verify the resulting debug log references this commit.

The missing U+113D1 entry caused GB9b to split a Tulu-Tigalari repha from its following base. The existing U+11A3A entry is valid and remains unchanged. Unicode 17.0.0 property data is normative for this table.


## Prepend test literal correction — 2027-01-01

- [x] Fix the Tulu-Tigalari U+113D1 test literals: Go's \u escape accepts exactly four hexadecimal digits, so this code point must use the eight-digit \U form.
- [x] Correct both the test input and rune assertion to encode U+113D1 accurately.
- [ ] Re-run focused grapheme tests and the full suite; verify the next debug log points to this revision.


## Unicode 17 GCB Control and Prepend audit — 2027-01-01

- [x] Replace the General_Category Cc/Cf approximation with the exact 26 Unicode 17.0.0 GCB=Control ranges, including reserved code points.
- [x] Remove U+11A3A from the Prepend predicate; Unicode 17 GraphemeBreakProperty.txt assigns no Prepend property to it (it is GCB=Other).
- [x] Correct the earlier mistaken U+11A3A test expectation and add Control table boundary/order checks.
- [ ] Run focused grapheme tests and the full local Go suite; inspect the next root debug*.log against the tested revision.

This avoids relying on the Go toolchain's Unicode General_Category tables for UAX #29 Control classification. Unicode 17.0.0 GraphemeBreakProperty.txt is the source of truth.


## Exact Unicode 17 GCB Extend and SpacingMark tables — 2027-01-01

- [x] Replace Go General_Category-based Extend detection with exact Unicode 17.0.0 GCB=Extend ranges.
- [x] Add exact GCB=SpacingMark ranges and apply GB9a independently from GB9.
- [x] Keep GB11's Extend* scan restricted to GCB=Extend; SpacingMark does not qualify.
- [x] Add property representatives, sorted/disjoint range invariants, and fallback boundary regressions in the existing font_test.go.
- [ ] Run gofmt, focused grapheme/font-set tests, and the full local Go suite.
- [ ] Inspect the next root debug*.log and correlate it with the exact tested revision.

The tables are generated from Unicode 17.0.0 GraphemeBreakProperty.txt: GCB=Extend has 384 merged ranges covering 2,237 code points; GCB=SpacingMark has 158 merged ranges covering 381 code points. This removes the previous dependency on Go's Unicode General_Category Mn/Mc/Me classifications for grapheme segmentation. The official source file is the unicode-org/unicodetools Unicode 17.0.0 UCD mirror.
