# Browser integration for ordered SFNT font fallback — 2027-01-01

- [x] Add `WithSFNTFontSet(*SFNTFontSet)` so Browser screenshot rendering can use ordered TrueType/OpenType fallback fonts.
- [x] Configure the same font-set instance as both TextShaper and TextRasterizer, preserving CSS family/style/weight matching and per-grapheme face identity through layout and paint.
- [x] Reject nil and empty font sets; keep the existing `WithSFNTFont` API unchanged.
- [x] Add the option regression to the existing `font_test.go`; no new test file or dependency.
- [ ] Run gofmt and focused font-set/browser-option tests locally; inspect all root `debug.log` and `debug*.log` files and correlate results to the exact source commit. Ignore CI results.

**Status:** IMPLEMENTED and locally validated. This closes the Browser configuration gap between the existing mixed-script SFNT fallback engine and ordinary screenshot rendering. CSS `@font-face` resource discovery/loading remains separate work.

**Implementation commits:**
- `785ed267549cc5a62e3a3ca25ed60a43e1c0bdd2` — production Browser option.
- `5f8ee470564345c688ef7de6b68007b2d55bc8ae` — focused regression.

**Next focused commands:**

```bash
gofmt -w browser.go font_test.go
go test -p 1 . -run '^(TestWithSFNTFontSetConfiguresMatchedFallbackBackends|TestSFNTFontSet.*|TestSFNTGrapheme.*|TestCSSFontFamilyList.*|TestSFNTShaper.*|TestSFNTRasterizer.*|TestFontContainer.*|TestLayoutWithTextShaper.*)$' -count=1 -v -timeout=180s
```


## Follow-up: generic-family compile regression — 2027-01-01

- [x] Read the root `debug.log` and verify the recorded focused test command and compiler output.
- [x] Fix the compile failure by adding the missing `genericFamily` metadata field to `sfntFaceInfo`; `NewSFNTFontSet` already populates this value and `fontsForStyle` already consumes it.
- [x] Re-run the focused font-set tests locally; the root debug log confirms the generic-family fix and Browser option regression passed at source revision `f9ebd5bd`.

**Failure evidence:** the supplied log reported `face.genericFamily undefined` at `font_raster.go:301` and `font_raster.go:458`. The root currently contains only `debug.log` (1495 bytes; blob `fd606f1d70542cd939e89897efe7194143d459ca`); it records this compile failure and is not a passing result.

**Fix commit:** `0cddcb50b78d1ec6b2f78ba4cd322404ea83ea8e` — `Fix SFNT generic family metadata field`.

**Status:** Browser font-set configuration validated by local focused tests at `f9ebd5bd`; subsequent `ef7d68b4` contains only the corresponding gofmt normalization and debug-log update. CSS `@font-face` discovery is now IN_PROGRESS pending its own local tests. Ignore CI results.


## CSS @font-face discovery foundation — 2027-01-01

- [x] Parse @font-face blocks from ordinary stylesheets, including nested @media and @supports blocks with a bounded nesting depth.
- [x] Preserve family, source candidates and their order, local() names, URL() values, format(), style, weight ranges, stretch, display, and unicode-range descriptors.
- [x] Expose parsed faces on StylesheetModel so navigation integration can consume them without reparsing source text.
- [x] Add focused parser and StylesheetProcessor regressions to the existing css_test.go; no new test file or dependency.
- [ ] Run gofmt and focused CSS parser / stylesheet model tests locally; correlate a fresh debug log to this source revision.

**Scope note:** this increment is parser/model discovery only. It does not yet fetch font URLs, decode data: URLs, interpret unicode-range for face selection, or register downloaded FontContainer values into the Browser's SFNTFontSet. Those are the next resource-loading integration steps.

**Implementation commits:**
- `9d986a90cf79b7820991cf4bf8e361a15a43b89e` — parse @font-face descriptors and source candidates.
- `2b674656fddd7d386306962e026708a5889de855` — expose faces on StylesheetModel.
- `7026682b0e9f088c9a935307fa5bcb098fe5bf9c` — parser regression tests.
- `e097d430d6b93c09f3bba4031ec14c37cef04c96` — parse descriptors independently of the CSS property allowlist.
- `c44865973822add53e31067f194c561e98d2ddcd` — add missing context import for the processor regression.

**Status:** IN_PROGRESS — implementation committed; local validation pending. Ignore CI results.


## CSS @font-face parser quote regression — 2027-01-01

- [x] Read the root `debug.log`: `gofmt` failed at three malformed apostrophe rune literals in the new font-face parser, and the focused test command consequently failed at compile time.
- [x] Correct the three quote checks in font-family, local(), and format() parsing.
- [x] Add a regression for single-quoted family names, local font names, URLs, and format descriptors in the existing `css_test.go`.
- [ ] Run gofmt and the focused CSS font-face tests locally; correlate the next root debug log with this fix.

**Failure log:** root `debug.log`, 2258 bytes, blob `0c91e47190116c2b1df8ce25053d28047aeed0e6`. The log includes a successful pull to `b7c9afd1`, then gofmt exit 2 and focused test exit 1 due to syntax errors in `css.go`; it does not show passing tests.

**Fix commits:**
- `fd33ebc6ce30c227091eb4d92006517014dfbd28` — fix three CSS font-face quote escapes.
- `407f7f089c701586d0228ee74a359c128518defd` — add single-quoted source regression.

**Status:** IN_PROGRESS — compile fix and regression committed; local validation pending. Ignore CI results.


## CSS @font-face resource discovery and SFNT loading — 2027-01-01

- [x] Verify the previous parser fix from the root `debug.log`: gofmt and all three focused CSS font-face tests passed at `4c2788a2`.
- [x] Resolve URL() font candidates against each stylesheet's final URL, preserve stylesheet/source order, deduplicate canonical URLs, skip local() and unsupported compressed formats, and emit ResourceKindFont requests.
- [x] Fetch discovered font resources through the existing bounded navigation batch fetcher, sharing the candidate's navigation byte budget and cancellation/supersession fences.
- [x] Notify existing request observers for font fetches and retain successful response ownership with the navigation candidate.
- [x] Parse successful response bodies through ParseFontContainer; report fetch/status/parse failures as non-fatal candidate resource errors.
- [x] Add focused URL resolution, deduplication, format filtering, and request metadata coverage to the existing page_pipeline_test.go.
- [ ] Run gofmt and focused discovery/navigation tests locally; correlate the next root debug log to the exact source revision.
- [ ] Register successfully parsed @font-face containers into the active matched SFNT shaper/rasterizer font set and apply CSS family/style/weight descriptors.

**Scope note:** this increment closes stylesheet metadata → ResourceKindFont → bounded fetch → SFNT decode. Parsed font containers are currently retained on the navigation candidate; they are not yet merged into the active SFNTFontSet, and CSS descriptors are not yet used to build downloadable face metadata. WOFF/WOFF2, data: URLs, local font lookup, CORS enforcement, and unicode-range matching remain unsupported.

**Implementation commits:**
- `52d2e02dddf27a4a80c8459c113d5988af748acc` — discover deduplicated downloadable SFNT font resources.
- `6c71f97d10940037fb247fe344125552d75580f5` — fetch and parse CSS font resources within navigation.
- `ba6fd5e634464e5215a2fd18dddcc0ad093e91cd` — test CSS font resource discovery.

**Status:** IN_PROGRESS — implementation committed; local validation pending. Ignore CI results.

- [x] Apply browser-like Fetch Metadata to font requests (`Sec-Fetch-Dest: font`, `Sec-Fetch-Mode: cors`).


- [x] Add a navigation-level regression proving an active inline @font-face triggers exactly one font URL fetch and an invalid optional font does not abort navigation.



## CSS @font-face registration into page text backends — 2027-01-01

- [x] Verify the previous resource discovery/fetch/parse batch from root `debug.log` (1351 bytes, blob `4dda854ef747937b8c319967dc74ed4be15adf30`): log pulled `32361438`, gofmt exit 0, all five focused tests passed, test exit 0.
- [x] Map each successfully parsed font URL back to all matching CSS @font-face descriptors, retaining family/style/weight aliases even when a URL is shared.
- [x] Extend an immutable page-owned SFNTFontSet with downloaded registrations; preserve configured fallback fonts and never mutate the browser-level base set.
- [x] Support CSS family alias plus normal/italic/oblique and numeric/bold/normal weight matching; variable weight ranges continue to use the font's own OS/2 metadata.
- [x] Install the same extended SFNTFontSet as both TextShaper and TextRasterizer at successful navigation commit. Restore the page's base renderer configuration on later navigations without registered web fonts.
- [x] Preserve custom non-SFNT renderer pairs rather than silently replacing them.
- [x] Add focused font-set registration tests and a navigation integration test that downloads a valid TTF and shapes text through its CSS family.
- [ ] Run gofmt and the focused font registration/navigation tests locally; correlate the next root debug log with the exact source revision.

**Implementation commits:**
- `2d89c1aeb7066fdffe282b7984a22fa0d6efcf33` — extend SFNT font sets with CSS registrations.
- `b6814fa7193706b607fd2f7ab066bb40ca3827aa` — associate downloaded fonts with CSS face descriptors.
- `e3744036485bd5ac4551cafc801da87c71445044` — retain page base render configuration.
- `be5becd41036cf9f9f53fe5f8de53882a7aaef7e` — initialize page base render configuration.
- `a20426f3ebcbd4bc076742528f2108dc74d68d7a` — apply registrations to matched text backends.
- `383cf05b69a3a7eb0c3a5da5b79c2c9f4b45bca8` — install CSS fonts at navigation commit.
- `35da58fa08a68f3ddece13033276f2b75be1920b` — test font-set CSS alias registration.
- `e61d04a21dae8d19683e5bfd28c77a18aa0c0fdf` — test end-to-end navigation font registration.

**Status:** IN_PROGRESS — implementation and regressions committed; local validation pending. Ignore CI results.

- [x] Extend the navigation integration test to verify a subsequent navigation without @font-face restores the page's original renderer configuration.
- [x] Guard empty externally supplied SFNTFontSet values before checking the existing fallback font.
- [ ] Local formatting and focused test validation remain pending.

**Additional commits:**
- `0a4e94082ef62c0ad4bf94e6329f4873688f2811` — guard empty base font sets.
- `adfe95c56185b38de089dbe18e6ba9e873c4ec7e` — verify page font registrations do not leak across navigations.



## CSS @font-face unicode-range matching — 2027-01-01

- [x] Verify the preceding CSS font registration batch from root `debug.log`: pull reached `3cf227e8`, gofmt exited 0, and all seven focused font-face/font-set/navigation tests passed.
- [x] Preserve `unicode-range` when mapping downloaded font URLs to CSS face registrations, including distinct aliases sharing a URL.
- [x] Parse CSS single-codepoint, inclusive-range, and trailing-wildcard unicode-range forms with scalar-bound validation.
- [x] Filter per-grapheme font candidates against each registered face's unicode-range before cmap coverage selection; unrestricted fallback faces remain eligible.
- [x] Add focused fallback-selection/parser regressions to the existing `font_test.go` and verify descriptor propagation in `page_pipeline_test.go`.
- [ ] Run gofmt and the focused unicode-range/font registration tests locally; verify the next root debug log is based on this commit.

**Status:** IN_PROGRESS — implementation committed; local validation pending. Malformed/empty unicode-range descriptors currently degrade to unrestricted matching rather than rejecting an otherwise valid downloaded font. Ignore CI results.

**Implementation commits:**
- `96d53663ca92197d242ac9a5fc20fefe09bdc7d7` — filter SFNT fallback candidates by CSS unicode-range.
- `be8c80c07e8eacd6f750a6bf882c1326e7ff5a05` — preserve unicode-range in navigation registrations.
- `9dba4bdfc5609385639e2ee79b3d637c3ccd982f` — test per-grapheme Unicode fallback.
- `deaf29c5ed40c0ede86a95e7127a2107d931454b` — record unicode-range implementation.
- `2540779f9f497abe3f1c33f32980c9fc9e539ae6` — harden fallback regression assertions.
- `f9fb657a87289bb17879c1c2f1a3764a322dc418` — test descriptor propagation from stylesheet to registration.
- `441bb6268899f01a1051c331934a25aed5a720ef` — correct the Unicode fallback regression assertion.

**Current main HEAD before this plan update:** `f9fb657a87289bb17879c1c2f1a3764a322dc418`.


## CSS unicode-range parser hardening — 2027-01-01

- [x] Enforce the CSS six-hex-digit limit for single values, explicit endpoints, and wildcard forms.
- [x] Accept valid all-wildcard forms such as `U+????` while retaining the Unicode scalar upper bound.
- [x] Reject misplaced wildcards, empty range endpoints, and overlong code-point tokens.
- [x] Add grammar-boundary regressions to the existing `font_test.go`.
- [ ] Run gofmt and focused unicode-range/font-registration tests locally; correlate the next root debug log with this implementation.

**Status:** IN_PROGRESS — parser hardening committed; local validation pending. The repository's current root `debug.log` predates the unicode-range implementation and is not evidence for this batch. Ignore CI results.

**Implementation commits:**
- `625d4fc5e700b7e9d613aa5bfdc2d6214b949a7f` — validate CSS unicode-range token lengths and wildcard grammar.
- `b83048307678ccd23771a9b2b341f226c3ea2c5d` — cover unicode-range grammar boundaries.


## Unicode-range fallback regression — 2027-01-01

- [x] Inspect the latest root `debug.log`: it pulled `36e60c46`, gofmt passed, but `TestSFNTFontSetHonorsCSSUnicodeRange` failed because the restricted web face was selected for lowercase `g`; the other five focused tests passed.
- [x] Make per-grapheme eligibility operate on stable face indices rather than recovering face metadata by `*FontContainer` pointer identity. This also handles the valid case where one parsed font resource is registered by multiple CSS aliases with different unicode ranges.
- [x] Add direct metadata-retention and face-eligibility assertions to the existing regression.
- [ ] Run gofmt and the focused unicode-range/font registration tests locally; validate using a debug log pulled from this commit.

**Status:** IN_PROGRESS — regression fix committed; local validation pending. Ignore CI results.


## Unicode-range shaping-control fallback — 2027-01-01

- [x] Reconcile the lowercase-`g` failure logged against `36e60c46`: newer main commit `9c64ea8853cdcdafb2e2227799f178c281432114` filters by stable face index rather than ambiguous `*FontContainer` pointer identity.
- [x] Preserve and directly assert per-face unicode-range metadata and eligibility in the existing font regression.
- [x] Ignore ZWJ and Unicode variation selectors during unicode-range eligibility so shaping controls do not force an unrelated fallback face.
- [x] Extend the existing regression to verify actual ZWJ font selection; no new test file.
- [ ] Run gofmt and focused unicode-range/font-registration/navigation tests.
- [ ] Inspect every root `debug.log` and `debug*.log`, record blob SHAs, and correlate results with the exact source commit. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. The existing root log is from older source `36e60c46` and cannot validate the newer stable-face-index or shaping-control changes.

**Commits:** `4168beab927e46b19785efa708316ea1d8eb009e` (production), `f0cbf85bdd7d4d6e1402aefbe03d0bc91d41ea67` and `4b2b59c3c080fc0e8d9651def8fc80cf95dd616a` (regressions).


## Compile correction from local validation — 2027-01-01

- [x] Read root `debug.log` (blob `ba44214453f9eae865dcc2350095f59bc54e7f65`); it was generated after pulling `90ee8734`.
- [x] Fix the compile error in `SFNTFontSet.fontsForStyle`: the final fallback-order loop now ranges over indices without binding an unused font value. Commit: `baccbd2464bad708ae9abd28ebd65fbd58d7df1c`.
- [ ] Re-run gofmt and the focused unicode-range regression; correlate the new log with the exact correction commit.

**Status:** Compile correction committed; local validation pending. The previous log's test command failed during package compilation, so no behavioral test pass is claimed.


## CSS unicode-range interval parser correction — 2027-01-01

- [x] Inspect the root `debug.log` (blob `622cdd2bf5db1417874d03ebd6fb18f1bdd1776d`): compile now succeeds, but `TestSFNTFontSetHonorsCSSUnicodeRange` reports both face metadata ranges as nil after extending the set.
- [x] Trace the issue to `parseSFNTUnicodeRanges`: the six-hex-digit length guard was applied to the entire token before distinguishing a single code point from an interval. Valid CSS intervals such as `U+0041-005A` (9 characters) and `U+10000-10FFFF` (13 characters) were rejected.
- [x] Move the six-digit bound into the wildcard and single-code-point branches; interval endpoints retain their individual six-digit validation.
- [x] Add an interval-plus-singleton regression assertion to the existing `TestSFNTFontSetHonorsCSSUnicodeRange` test in `font_test.go`.
- [x] Validate the parser fix from root `debug.log` blob `6792fc60ec74026284561b7e0d8d1a61a487b120`: pull reached `84860ed06`, gofmt exited 0, and `TestSFNTFontSetHonorsCSSUnicodeRange` passed.
- [x] Extend the existing parser assertion to cover `U+10000-10FFFF`, the maximum valid supplementary-plane interval.
- [ ] Re-run the focused regression after this supplementary-plane assertion update.

**Status:** Parser correction validated; supplementary-plane regression committed and local validation pending. Ignore CI results.

**Commits:** `8869d418cc49e2a711aacfc542e6f5d957bb4493` (parser fix), `c3a666f1ffd4e9c68f06da4eced37edc302c32de` (regression assertion).

## CSS unicode-range supplementary and malformed-boundary coverage — 2027-01-01

- [x] Verify the previous interval regression from root `debug.log` blob `11a0ec384ea591a0887c2845a2f1d3994f0b98d8`: pull reached `e09c4b8e1`, gofmt exited 0, and `TestSFNTFontSetHonorsCSSUnicodeRange` passed.
- [x] Extend the same existing test to cover `U+10????` resolving to the final supplementary-plane block.
- [x] Add invalid endpoint regressions for overlong endpoints, reversed intervals, values above U+10FFFF, and empty endpoints.
- [ ] Run gofmt and the focused unicode-range regression against this commit.

**Status:** Additional parser boundary coverage committed; local validation pending. Ignore CI results.

**Commit:** `f1cba991e6630328f7f5f0888b4da7e84579755f`.


## CSS unicode-range supplementary and malformed-boundary validation — 2027-01-01

- [x] Read the latest root `debug.log` (blob `f313997296faa1da5e363359c63bae7986bdb2d1`); it pulled through `a40dbad21984c0a1a9666b836e317fb54c9bc13a`, which contains the `f1cba991` boundary-regression commit.
- [x] Confirm `gofmt -w font_test.go` exited 0.
- [x] Confirm `TestSFNTFontSetHonorsCSSUnicodeRange` passed and the test process exited 0.
- [x] Confirm current `main` is `3de9ad5c7903f95ba5711858102835872c7ffc82`; its only change relative to the logged source is the debug-log update, so the source under test includes the latest unicode-range boundary assertions.
- [ ] Continue with the next CSS font-face matching gap; local validation must be correlated to that implementation commit.

**Status:** Supplementary-plane wildcard and malformed-boundary parser regressions validated. Ignore CI results.


## Full-suite regression triage — 2027-01-01

- [x] Read the only root debug log, `debug.log` (blob `c5ee95ae7eb8843aca10a4d347fb6bff53e891d3`); it pulled through `bf92a2c5`.
- [x] Confirm `go vet ./...` passed.
- [x] Identify the two full-suite failures as stale test expectations rather than production regressions: the font-set shaper attaches the selected face to each cluster, and source-span mapping propagates `HasGlyph` and `LigatureSpanContinuation` from shaped clusters.
- [x] Normalize the primary-font reference clusters in the existing fallback test. Commit: `9538c25caccfc508a1ca77badbb512abd8848bc2`.
- [x] Update the existing source-span test expectations to assert the shaped glyph metadata. Commit: `6593d427fd0a2a5f76c0d8768a5f96192b47f4f8`.
- [ ] Run gofmt and the two focused regressions, then the full suite; correlate the next root debug log with the exact source commit.

**Status:** Stale test expectations corrected; validation pending. Ignore CI results.


## CSS font-stretch matching — 2027-01-01

- [x] Read the root `debug.log`; the previous regression run passed `go vet ./...`, `go test ./... -timeout=300s`, and both targeted test cases at pulled revision `7cd34ee63`.
- [x] Carry computed `font-stretch` through `TextStyle`, including the CSS initial value and inherited-property model.
- [x] Derive each SFNT face's default stretch from the OpenType OS/2 `usWidthClass` field.
- [x] Apply CSS `@font-face` stretch descriptors to registered faces and include stretch in registration identity.
- [x] Rank matching family faces using CSS directional stretch matching before weight matching.
- [x] Add focused tests to the existing `font_test.go`; no new test file.
- [ ] Run gofmt, focused font matching tests, and the complete local test suite; inspect the next root `debug*.log` and correlate it to the exact source revision.

**Implementation commits:**
- `57418776b6cbac0460fbeb5d74656414dd47a5d9` — SFNT face stretch metadata and directional matching.
- `cecb0c3ff77d8fe5cbd9d1edd350c72bccaa6e86` — propagate computed font-stretch into TextStyle.
- `900bd47324aba11c72f6c1b7b1ca6f749375b35f` — register @font-face stretch descriptors.
- `c3be3ea31c61f460576d764085d4a2a7ae20de03` — matching/parser regression tests.
- `cb1f22267ef8eac310721279b68e05032cd5b88d` — initial/inherited CSS property.
- `8d1e92b98f33be098a3e164ee389d91f573a413d` — computed-style propagation regression.

**Status:** IMPLEMENTED; local validation pending. CSS variable-font `wdth` axis coordination and range-valued `@font-face` stretch descriptors remain follow-up work. Ignore CI results.


## Variable-font width-axis integration — 2027-01-01

- [x] Convert computed CSS `font-stretch` into an OpenType `wdth` design-space coordinate when the selected face exposes that axis.
- [x] Clamp CSS-derived coordinates to the font's declared `fvar` minimum and maximum.
- [x] Preserve an explicitly supplied `wdth` coordinate rather than overriding it.
- [x] Apply per-run coordinates during shaping and per-cluster/per-face coordinates during rasterization, so mixed fallback faces use their own axis bounds.
- [x] Add an in-memory fvar fixture test to the existing `font_test.go`; no new test file.
- [ ] Validate with gofmt, focused tests, and the full local suite; inspect root `debug*.log` files and match the pulled revision. Ignore CI results.

**Implementation commits:**
- `b7344fa9c0412f633b487818d0aa277e05937a44` — CSS stretch to variable `wdth` coordinate.
- `93204b0fd6ba57978c8d71b2bcc52be54f6173f9` — per-face rasterization coordinates.
- `cb844e6f0e16ff2719a02b882e04da2215866b86` — variable-axis regression test.

**Status:** IMPLEMENTED; local validation pending. Variable-font `wdth` range matching in the face-ranking stage and range-valued `@font-face` descriptors remain follow-up items.


## Variable-font width-axis fixture correction — 2027-01-01

- [x] Read every root `debug*.log` file; only `debug.log` exists (blob `f8baad78b607a0f9dfbd2266e15ee06dd5d62379`).
- [x] Confirm `go vet ./...` passed, while the full suite and focused variable-axis test both exposed an invalid `fvar` fixture: axis name ID 0 is reserved.
- [x] Set the fixture's axis name ID to the valid custom-name range (256+) and extend the regression to ensure an explicit non-`wdth` coordinate is preserved while CSS stretch supplies `wdth`.
- [ ] Run gofmt, focused variable-axis/font-stretch tests, and the full local suite; inspect all root `debug*.log` files and correlate the pulled revision.

**Correction commit:** `80a2b6d4cdb01eca0fccd23347d78c46023b31a3`.

**Status:** Fixture correction committed; local validation pending. Ignore CI results.


## CSS font-weight variable-axis integration — 2027-01-01

- [x] Map computed CSS `font-weight` to the OpenType `wght` design-space coordinate, complementing the existing `font-stretch` to `wdth` mapping.
- [x] Clamp derived values to the axis min/max and preserve explicitly supplied `wght` and `wdth` independently.
- [x] Extend the existing font test to cover named/numeric weights, defaults, clamping, and mixed explicit coordinates.
- [ ] Run gofmt and focused variable-axis/CSS font matching tests locally.
- [ ] Inspect all repository-root `debug.log` and `debug*.log` files and correlate the result with the tested commit. Ignore CI results.

**Implementation:** `47a79780938bbdfe4801a22c7a105bb53515943b`.
**Regression:** `1a3b97a733c1742da2ad0fa574f4570c864debd1`.
**Status:** Implemented; local validation pending. The only root log fetched in this session is `debug.log` (blob `f8baad78b607a0f9dfbd2266e15ee06dd5d62379`), whose run predates these commits and contains a failure in the earlier invalid fvar test fixture. It is not validation evidence for this change.


## CSS variable-font weight-axis validation — 2027-01-01

- [x] Inspect the only repository-root debug log, `debug.log` (blob `82ba1e99013e44157e4475a59a9d27e5fdb57fd1`); the root directory listing confirms there are no other `debug*.log` files.
- [x] Correlate the log's pull target `3208930d` with the implementation, regression, and plan commits for CSS `font-weight` → OpenType `wght`.
- [x] Confirm `gofmt -w font_raster.go font_test.go` exited 0.
- [x] Confirm `go test -p 1 . -run '^TestSFNTFontStretchDrivesVariableWidthAxis$' -count=1 -v -timeout=180s` passed; process exit code 0.
- [ ] Continue with range-valued CSS `@font-face font-stretch` descriptors and variable-axis face matching.

**Status:** CSS-derived `wdth` and `wght` coordinate mapping is locally validated by the focused test. Ignore CI results.


## Range-valued CSS @font-face stretch matching — 2027-01-01

- [x] Parse single-value and two-value `font-stretch` descriptors into inclusive CSS stretch bounds, including named stretch keywords and percentage values.
- [x] Reject malformed ranges, reversed endpoints, more than two values, and unitless numeric descriptor values without replacing the font's intrinsic OS/2 width.
- [x] Store per-face minimum/maximum stretch bounds and rank a requested width as an exact match whenever it lies inside a registered range; preserve directional fallback outside the range.
- [x] Keep the existing variable-font `wdth` coordinate path driven by the computed CSS request, so a range descriptor participates in face selection while the actual selected variable font receives the requested axis coordinate.
- [x] Extend existing `font_test.go` and `css_test.go`; no new test files.
- [ ] Run gofmt and focused parser, face-selection, and variable-axis tests locally; inspect all root `debug*.log` files and correlate the pulled revision.

**Implementation commits:**
- `8d855fab3ed982140874f13a63e5524dfa333fad` — range-aware face metadata and matching.
- `23fe815e52a7d9c694204a5a6c8aafe310a508f1` — require percentage units for numeric range endpoints.
- `2f967810aefd4e05e47b953235d6ee613affd800` — cover range parsing and face matching.
- `b2549c981d92026f1ef3ec546d1b18d6b643fe8d` — cover CSS descriptor preservation.

**Status:** IMPLEMENTED; local validation pending. Ignore CI results.


## Range-valued CSS @font-face weight matching — 2027-01-01

- [x] Parse exact `normal`, `bold`, and numeric font-weight descriptors plus inclusive two-number ranges in the CSS 1–1000 domain.
- [x] Reject reversed ranges, out-of-domain values, relative keywords, and descriptors with more than two values without replacing the intrinsic OS/2 weight.
- [x] Track per-face minimum/maximum weight bounds and use CSS directional matching against the range endpoints; requests inside a declared range are exact matches.
- [x] Keep CSS-requested weight flowing into the existing variable-font `wght` coordinate mapping, independently of the descriptor's advertised range.
- [x] Extend existing `font_test.go` registration, matching, parser, and range-distance tests; no new test files.
- [ ] Run gofmt and focused font-weight/range/variable-axis tests locally; inspect every root `debug*.log` and correlate the tested revision.

**Implementation commit:** `e079ca6b0569e6c480dde8ea50b091e9d4e366bf`.
**Regression commits:** `2d12d4634fbcdb2634c0a9922d696916ae70e84b`, `8300eea33af0ac56ab47b6b51ee21334fc133dde`.

**Status:** IMPLEMENTED; local validation pending. Ignore CI results.

- [x] Tighten descriptor validation so `normal` and `bold` are accepted only as single-value descriptors, not as endpoints in a numeric range.
- [x] Add a regression case for the invalid `normal bold` range.

**Validation-fix commits:** `4598e56bc00e6384fc364ac31ec5cb044e5ed727`, `cb10323878d4c1cfa6b72fa2da84e4c2f09688c6`.

## CSS font-style oblique ranges and OpenType style axes — 2027-01-01

- [x] Extend @font-face style descriptor parsing to accept normal, italic, oblique, one oblique angle, and two-angle oblique ranges.
- [x] Parse CSS angle units deg, grad, rad, and turn; reject malformed, non-finite, out-of-range, reversed, or extra values.
- [x] Match requested oblique angles against registered oblique ranges, preferring a range that contains the requested angle and otherwise ranking by angular distance.
- [x] Map CSS italic to the OpenType ital axis and CSS oblique angle to the OpenType slnt axis; clamp to axis bounds and preserve explicit coordinates.
- [x] Add parser, range-ranking, axis mapping, clamping, and explicit-coordinate regressions to the existing font_test.go; no new test file.
- [ ] Run gofmt and the focused style/axis tests locally; inspect every root debug*.log and correlate the log's pulled source revision.
- [ ] Triage the separately reported full-suite failure in TestSFNTRasterizerAppliesVariationCoordinatesToShapingAndOutlines before claiming the overall font regression set is clean.

Implementation commit: 4ec2843468401f2b2ed8c5049c9f6ff793379667.
Regression commit: f983c6bac14d8b99e8a97ea6b801cc3e7c62a816.

Status: IMPLEMENTED; local validation pending. The current root debug.log (blob 0aaa29c65e1cc880edf77e86095ea5af7ee2eb6a) reports go vet ./... passing, but go test ./... -timeout=300s fails at TestSFNTRasterizerAppliesVariationCoordinatesToShapingAndOutlines because varied and default raster coverage are identical. The log's pull was already up to date at the previous source head and does not validate the new style-axis commits. Ignore CI results.

## Gvar packed all-points fixture and fvar header correction — 2027-01-01

- [x] Read the only root `debug*.log` file (`debug.log`, blob `6883886d9da0322e18bb4891b1191ce092ee9d1e)); `go vet ./...` passed and the full suite exposed two fixture failures.
- [x] Correct the shared gvar all-points test encoder: emit the zero point-count sentinel, followed by separate packed-delta run headers for X and Y streams.
- [x] Assert the variable glyph outline itself changes before comparing raster output, so a malformed tuple fixture cannot masquerade as a rasterizer regression.
- [x] Set the fvar header reserved field to its required value (2) in the CSS ital/slnt axis fixture.
- [ ] Run gofmt, focused gvar/style-axis tests, and the full local suite; inspect every root `debug*.log` file and correlate the pulled revision. Ignore CI results.

**Correction commit:** `7bc4dd76d36a499107c4c2e7eda922b8d2df0df6`.

**Status:** Test fixtures corrected; local validation pending. The preceding log showed both the gvar raster regression and the malformed fvar fixture. No production behavior is claimed fixed until the new tests pass.


## Extended grapheme boundaries for ordered SFNT fallback — 2027-01-01

- [x] Extend fallback segmentation with Hangul L/V/T/LV/LVT composition rules.
- [x] Keep Unicode Prepend characters attached to their following base and emoji tag characters attached to the emoji sequence.
- [x] Preserve existing combining-mark, variation-selector, emoji-modifier, ZWJ, CRLF, and regional-indicator pairing behavior.
- [x] Add regressions for Hangul Jamo/syllables, Prepend, emoji subdivision flag tags, and consecutive flag pairs in the existing `font_test.go`.
- [ ] Run gofmt and focused grapheme/font-set tests locally; correlate a fresh root debug log to this exact revision.
- [ ] Re-run the corrected gvar outline/raster and CSS style-axis tests; the currently available root log predates the fixture corrections and cannot validate them.

**Implementation commits:**
- `37f58e820af6c2c40d6ca9f4323ef85f09466ef2` — extend grapheme-aware fallback boundaries.
- `5b63a980eb50084220f8b65d2728ebc6b3bd11f0` — add extended grapheme fallback regressions.

**Status:** Implementation and tests committed; local validation pending. This remains a targeted subset of Unicode extended-grapheme rules, not a claim of full UAX #29 conformance. Ignore CI results.


## GVAR implicit all-points fixture correction — 2027-01-01

- [x] Inspect the latest root `debug.log` and correlate its pulled source revision with `main`.
- [x] Trace the repeated GVAR packed-delta failures to the shared all-points test fixture.
- [x] Correct the fixture to omit a point-number count when neither shared nor private point numbers are present; in this form the tuple implicitly addresses every outline and phantom point, and the payload starts directly with X deltas.
- [ ] Run gofmt, the focused phantom-point/composite GVAR tests, grapheme fallback tests, and the full suite; inspect a fresh root debug log.
- [ ] Ignore CI results.

**Test fixture correction commit:** 8a2bbbfab9e8fdd9e4fd003f0353f18294996e40.
**Status:** Fixture correction committed; local validation pending. This is a test-data fix, not a production GVAR behavior change.


## Grapheme control boundaries and GVAR fixture correction — 2027-01-01

- [x] Fix the all-points GVAR fixture: when a tuple has neither shared nor private point numbers, its payload starts directly with X deltas (no zero point-count sentinel).
- [x] Implement grapheme control boundaries for Unicode Cc/Cf controls while preserving ZWJ, ZWNJ, Prepend, and the CRLF pair.
- [x] Add regressions for combining marks after controls, format controls, and CRLF in the existing `font_test.go`.
- [ ] Run gofmt, focused GVAR/variation-axis tests, focused grapheme/font-set tests, and the full suite; inspect a fresh root debug log and correlate its pulled revision.
- [ ] Ignore CI results.

**GVAR fixture commit:** 8a2bbbfab9e8fdd9e4fd003f0353f18294996e40.
**Grapheme implementation commit:** f1a414090e6143bc0f732c951627f6195755b94e.
**Grapheme regression commit:** 432871da4214e0750123a5c967f9b3d2ea475d6c.
**Status:** Changes committed; local validation pending.


- [x] Refine control classification so ZWNJ and emoji tag extenders remain attached as Extend characters rather than being split as generic format controls.
- [x] Correct the next grapheme test selector: use `TestSFNTGrapheme.*` and `TestSFNTFontSet.*`; the earlier single-character wildcard selector did not match the longer test names.
- [ ] Re-run the corrected selector and all focused variation tests against the commits above.
**Follow-up implementation commit:** c65fa4f3fc13d7da95ec0c693d43fefa203853b5.


## GVAR raster regression scale correction — 2027-01-01

- [x] Read the latest root `debug.log`; it pulled source revision `ec526750` and confirmed the only failing test was `TestSFNTRasterizerAppliesVariationCoordinatesToShapingAndOutlines`.
- [x] Confirm all structural GVAR, phantom-metric, vertical-origin, and CSS italic/slant tests passed in that run.
- [x] Trace the raster assertion to a test sensitivity issue: the fixture's outline deltas are only a few design units, while the 100px test scale reduced them below stable pixel coverage/bounds differences.
- [x] Increase only this regression's font size to 1000px (one design unit per output pixel), and update the shaped advance expectation accordingly. Production rasterization code is unchanged.
- [ ] Run the exact failing test, grapheme/font-set tests with a reliable regex, the GVAR/variation tests, and the full suite.
- [ ] Ignore CI results.

**Regression test commit:** 0f5d91562bb02319bfdcc5c78bda1ce7434a9a27.
**Status:** Test sensitivity adjustment committed; local validation pending.

- [x] Normalize the regression test's explanatory comment formatting after reviewing the committed source.
**Formatting follow-up:** eb2610a30744f1bbefb495ea629348fba8c68bca.


## CSS @font-face matching-descriptor defaults and validation — 2027-01-01

- [x] Verify the latest root `debug.log` (blob `3b146a47ddd06cc7e7f821e43af57c7db49c5338`): the local unicode-range regression, formatting, and `go vet` passed after pulling `1ff244ed`.
- [x] Make invalid `font-style`, `font-weight`, and `font-stretch` descriptors fall back independently to the CSS @font-face initial values instead of silently inheriting the SFNT file's intrinsic metadata.
- [x] Make internal SFNT face registration apply explicit CSS initial values for omitted descriptors and return an error for malformed registration metadata.
- [x] Extend existing `css_test.go` and `font_test.go`; no new test file or dependency.
- [x] Run gofmt, go vet, the focused CSS descriptor / SFNT registration tests, and `go test -p 1 ./... -timeout=300s`; all passed in root `debug.log` after pulling `e47038e`.
- [x] Confirm the test log is tied to the exact implementation commit; the subsequent main update only records the test log.
- [ ] Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. This closes a mismatch where an omitted or invalid @font-face descriptor could accidentally inherit bold/italic/condensed metadata from the downloaded font binary, contrary to CSS face descriptor defaults.


## SFNT @font-face source-format consistency — 2027-01-01

- [x] Identify a mismatch: discovery filtered unsupported source formats, but registration matched only the URL. If an unsupported-format face and an SFNT face shared a URL, the unsupported face could be registered from the supported face's download.
- [x] Centralize the supported-SFNT format predicate and apply it to both discovery and registration.
- [x] Add a regression to the existing `page_pipeline_test.go` proving that a shared URL only registers the SFNT-compatible face.
- [x] Inspect the only root `debug*.log` file (`debug.log`, blob `6e8cacc5267e36faa63863dff35098ca3fa99cd1)); it pulled exactly through `725df9d`.
- [x] Confirm gofmt, the focused source discovery/registration tests, `go vet`, and `go test -p 1 ./... -timeout=300s` all passed.
- [x] Correlate the successful run with the exact implementation commit; no other root debug logs exist.
- [ ] Ignore CI results.

**Status:** IMPLEMENTED and locally validated. No new test file or dependency.


## Unicode default-ignorable coverage for SFNT fallback — 2027-01-01

- [x] Extend fallback coverage and shaping classification to include Unicode default-ignorable fillers, Mongolian variation controls, musical controls, and supplementary tag/control ranges.
- [x] Keep soft hyphen excluded because it may become visible at a line break; keep standard/supplementary variation selectors on their dedicated shaping path.
- [x] Add selection and classification regressions to the existing `font_test.go`; no new test file.
- [x] Inspect root `debug.log`: it pulled exactly through `a86d4bd`; the focused default-ignorable/fallback tests, `go vet`, and full `go test -p 1 ./... -timeout=300s` passed.
- [x] Correlate the successful test run with the implementation revision; the later `bf1405e` commit only records the debug log.
- [ ] Ignore CI results.

**Status:** IMPLEMENTED and locally validated.


## Mongolian free variation selectors in SFNT fallback — 2027-01-01

- [x] Treat U+180B–U+180D and U+180F as variation selectors, not standalone default-ignorable controls.
- [x] Preserve U+180E MONGOLIAN VOWEL SEPARATOR as a default-ignorable control.
- [x] Route Mongolian selectors through cmap format 14 lookup and attach them to the preceding base glyph cluster; unsupported sequences fall back to the base glyph.
- [x] Add classification, font selection, and shaping regressions to the existing `font_test.go`.
- [x] Run gofmt, focused Mongolian/default-ignorable/fallback tests, and the full suite; root debug.log pulled exactly through b866b77, and all commands exited 0.
- [ ] Ignore CI results.

**Status:** IMPLEMENTED; local validation pending.


## Mongolian variation-selector cmap validation correction — 2027-01-01

- [x] Inspect the only root debug*.log file (debug.log, blob eaa811150eed8b05b08cc9cc0af2f0a6f6574b77); it pulled through 44d0e8b, and both the focused and full test runs failed because GlyphIndexForVariation rejected U+180B–U+180D and U+180F.
- [x] Trace the mismatch to the cmap format 14 entry point, which still validated only the standard BMP and supplementary variation-selector ranges.
- [x] Extend cmap format 14 selector validation to include Mongolian free variation selectors while continuing to reject U+180E and out-of-range values.
- [x] Add direct valid/invalid selector coverage to the existing font_test.go; no new test file.
- [x] Verify the cmap format 14 correction from root debug.log: it pulled through b866b77; focused Mongolian/default-ignorable tests and the full suite passed.
- [x] Ignore CI results.

**Status:** IMPLEMENTED and locally validated.


## Consecutive variation-selector source-cluster preservation — 2027-01-01

- [x] Confirm the grapheme segmenter groups consecutive Mongolian and standard variation selectors with their preceding base.
- [x] Fix the scalar SFNT shaper to resolve the first selector through cmap format 14 while retaining all consecutive selectors in the same source cluster.
- [x] Preserve the one-glyph/one-advance model for unsupported extra selectors; do not emit selector-only clusters that break shaping continuity.
- [x] Add a mixed Mongolian-plus-standard selector regression to the existing font_test.go; no new test file.
- [x] Verify root debug.log (blob b10075ec653c74d4c048ed41fb87912aee48ea3d): it pulled through ce9a008; go vet, gofmt, the focused variation-selector/font-set tests, and the full suite all exited 0.
- [x] Ignore CI results.

**Status:** IMPLEMENTED and locally validated.


## Last-resort .notdef fallback for uncovered graphemes — 2027-01-01

- [x] Distinguish ordinary cmap coverage misses from malformed SFNT font errors without changing the public SelectSFNTFont coverage contract.
- [x] Keep ordered, per-grapheme CSS family and unicode-range eligibility filtering; when every eligible face lacks a glyph, shape the final eligible face's glyph-zero .notdef instead of aborting the complete text run.
- [x] Preserve hard errors for invalid font candidates and for graphemes with no eligible face.
- [x] Add a regression to the existing font_test.go; no new test file.
- [x] Verify root debug.log (blob 9423abe679502a03aeba742b8d58383367b829ac): it pulled through 5d65bed; go vet, the targeted missing-glyph/font-set tests, and the full suite all exited 0. The log ran gofmt successfully as well.
- [x] Ignore CI results.

**Status:** IMPLEMENTED and locally validated.
**Implementation commit:** `8791b1b6c187e691f9e043bbed58e62dc5309967` — render uncovered graphemes with the final eligible face's `.notdef` glyph.


## Unified SFNT font-set shaping and rasterization — 2027-01-01

- [x] Add an SFNTFontSet.RasterizeText entry point that shapes through the ordered per-grapheme fallback set and rasterizes the resulting clusters using their assigned fonts.
- [x] Preserve each cluster's selected face and variation coordinates through rasterization; use the first configured face only as the rasterizer's fallback font for clusters without an explicit face.
- [x] Add a regression proving a missing code point reaches the last-resort .notdef outline and produces nontransparent pixels.
- [ ] Run gofmt, focused font-set rasterization/fallback tests, and the full suite; correlate all root debug*.log files with the pulled source revision.
- [ ] Ignore CI results.

**Status:** IMPLEMENTED; local validation pending.
**Implementation commit:** `48c786dbc4bb4fdc75331334d963b6d81b3de5c5` — add the font-set rasterization entry point.
