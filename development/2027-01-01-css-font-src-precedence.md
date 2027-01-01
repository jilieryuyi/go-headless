# CSS @font-face src candidate precedence

Date: 2027-01-01

## Plan and status

- [x] Read the latest root `debug.log` (blob `7a119c9fa4b82c70d11a13ac3c200f4e357f8443`). It records the preceding `ui-monospace` focused test passing after pulling commit `483076aaf4d7f6451eeb18a6d86a904b98801a05`.
- [x] Enumerate root `debug*.log` files: only `debug.log` is present.
- [x] Preserve each @font-face rule's source-order identity on registrations.
- [x] Keep the first successfully decoded SFNT URL candidate for each rule; a failed earlier candidate leaves later candidates eligible.
- [x] Add regression coverage to the existing `page_pipeline_test.go`.
- [ ] Run gofmt and the focused tests locally; correlate the next root debug log with the exact source commit.

## Implementation

Commits on `main`:
- `efbb97b2a0af0721408919888306aba9ab0f428a` — preserve first successful source registration per face.
- `0dbb79b0128f916d94c8e59ae52d6c0e32fb95b3` — cover fallback after an earlier candidate fails.
- `bc793c8a08983b1529f37f072f1cfa0d500324e5` — use the existing Go Regular fixture in the regression.

Files changed: `font_raster.go`, `page_pipeline.go`, `page.go`, and the existing `page_pipeline_test.go`.

The current bounded batch loader still fetches all supported SFNT URL alternatives. This change fixes deterministic source precedence at registration time; avoiding redundant requests after an earlier successful candidate remains future work.

## Validation command

```bash
gofmt -w font_raster.go page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestFontFace.*|TestSFNTFontSetRegistersCSSFontFaceAliases|TestSFNTFontSetHonorsCSSUnicodeRange)$' -count=1 -v -timeout=180s
```

`DEVELOPMENT_PLAN.md` is 4.1 MB; attempts to append the status entry through the GitHub file/blob update path failed with a connection-body error. This focused development note records the same status without rewriting or truncating the historical plan.

## Follow-up validation feedback and correction — 2027-01-01

- [x] Read the user's root `debug.log` (fetched blob SHA `88d2fd59169ee00afe788ada8f03840b3a4afe20`). It reports `gofmt` exit 2 and the focused test build exit 1 because the `fontFaceRegistrationsForResource` function was missing its final return and closing brace.
- [x] Reproduce the reported source location against the committed `page_pipeline.go`; confirmed the outer function closure was missing.
- [x] Fix the function ending and return the collected registrations.
- [ ] Re-run gofmt and the focused CSS font-face tests against the correction commit; pending user-local feedback.

Correction commit: `18d22670c9b1fbcfd4fcb0c51dab17e85bc1c1de`.

**Status:** Syntax correction committed; validation pending. The fetched root log is available directly, but the Git tree does not track root debug logs, so an exhaustive listing of ignored/untracked `debug*.log` files cannot be established from the repository tree.



## Sequential @font-face source loading — 2027-01-01

- [x] Replace eager batch fetching of every font source URL with ordered, sequential fetches.
- [x] Skip a later URL when all active @font-face rules referencing it already have a successfully decoded source.
- [x] Preserve a shared URL when it is still needed by another unresolved face.
- [x] Add focused coverage to the existing `page_pipeline_test.go`.
- [x] Review helper documentation placement and remove an unused loop index before local validation.
- [x] Read root `debug.log` (blob `ccae211b387e7eadf3dcdd15e1ae67969baab21f`); it confirms `git pull` to `49757a5`, gofmt exit 0, all focused font-face tests pass, and `go test` exit 0.
- [ ] Add an end-to-end navigation test proving the later src URL is not requested after the first valid font is decoded; pending.

Implementation detail: font requests remain in stylesheet/source order and are still recorded in navigation discovery. The loader now calls the existing bounded `fetchResource` boundary one candidate at a time, retaining existing per-resource and aggregate budget enforcement, cancellation checks, observer notifications, and non-fatal fetch/parse errors.


## End-to-end request suppression regression — 2027-01-01

- [x] Add a navigation-level test using an HTTP server and the existing Go Regular SFNT fixture. It asserts the first source is fetched exactly once and the later alternative is never requested after successful decoding.
- [ ] Run gofmt and focused font-face tests locally; pending user feedback.

## Navigation integration coverage follow-up — 2027-01-01

- [x] Read the latest root `debug.log` (blob `b29c67348e85533a9fcdd0e60e605ba277b30235`). It pulled through `deb344c758f3f16d0fff9865f8f00ea8ca211443`; gofmt and the focused font-face tests passed. The test selector did not include `TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource`, so that integration test remains unvalidated by this log.
- [x] Add `TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure` to the existing `page_pipeline_test.go`. It verifies that an HTTP-successful but invalid first font container does not suppress the next valid source request.
- [ ] Run the navigation integration tests and focused font-face tests locally against the current `main` commit.

## Next local validation

```bash
gofmt -w page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestFontFace.*|TestSFNTFontSetRegistersCSSFontFaceAliases|TestSFNTFontSetHonorsCSSUnicodeRange)$' -count=1 -v -timeout=180s
```

## Latest user validation feedback — 2027-01-01

- [x] Read root `debug.log` (blob `fef9171bf507438fed7c7fa3bc544d537643ac4d`). It pulls through `b2e55b9f1a40c3e12d34a741846370acc1f11aeb`; gofmt succeeded and the selected font-face unit tests passed.
- [x] Confirmed the log's selector omitted both navigation-level tests: `TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource` and `TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure`. Their status remains unverified by this log.
- [x] Add `TestNavigateFallsBackToNextFontFaceSourceAfterHTTPFailure` to the existing `page_pipeline_test.go`, covering a 503 response followed by a valid font candidate.
- [ ] Run all three navigation integration tests together with the focused font-face tests against the current main commit.

## Next local validation

```bash
gofmt -w page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestNavigateFallsBackToNextFontFaceSourceAfterHTTPFailure|TestFontFace.*|TestSFNTFontSetRegistersCSSFontFaceAliases|TestSFNTFontSetHonorsCSSUnicodeRange)$' -count=1 -v -timeout=180s
```

## Per-face shared-source precedence — 2027-01-01

- [x] Review the latest root `debug.log` (blob `526c34f97baf10ccde0b7f977cb693f26ae44f10`): it pulled through `74d17491e2319c6f4f1a3d93477f86ae6130fbca`; gofmt and all three navigation fallback tests plus focused font-face tests passed.
- [x] Identify a cross-face ordering edge case: a URL discovered as the first source of one face could be the second source of another face, and the latter must not select it before its own first source is attempted.
- [x] Add per-face candidate eligibility and reuse successfully decoded shared URLs without issuing duplicate requests.
- [x] Add unit and navigation-level regression coverage to the existing `page_pipeline_test.go` for shared URL eligibility across two faces, including cached reuse after the other face's earlier source fails.
- [ ] Run gofmt and focused font-face/navigation tests locally against the new commit, including `TestNavigateReusesSharedFontSourceWithoutBypassingFaceOrder`.

Implementation note: font URLs are now selected from the pending unique request list according to each unresolved face's next unattempted candidate. A successful decoded resource is cached by URL and can satisfy another face only after that face's earlier supported candidates have been attempted. Failed requests and decode failures advance only the affected face's source sequence.


## Compile failure correction — 2027-01-01

- [x] Inspect root `debug.log` (blob `a88e6bd2dfad34ced30073e11813290d0d7cdae0`). It pulled commit `7d260c6595050af36265de8b92281bca82777738`; gofmt failed at `page_pipeline_test.go:28001`, so no tests ran in that invocation.
- [x] Trace the parser error to a missing separator between the `FontFaces` slice and its enclosing stylesheet struct in `TestFontFaceEligibleForResourcePreservesPerFaceSourceOrder`; correct the composite literal without changing its assertions.
- [ ] Run gofmt and focused font-face/navigation tests locally against this fix. Include the shared-source unit and navigation regression tests.



## Shared decoded-font reuse validation — 2027-01-01

- [x] Read root `debug.log` (blob `3116e1d63e68511dc86018d8dae1778cab1b0c13`). It pulled `f10c044bb3112b1708afcf7642123bf59058de9c`; gofmt and the selected font-face/navigation tests passed.
- [x] Confirm the selector omitted `TestNavigateReusesSharedFontSourceWithoutBypassingFaceOrder`; the shared-source navigation integration remains unvalidated by that log.
- [x] Strengthen that existing navigation test to assert that both CSS family aliases are present in the committed `SFNTFontSet`, proving the already-decoded shared URL is reused to register the second face after its earlier source fails.
- [ ] Run gofmt and the complete focused font-face/navigation selector against this commit, including the shared-source integration test.

The current remote `main` was `51a06a370e6fff22f3c8e178f3d1317115211cfd` when this follow-up was prepared. No CI result is used for validation.


## Verify fallback registration, not only network requests — 2027-01-01

- [x] Read root `debug.log` (blob `0b770049bf673104f98821e39e1a0d5bf9c5953c`): it pulled `7dd7573e3bcd0018548064074aac590e57143db0`; gofmt passed and the shared-source navigation test plus focused face tests passed.
- [x] Note that the submitted selector did not run the decode-failure or HTTP-failure navigation tests; its `TestNavigate.FontFace.` alternative does not match their actual names.
- [x] Strengthen both existing fallback navigation tests to assert the successful fallback family is actually present in the committed `SFNTFontSet`, in addition to asserting each URL request count.
- [ ] Run gofmt and all source-order, shared-source, decode-failure, and HTTP-failure navigation regressions with explicit test names.

This closes a validation gap: a later URL being requested is not sufficient evidence that its decoded font was accepted and registered for the intended CSS family. The current `main` base for this change is `1614822cdab2b512dd8f2c53bd283bf5a62f8688`.


## Descriptor-distinct faces sharing a font URL — 2027-01-01

- [x] Read the latest root `debug.log` (blob `0d8c96a2fc08d7904b1220938ba4270d68cc77b8`): it pulled commit `279871faaf5c5ebb1a58b02931bfe39c3bd14199`; gofmt and the selected shared-source/font-face tests passed.
- [x] Confirm that the selector's `TestNavigate.FontFace.` alternative did not execute the decode-failure or HTTP-failure fallback integration tests; their new family-registration assertions remain pending.
- [x] Extend the existing descriptor-deduplication regression to cover same-family/same-URL faces that differ only by style, weight, or stretch, while preserving the original source order and equivalent-descriptor deduplication.
- [ ] Run gofmt and the explicitly named decode-failure, HTTP-failure, shared-source, and descriptor-registration tests against the current main commit.

The test guards against collapsing distinct CSS faces merely because they share a downloaded SFNT resource. Descriptor identity must retain style, weight, stretch, and unicode-range differences, while whitespace/case-equivalent descriptors remain deduplicated.


## Descriptor assertion correction — 2027-01-01

- [x] Read root `debug.log` (blob `cb9f85f2e87e4520ed70da1e2c453e8ed00ed96c`): it pulled commit `a549194692b104bedadb4c5e0ffb0109d1c5612f`; gofmt passed.
- [x] Confirm the explicitly named decode-failure and HTTP-failure navigation tests both ran and passed, as did the shared-source and other focused font-face regressions.
- [x] Diagnose the only failing test: the new descriptor test expected empty style strings, while the CSS face fixtures explicitly supplied `normal` (including whitespace in the first fixture). Registration intentionally preserves the original descriptor text; normalization is used for identity/deduplication only.
- [x] Correct the expected raw style values without changing production behavior or the descriptor identity contract.
- [ ] Re-run the focused descriptor, fallback, shared-source, and font-face tests against this correction.

The user's automated local commit produced commit `17998d0eb541d924646d8c95b80f1791c061f63d` (`debug test`), whose diff contains the updated root test log; the remote `main` branch now points to that commit. The log records the intended test command failing only on the three incorrect style expectations. No production source changes were part of that commit.


## Registered CSS descriptor matching — 2027-01-01

- [x] Read the latest root `debug.log` (blob `847b1511c5f61b5140eb80623bc060154d989b7e`): it pulled commit `82a85ac70294050b44096c79f43a5a97e13f4351`; gofmt and all explicitly selected source-order, shared-source, decode-failure, HTTP-failure, descriptor-identity, and unicode-range tests passed.
- [x] Inspect the current SFNT family matcher and confirm CSS registration descriptors are applied to per-registration face metadata before family matching.
- [x] Add `TestSFNTFontSetMatchesRegisteredCSSFaceDescriptors` to the existing `font_test.go`. It verifies that registered CSS family/style/weight/stretch descriptors determine both the ordered match and the actual face selected by `ShapeText`.
- [ ] Run gofmt and the focused registered-descriptor plus existing SFNT family/style/weight/stretch tests locally against this commit.

The regression uses four distinct SFNT fixtures registered under one CSS family. It checks normal, italic, bold, and condensed requests independently, ensuring that descriptor matching is exercised end-to-end rather than only checking descriptor storage.


## Font matching test coverage follow-up — 2027-01-01

- [x] Read root `debug.log` (blob `99fd97f9d20653ab6c81911e43494153cd8a9d77`): it pulled `47dc905136f5b35dca9ed3f913347faae5fffd8a`; gofmt passed and the selected weight/stretch/static-style tests passed.
- [x] Identify that the submitted selector used `TestSFNTFontSet.` instead of `TestSFNTFontSet.*`; the new `TestSFNTFontSetMatchesRegisteredCSSFaceDescriptors` did not run and remains unverified.
- [x] Review existing family-list parsing and matching coverage. Parsing of quoted/escaped commas and whitespace normalization already has focused tests, but family-list priority had no direct assertion that the actual shaped face follows CSS family-list order.
- [x] Add `TestSFNTFontSetHonorsCSSFontFamilyListPriority` to the existing `font_test.go`. It verifies missing-family skipping, declared family priority over registration order, quoted family names containing commas, and actual `ShapeText` face selection.
- [ ] Run the registered-descriptor, family-list-priority, and related SFNT family/style/weight/stretch tests with an explicit selector that ends in `.*`.

No production matching logic was changed: this step adds end-to-end regression coverage around the existing family-order behavior while keeping the previously omitted descriptor test explicitly pending.


## CSS @font-face duplicate-descriptor error recovery — 2027-01-01

- [x] Fix `parseCSSFontFaceDescriptors` so supported descriptor values are validated before replacing an earlier declaration.
- [x] Preserve earlier valid family, src, style, weight, stretch, unicode-range and font-display values when a later duplicate is malformed.
- [x] Add `TestCSSFontFaceDuplicateDescriptorsIgnoreLaterInvalidValues` to the existing `page_pipeline_test.go`; no new test file or dependency.
- [ ] Run gofmt and focused CSS @font-face parser, duplicate-descriptor, and registration tests against commit `d899328d990a26ca389a53aef0e8b40428b554ee`.
- [ ] Inspect all root `debug.log` and `debug*.log` files after the local run; correlate each log to the tested commit. Ignore CI results.

**Status:** IMPLEMENTED; local validation pending. The regression exercises seven supported descriptors in one declaration list. The production parser now skips malformed declarations before duplicate resolution, preserving CSS declaration-list recovery behavior.


## Duplicate @font-face descriptor validation compile correction — 2027-01-01

- [x] Read the only root `debug*.log` file, `debug.log` (blob `e50e3f2fe8fcaa3b47c16c9813dd7f787e438710`), and correlate it to the user's `debug test` commit `a51a426f3a160896cc8bc76a2a0e55ea3c35e9c5`, whose parent is code commit `a7182796cffa6157ae8e1701b63221c2ac9e46d6`.
- [x] Confirm the log reports a compile-blocking malformed rune literal in `css.go:7869`; gofmt exited 2 and the focused test build exited 1, so no tests executed.
- [x] Correct the single-quote comparison using the unambiguous byte value `0x27`; no parser behavior or test expectations were weakened.
- [ ] Run gofmt and the focused duplicate-descriptor/parser regression selector against the correction commit.
- [ ] Re-read all root `debug*.log` files and correlate the next local result to the exact tested source commit. Ignore CI results.

Correction commit: `9a033e9a71f2c36ca744db18d436fa69e3d1c3f5`.

**Status:** Compile defect corrected in source; validation pending user-local execution.


## Unquoted @font-face family names — 2027-01-01

- [x] Read the only root `debug*.log` file (`debug.log`, blob `a3b0787edd78c531e1340328ecdd2314e6e7aac8)); it pulled correction commit `2e4164185fa88665212fccb0a194e64cd2702fde`, reports gofmt exit 0, and all five duplicate-descriptor/parser regression tests passed.
- [x] Identify a CSS grammar gap: `@font-face`'s `font-family` accepts a quoted string or one or more unquoted custom identifiers, but the parser accepted only quoted strings.
- [x] Add a shared family-name parser for quoted names and unquoted identifier sequences; reject CSS-wide/default keywords and malformed identifier tokens.
- [x] Use the same validation path both when retaining duplicate descriptors and when constructing the parsed `CSSFontFace`.
- [x] Add coverage to the existing `page_pipeline_test.go` for single-token, multi-token, hyphenated, and invalid unquoted family names; update the duplicate-descriptor regression to use the invalid CSS-wide keyword `initial`.
- [ ] Run gofmt and the focused CSS font-face parser/descriptor tests against the current main commit.
- [ ] Inspect every root `debug*.log` after local validation and correlate it to the tested commit. Ignore CI results.

Implementation commits:
- `921763bded51ea5e7b17fc6b8ffa2f57eaeb3719` — accept valid unquoted family-name sequences.
- `3cc283dd902c8934ef82e637d00ce4b824363df9` — add regression coverage and invalid-duplicate fixture update.
- `e7da15bb599a4f230ee5f1612dabe845d678a9c5` — correct the URL fixture in the new test.

**Status:** Implemented; local validation pending.


## Unquoted family parser compile correction — 2027-01-01

- [x] Read the only root `debug*.log` file, `debug.log` (blob `11af4c9538be2136aebe16ef300fd5b3693750b2`). It pulled through `f4b7bfa53f0e35eef2bf43178b8282647a57cd5c`; gofmt exited 0, but the focused test build failed because `parseCSSFontFace` bound the parsed name to `family` while the struct literal incorrectly referenced an out-of-scope `decoded`.
- [x] Correct the struct literal to use the already validated `family` result. No parser validation was relaxed.
- [x] Confirm the submitted test selector also omitted the newly added `TestCSSFontFaceAcceptsUnquotedFamilyNames`; include it explicitly in the next validation command.
- [ ] Run gofmt and all focused @font-face parser/descriptor tests against the correction commit, explicitly including unquoted family coverage.
- [ ] Inspect all root `debug*.log` files after local validation and correlate them to the exact tested source commit. Ignore CI results.

Correction commit: `0adbb98358642273669bbda98c81336929d4eadf`.

**Status:** Compile defect corrected on `main`; local validation pending.


## Escaped whitespace in unquoted font family names — 2027-01-01

- [x] Read the only root `debug*.log` file (`debug.log`, blob `d242528744c78cf03d0937889531a7ba0f93fdae)). It pulled through `bd23d8d7c1876dc17c4123ceccc9fa62d9739914`; gofmt succeeded and all six explicitly selected @font-face parser/descriptor tests passed, including `TestCSSFontFaceAcceptsUnquotedFamilyNames`.
- [x] Identify that splitting unquoted family names with `strings.Fields` incorrectly rejects escaped whitespace within a single CSS identifier.
- [x] Scan unquoted identifier tokens while honoring CSS escapes (including the optional whitespace terminator after hexadecimal escapes), validate their source spelling, and decode each token before joining the family name.
- [x] Extend the existing `TestCSSFontFaceAcceptsUnquotedFamilyNames` table with literal-space and hexadecimal-space escape cases; no new test file.
- [ ] Run gofmt and the focused @font-face parser/descriptor tests against the current main commit.
- [ ] Inspect all root `debug*.log` files after local validation and correlate them to the exact tested source commit. Ignore CI results.

Implementation commits:
- `1976b7d06022fc9f09913e790c71c6e7956931e2` — scan escaped CSS family identifiers.
- `ad9cd5dc85fcf6ed26bc8a265efb78150ebf05f1` — add escaped-space test cases.
- `bf1648bc755d88bbf6873aab7ef76f7a53c2ba46` — correct test fixture escaping to represent one CSS escape.

**Status:** Implemented; local validation pending.


## CSS escaped family parser compile correction — 2027-01-01

- [x] Read the latest root `debug.log` (blob `94122fdc0311669d8944b67cd67a292b70d5a5d7`). It pulled through `2bae0d069ca84b17897ef561f6b93ac6178d0fa7`; gofmt failed on over-escaped Go rune literals in the CSS identifier scanner, and the focused test command failed at compile time.
- [x] Correct the Go rune literals for backslash, newline, carriage return, and form feed in `parseCSSFontFaceFamilyName` and `validCSSFontFamilyIdentifier`.
- [ ] Run gofmt and the focused @font-face parser tests locally against the correction commit.

Correction commit: `1da820372b934c1e9ee59c4a0f0f1eeea9fe87e3`.

**Status:** Compile fix committed; local validation pending. The root log's test command did not execute tests because package compilation failed. CI results are ignored.


## Quoted @font-face family token boundaries — 2027-01-01

- [x] Read the latest root `debug.log` (blob `a6f42c2c4dccbdd3547f136094959924d6953773`). It pulled through `7de7c1acf031ad9670b76b3916f7f84200b7f906`; gofmt succeeded and all six focused @font-face parser/descriptor tests passed, including escaped whitespace. The log does not test the subsequent changes in this section.
- [x] Identify that quoted family parsing only compared the first and last quote. This could accept an unescaped matching quote followed by extra tokens, or raw CSS string newlines, as part of one family name.
- [x] Validate the complete quoted CSS string token before decoding: reject unescaped matching quotes and raw LF/CR/FF, while retaining valid escaped quotes and CSS line continuations.
- [x] Add valid escaped-quote and malformed quoted-token cases to the existing `page_pipeline_test.go`; no new test file.
- [ ] Run gofmt and the focused @font-face parser/descriptor tests against the current main commit.

Implementation commits:
- `5d280954d2a130b9979d5a80c369f9c863b6fca3` — validate quoted string token boundaries.
- `b28092d8355a95f42a0bf7c5d010941f4a6ba28f` — add quoted token regression cases.

**Status:** Implemented; local validation pending. CI results are ignored.


## Unicode-range eligibility before face descriptor ranking — 2027-01-01

- [x] Read the latest root `debug.log` (blob `af9f023c94b3adbf3805c0da5092bd7964592338`). It pulled through `3fec4b8b90ab4b8dbd14e5a97ab9d1a8db6d0dc1`; gofmt succeeded and all six explicitly selected CSS @font-face parser/descriptor tests passed. The current branch head is a later user log commit, but no newer source changes are present in that log.
- [x] Review the SFNT selection pipeline: CSS family/style/weight ordering is computed first, then each candidate face is filtered by its unicode-range before glyph coverage selection.
- [x] Add `TestSFNTFontSetAppliesUnicodeRangeBeforeFaceDescriptorPriority` to the existing `font_test.go`. It proves that an ineligible bold face cannot outrank an eligible regular face for a lowercase character, while the bold face remains preferred for a covered uppercase character.
- [ ] Run gofmt and the explicit Unicode-range, registered-descriptor, family-priority and style/weight matching tests against the current main commit.

The regression protects the ordering boundary between CSS face descriptors and per-character eligibility. It does not alter runtime matching behavior; the current implementation already filters unicode-range-ineligible faces before calling `SelectSFNTFont`.


## Test-log reconciliation and family-list fallback coverage — 2027-01-01

- [x] Re-read every root `debug*.log` file; only `debug.log` exists (blob `9f50b05977cc4cde1eb760e3ebf00d2252549ed3`). It pulled through `5728af0f9f178713c4740271219f2c436397ea38`, but ran the earlier six CSS @font-face parser tests, not the newly added Unicode-range matching test. The latter remains unverified by local feedback.
- [x] Extend the existing `TestSFNTFontSetAppliesUnicodeRangeBeforeFaceDescriptorPriority` with a CSS family-list case: when the preferred family's face excludes the current character through `unicode-range`, the next listed family must be eligible for fallback.
- [ ] Run gofmt and the focused font-set matching tests on the latest `main` commit; inspect all root `debug*.log` files and verify the tested SHA.
- [ ] If this focused suite passes, continue with per-grapheme coverage and shaping fallback behavior. Ignore CI results.


- [x] Correct the new family-list fallback assertions to remain inside `TestSFNTFontSetAppliesUnicodeRangeBeforeFaceDescriptorPriority`; verified the committed function boundaries after the edit.
- [ ] Local gofmt and focused test feedback are still pending for commits after `5728af0f`.


## Invalid unicode-range rejection and descriptor matching test inputs — 2027-01-01

- [x] Read every root `debug*.log`; only `debug.log` exists (blob `ca96069a5a0e73d887c48039227b79bd81c0fc31`). It pulled through `5534eb35d0a513a259d80b735d8e6925f2821634` and ran the focused font-set suite.
- [x] Confirmed Unicode-range face selection and CSS family-list fallback tests passed. The run exposed that `parseCSSFontFaceDescriptors` discarded an invalid `unicode-range` declaration, causing `parseCSSFontFace` to mistake the rule for an unrestricted face.
- [x] Reject an explicitly invalid non-empty `unicode-range` while parsing the complete `@font-face` rule, before the generic invalid-descriptor filtering path.
- [x] Fix the existing registered-face matching test cases to provide the required `FontSize` to `ShapeText`; the previous failures were invalid test inputs, not face-ordering failures.
- [ ] Run gofmt and the focused Unicode-range / registered descriptor / family fallback tests against this commit. Ignore CI results.

Implementation pending local validation.

- [x] Preserve CSS declaration-list recovery: an invalid later duplicate does not erase an earlier valid `unicode-range`; add this regression to the existing SFNT font test file.
- [ ] Validate the final parser recovery and registered descriptor test corrections locally.


## Unicode-range coverage across combining graphemes — 2027-01-01

- [x] Re-read all root `debug*.log` files. Only `debug.log` exists (blob `62120652f10f4528befe54b6a89c565f51d00215`); it pulled through `64ff21552aba04924de84032be5ed465627ab331`, and the focused Unicode-range / registered-descriptor / family-priority suite passed. The test log is recorded in the subsequent `debug test` commit `17a91e8a3738083fb52806e7ab18c70357cde00d`.
- [x] Add regression coverage proving a combining sequence remains one grapheme, a face whose range covers only the base is ineligible for the entire grapheme, an unrestricted fallback remains eligible, and a face covering both base and combining mark is eligible.
- [ ] Run gofmt and the focused Unicode-range / grapheme fallback tests locally against this commit. Ignore CI results.

This locks the current atomic-grapheme fallback policy without changing production behavior.

- [x] Correct the regression input to contain the actual U+0301 combining acute accent (rather than the six literal characters of an escaped spelling).


## Regional-indicator pairing after grapheme extenders — 2027-01-01

- [x] Trace a GB12/GB13 state bug: the regional-indicator counter survived an intervening GCB=Extend scalar, even though the RI pairing rule counts only immediately consecutive RI scalars.
- [x] Reset the RI pairing run on every non-RI scalar while preserving GB9 attachment of combining marks and variation selectors to the preceding grapheme.
- [x] Add a regression to the existing `font_test.go`: RI + combining mark + RI + RI must segment as the first RI-with-mark followed by a pair of the next two indicators.
- [ ] Run gofmt and the focused grapheme regression locally; inspect every root `debug*.log` and correlate the log to the implementation commit. Ignore CI results.

**Status:** Production fix and regression committed; local validation pending. No new dependency or test file.

**Next focused command:**

```bash
go test -p 1 . -run '^TestSFNTGraphemeFallbackResetsRegionalIndicatorPairingAfterExtend$' -count=1 -v -timeout=180s
```


## Unicode 17.0.0 Prepend property correction — 2027-01-01

- [x] Re-read the latest root `debug.log` (blob SHA `6821eacf5bee4b62f488fa381e16c4114b4910ec`). It pulled through `fb0c9040cea68eb53e6d269ed0d5f0ae1f7826fd`, and the focused regional-indicator-after-Extend regression passed. The later `debug test` commit changed only the log and removed one blank line in the test file.
- [x] Cross-check the Unicode 17 grapheme Prepend property against the published property data: U+11A3A ZANABAZAR SQUARE CLUSTER-INITIAL LETTER RA is GCB=Prepend, not Other.
- [x] Correct `isSFNTGraphemePrepend` to recognize U+11A3A.
- [x] Update the existing Unicode 17 Prepend regression table to assert U+11A3A joins the following character; remove the contradictory negative test.
- [ ] Run gofmt and the focused Unicode grapheme/Prepend tests locally against the new implementation commit. Inspect every root `debug*.log` and correlate the result to the exact tested commit. Ignore CI results.

Reference: Unicode grapheme property data lists U+11A3A as Prepend (https://www.unicode.org/Public/17.0.0/ucd/auxiliary/GraphemeBreakProperty.txt; corroborating property listing: https://github.com/llvm/llvm-project/blob/llvmorg-20.1.4/libcxx/utils/data/unicode/GraphemeBreakProperty.txt).

**Status:** Production correction and regression committed; local validation pending. No new test file or dependency.


## CR/LF grapheme control boundaries — 2027-01-01

- [x] Re-read all root `debug*.log` files. Only `debug.log` exists (blob SHA `be0a3dc331f9b50237cf24d557467552a6baf8a7`); it pulled through `55b88e1016ef89ec450a6593a817a5cc4c690ee3` and records gofmt plus all three targeted Unicode grapheme tests passing. A later standalone command ended with exit 1 after the passing test command; it is not counted as a test failure or success.
- [x] Identify a UAX #29 boundary defect: CR and LF have dedicated GCB values rather than GCB=Control, so checking only `isSFNTGraphemeControl` allowed GB9/GB11 attachment immediately after CR/LF.
- [x] Preserve GB3 (CR × LF), but treat CR and LF as mandatory boundaries in GB4/GB5 for every other adjacent pair.
- [x] Extend the existing `TestSFNTGraphemeFallbackBreaksAroundControls` table with CR/LF + Extend and CR/LF + ZWJ cases.
- [ ] Run gofmt and the focused control/grapheme regression tests against this commit; inspect every root `debug*.log` and correlate the tested commit. Ignore CI results.

**Status:** Production fix and regression committed; local validation pending. No new test file or dependency.


## CR/LF follow-on boundary coverage — 2027-01-01

- [x] Reconcile the latest root debug logs against `main`: only `debug.log` exists (blob SHA `be0a3dc331f9b50237cf24d557467552a6baf8a7`). It tests commit `55b88e1016ef89ec450a6593a817a5cc4c690ee3`, not the current CR/LF fix `006e9b7309fde1c852dedbb004d5397d69463d53`; therefore the latest CR/LF fix remains locally unverified.
- [x] Confirmed the prior test function is `TestSFNTGraphemeFallbackRequiresExtendedPictographicBeforeZWJ`; the earlier suggested regex name is valid.
- [x] Extend the existing CR/LF control-boundary table to assert GB4/GB5 behavior after a preserved CRLF pair, for both Extend and ZWJ.
- [x] Clarify in the production comment that CR/LF need explicit handling because their GCB values are not Control.
- [ ] Run gofmt and the focused CR/LF, ZWJ, Unicode 17 Prepend, and RI-pairing tests against the latest commit. Ignore CI results.

**Status:** Follow-on regression coverage committed; local validation pending.


## Correct Unicode 17 Prepend membership for U+11A3A — 2027-01-01

- [x] Reconcile the latest root `debug.log` (blob SHA `c59b0fc3ca4614e15efa4b911e1235002e5ec911`): it pulled `e4e3f278b60b6d5827391c20f6c24e`, gofmt succeeded, and all four selected grapheme tests passed. The RI-after-Extend regression was not included in that command and remains a separate validation item.
- [x] Recheck the authoritative Unicode 17.0.0 GraphemeBreakProperty.txt listing: the Prepend list includes U+113D1 TULU-TIGALARI REPHA, but does not include U+11A3A ZANABAZAR SQUARE CLUSTER-INITIAL LETTER RA. The prior local assumption that U+11A3A is Prepend was incorrect; the Unicode 17 file lists 27 Prepend code points and omits U+11A3A.
- [x] Remove U+11A3A from `isSFNTGraphemePrepend` and invert the existing regression so U+11A3A followed by a letter forms separate clusters.
- [x] Inspect root `debug.log` (blob SHA `900b4dd67080b85bb7573e2ee9d76426ba88e4dd`): it pulled through `b63a1a55fab59dde054f27898c32f0205c37b95d`; gofmt and the four logged CR/LF, ZWJ, and Unicode 17 Prepend tests passed. The logged command did not include the RI-after-Extend test, so that regression remains unverified.

Reference: Unicode 17.0.0 GraphemeBreakProperty.txt, Prepend section (lines 21–37; U+11A3A is absent): https://git.suckless.org/libgrapheme/file/data/GraphemeBreakProperty.txt.html

**Status:** Corrective production change and regression committed; local validation pending. This supersedes the earlier U+11A3A Prepend assumption above.


## Exhaustive Unicode 17 Prepend membership regression — 2027-01-01

- [x] Verify the latest root test log against current `main`: only `debug.log` exists (blob SHA `900b4dd67080b85bb7573e2ee9d76426ba88e4dd`); it pulled implementation commit `b63a1a55fab59dde054f27898c32f0205c37b95d`. The focused CR/LF, ZWJ, and Prepend tests passed after gofmt.
- [x] Preserve the explicit outstanding validation note: the log command did not run `TestSFNTGraphemeFallbackResetsRegionalIndicatorPairingAfterExtend`.
- [x] Expand the existing Unicode 17 Prepend test to assert every one of the 27 code points in the property, plus representative adjacent/non-member values including U+11A3A.
- [x] Inspect root `debug.log` (blob SHA `12ff641021f193721596300a2f69dae3328ecc3e`): it pulled through `e4dc111ee57493625c7f04953a985312a30fe5e8`; gofmt and the focused CR/LF, ZWJ, and Unicode 17 Prepend test command passed, including all 27 membership assertions and the negative examples. The RI-after-Extend test was not in that logged regex and remains unverified.

**Status:** Exhaustive property-membership regression committed; local validation pending. No new test file or dependency.


## Verify grapheme attachment for every Unicode 17 Prepend code point — 2027-01-01

- [x] Confirm the exhaustive 27-code-point membership test passed in root `debug.log` (blob SHA `12ff641021f193721596300a2f69dae3328ecc3e`), after pulling test commit `e4dc111ee57493625c7f04953a985312a30fe5e8`.
- [x] Extend the same existing test loop so every listed Prepend code point is also verified to remain in the same grapheme cluster as a following ordinary letter; this checks the integrated segmentation rule, not only the property predicate.
- [ ] Run gofmt and the focused Prepend, CR/LF, ZWJ, and RI-after-Extend regressions. The RI regression is deliberately included this time. Ignore CI results.

**Status:** Integrated Prepend segmentation regression committed; local validation pending. No new test file or dependency.


## Unicode 17 Indic_Conjunct_Break range integrity — 2027-01-01

- [x] Review the Unicode 17 InCB lookup tables for Consonant, Extend, and Linker; they are binary-searched and therefore depend on sorted, non-overlapping ranges.
- [x] Add one table-driven integrity regression to the existing `font_test.go`, checking every range's ordering, endpoints, and immediately adjacent non-members for all three InCB properties.
- [ ] Run gofmt and the focused Indic-conjunct / grapheme tests locally against the implementation commit.
- [ ] Include `TestSFNTGraphemeFallbackResetsRegionalIndicatorPairingAfterExtend` in the same local run; the latest `debug.log` selector omitted it.

**Status:** Regression committed; local validation pending. No production behavior changed and no new test file was added.


## InCB Linker integrity test compile correction — 2027-01-01

- [x] Read root `debug.log` (blob SHA `4402f40b5c30f1468b907068e5cedb9b698403bf`): it pulled through `ee55d8d19c76a2142f23be1ebf0198d698d13192`; gofmt succeeded, but test compilation failed because the new test referenced a nonexistent `indicConjunctLinkerRanges`.
- [x] Confirm Linker is intentionally represented by an explicit switch predicate, not a range table.
- [x] Change the integrity regression to validate the actual Consonant and Extend range tables and explicitly enumerate all 20 Unicode 17 Linker members plus representative non-members through `isIndicConjunctLinker`.
- [ ] Run gofmt and focused InCB / grapheme tests locally against the correction commit, including the RI-after-Extend regression.

**Status:** Test compile defect corrected; local validation pending. No production behavior changed and no new test file was added.


## Complete Hangul grapheme boundary coverage — 2027-01-01

- [x] Inspect every root `debug*.log`: only `debug.log` exists (blob SHA `a8761fb50508977aafeb03ee13bbf775957f99a9`). It pulled through `c10836ef0de33364b6272a061971073f4e637526`; gofmt and the focused Indic / Unicode 17 Grapheme / CR-LF / ZWJ / RI-after-Extend suite all passed. Current HEAD at inspection was `745cd6823034299b8ebbc046da2232f54e3c0734`, a log-only commit after the tested implementation.
- [x] Review the GB6-GB8 implementation and existing test coverage; the prior single L+V+T example did not exercise each allowed transition or meaningful forbidden transitions.
- [x] Extend the existing `font_test.go` with a table covering all ten permitted GB6-GB8 transitions, five forbidden transitions, and endpoints / adjacent non-members of all six Hangul Jamo class ranges.
- [ ] Run gofmt and the focused Hangul / grapheme regression tests locally against the implementation commit. Ignore CI results.

**Status:** Regression coverage committed; local validation pending. No production behavior changed and no new test file or dependency was added.

**Next focused commands:**

```bash
gofmt -w font_test.go
```

```bash
go test -p 1 . -run '^(TestSFNTGraphemeFallbackCoversHangulGB6ThroughGB8|TestSFNTGraphemeFallbackKeepsHangulPrependAndEmojiTags|TestSFNTGraphemeFallbackKeepsCombiningAndJoinSequences|TestSFNTGraphemeFallbackBreaksAroundControls|TestSFNTGraphemeFallbackRestrictsZWJJoiningToExtendedPictographic|TestSFNTGraphemeFallbackRequiresExtendedPictographicBeforeZWJ|TestSFNTGraphemeFallbackPairsRegionalIndicatorsAndSeparatesNextPair|TestSFNTGraphemeFallbackResetsRegionalIndicatorPairingAfterExtend)$' -count=1 -v -timeout=180s
```


## Variable-font CSS style fallback axes — 2027-01-01

- [x] Inspect CSS style matching and variable-axis instantiation together; confirm the matcher can select an oblique-only variable face for an italic request and an italic-only face for an oblique request.
- [x] Fix style-coordinate derivation so an italic request uses the slnt axis at CSS's default 14deg when no ital axis exists, and an oblique request uses ital=1 when no slnt axis exists.
- [x] Preserve explicit `ital` and `slnt` coordinates as higher priority than CSS-derived fallback values.
- [x] Extend the existing `TestCSSFontStyleDrivesOpenTypeItalicAndSlantAxes` in `font_test.go`; no new test file or dependency.
- [ ] Run gofmt and the focused variable-font style-axis test locally against the latest main commit; inspect all root `debug.log` and `debug*.log` files and correlate the test run to the exact commit. Ignore CI results.

**Status:** Production fix and focused regression committed; local validation pending.

**Commits:** `80b8c258a7e33c1f799a37cbfb6fcc8fd6e2c877` (production); `ad36f9bccbc3b343febd06ad6483e295c0dd5df6` (regression).


## Unicode variation-sequence fallback coverage — 2027-01-01

- [x] Trace the cmap Format 14 lookup through `SelectSFNTFont`: an unsupported variation sequence returned glyph ID zero, but the fallback selector silently retained the base character's ordinary cmap glyph and accepted the face.
- [x] Require an explicit cmap Format 14 default or non-default mapping whenever a base character is followed by a Unicode variation selector; continue searching later fallback faces when no mapping exists.
- [x] Extend the existing `TestFontCmap14MapsDefaultAndNonDefaultVariationSequences` in `font_test.go`: a base-only face must lose to a later face with the requested non-default UVS mapping, and an unsupported sequence must not be accepted by either face.
- [ ] Run gofmt and the focused cmap Format 14 / font fallback tests locally against the latest `main` commit. Inspect all root `debug.log` and `debug*.log` files and correlate the result to the exact commit. Ignore CI results.

**Status:** Production fix and regression committed; local validation pending. No new test file or dependency.

**Commits:** `50575009a6e1eb12fae068d71f22a31b5b998fd2` (production); `cdeca0e0291d0eb5e21a3c185618839d62a97566` (regression); `896906a5fd7e3e18499b7230bf4914b72e4c785c` (test literal correction).


### Validation feedback and correction — 2027-01-01

- [x] Read the root `debug.log` submitted for commit `7a8e8ff22ada33928967cf69c02bb08ba89406da`; the focused test command failed at compile time, before tests ran.
- [x] Fix the regression fixture's redeclaration of the existing `cmapOffset` local and compare the package sentinel directly instead of using an unimported `errors.Is`.
- [ ] Re-run gofmt and the focused cmap Format 14 / variable-font tests against the correction commit; inspect all root `debug.log` and `debug*.log` files afterward.

**Correction commit:** `820588d45f8ddc57c66905ef53cd5eee5fc2f7ba`. Test status remains pending; the earlier failed run is not counted as a test failure in production behavior because compilation stopped first.


## Reject unitless numeric CSS font-stretch values — 2027-01-01

- [x] Reconcile the latest root `debug.log` (blob SHA `e1c4e2b36a9c5d7e638160cf484b700c64caeb8f`): it pulled through `e87ee739d0d90e0f2f1809d240e3ac84f5de0ce1`, gofmt succeeded, and the focused cmap Format 14 / variable-font style-axis tests all passed.
- [x] Trace CSS `font-stretch` parsing into variable `wdth` axis instantiation and face ranking. The numeric parser accepted a bare string such as `125` as if it were `125%`, although CSS font-stretch numeric values require a percentage unit.
- [x] Reject unitless numeric values by falling back to normal stretch (100%), while preserving valid keywords and percentages including `0%` and fractional percentages.
- [x] Extend the existing `TestCSSFontStretchParsingAndDirectionalMatching` and `TestSFNTFontStretchDrivesVariableWidthAxis` cases in `font_test.go`; no new test file.
- [ ] Run gofmt and the focused CSS font-stretch / variable-axis / font matching tests against the latest main commit. Inspect every root `debug*.log` and correlate the feedback with the exact tested SHA. Ignore CI results.

**Status:** Production validation fix and regressions committed; local validation pending.


### Font-stretch validation feedback — 2027-01-01

- [x] Read every root `debug*.log`; only `debug.log` exists (blob SHA `d1b5be93457ad6b31e56717a88debcfc76cff0e5`).
- [x] Confirm `git pull` fast-forwarded through `9c28564e2f6d93e12da45cf829100dcf38b721c0`, which contains the unitless `font-stretch` correction, and `gofmt` completed successfully.
- [x] Verify the submitted test command was still the previous cmap Format 14 / italic-axis selector; it passed, but it did not execute `TestCSSFontStretchParsingAndDirectionalMatching` or `TestSFNTFontStretchDrivesVariableWidthAxis`.
- [ ] Run the focused font-stretch tests against the correction commit before marking this production fix validated.

**Status:** New font-stretch fix is synchronized and formatted, but its dedicated regression tests remain unverified. Do not treat the unrelated passing test run as validation.


## CSS @font-face format() hint lists — 2027-01-01

- [x] Reconcile the latest root `debug.log` (blob SHA `64ffad5930bec3c1d82b820e94ba5d3e9abb7ca6`): it pulled through `949465798e3ca078325851951f045c5b731f5412`, ran gofmt, and passed both dedicated CSS font-stretch tests. The prior font-stretch correction is now locally validated.
- [x] Trace `@font-face src` parsing and SFNT source eligibility. The parser treated `format("woff2", "truetype")` as an empty format hint because it attempted to decode the entire comma-separated list as one identifier; an empty hint is accepted as an unspecified format, so valid multi-format candidates could be misclassified.
- [x] Parse the comma-separated `format()` hint list and mark a candidate supported when at least one listed format is `truetype`, `opentype`, or `sfnt`. If all valid hints are unsupported, preserve an unsupported hint so the SFNT loader skips that candidate.
- [x] Extend the existing `font_test.go` with coverage for supported formats after and before unsupported hints, all-unsupported lists, and case-insensitive format names. No new test file or dependency.
- [ ] Run gofmt and the focused CSS font-src parser / SFNT source-eligibility tests against the latest `main` commit. Inspect every root `debug*.log` and correlate the test run to the exact tested SHA. Ignore CI results.

**Status:** Production parser fix and regression tests committed; local validation pending. The current change only handles `format()` lists; `tech()` capability filtering remains outside this focused correction.

**Commits:** `04289c13ef91b8243c39aa4e231cc4c92dbeaf0c` (parser); `7df3204a5d9cee5e093a5d43b56cc335c82770a3` (tests).


## CSS @font-face src tech() capability hints — 2027-01-01

- [x] Reconcile root `debug.log` (blob SHA `add75dc33f81e2957ebad7ad1116332abb4de45b`): it pulled through `aeaca580cd44f3135d56e6096bdb4eed1245df2a`, ran gofmt on the CSS parser and font tests, and passed the four format-list cases plus the existing CSS face alias registration test. The prior `format()` change is locally validated.
- [x] Trace the `tech()` source hint path. The previous parser discarded technology requirements entirely, so SFNT loading could accept a source that requires a technology the renderer does not implement.
- [x] Preserve `tech()` hints on each URL candidate. Treat `variations` as supported because variable-font axes are implemented; reject unknown or unsupported technology requirements rather than silently loading the source without its required capability. Every technology named in a single tech() hint list is required; if any listed technology is unsupported, the URL candidate is skipped.
- [x] Add regression coverage in the existing `font_test.go` for variable fonts, unsupported COLRv1, mixed supported/unsupported hints, and unsupported AAT features. No new test file or dependency.
- [ ] Run gofmt and focused format()/tech() parser and source eligibility tests against the latest `main` commit. Inspect all root `debug*.log` files and match the test run to the exact SHA. Ignore CI results.

**Status:** tech() parsing and conservative SFNT capability filtering committed; local validation pending. This renderer currently advertises only the `variations` tech hint as supported; color-font, AAT, and other unimplemented requirements are intentionally skipped.

**Commits:** `aa751006bb8959eaabf71ea1481ef61d0553ca9e` (tech parser); `f27d53c95e03d83cc9b485745ee6a306ae91814a` (SFNT eligibility); `b04c7fca21bd2593081a75e052e7e17a551aff92` (tests).


### tech() mixed-list test correction — 2027-01-01

- [x] Read the latest root `debug.log` (blob SHA `d93cf4890fc5ab7146fc99e7ecfcc0dbf7f2d0c3`). It pulled through `20d5c8363f6e7a87f1866bafd7427123d7467ecc`, ran gofmt, and passed the format() list cases plus CSS face alias registration. The tech() test failed only in the mixed `color-COLRv1, variations` case: the test expected true although the renderer does not implement COLRv1.
- [x] Check the current CSS Fonts Level 4 source-selection rules: a URL candidate must be skipped if **any** declared font technology is unsupported. The comma-separated values inside one `tech()` are cumulative requirements, not alternatives. This differs from the comma-separated list of separate URL candidates in `src`, which provides fallback alternatives.
- [x] Keep the production eligibility logic fail-closed (it already rejects a candidate as soon as any technology hint is unsupported); correct the regression's mixed-list expectation to false and rename it to state that every listed technology is required.
- [ ] Run gofmt and the focused format()/tech() / SFNT face-registration tests against the correction commit. Inspect every root `debug*.log` and correlate the test run to the exact SHA. Ignore CI results.

Reference: CSS Fonts Module Level 4, “Selecting items in the src” (unsupported font technologies cause the URL resource to be skipped): https://www.w3.org/TR/css-fonts-4/#font-face-src.
**Status:** The reported failure was an incorrect regression expectation, not a production-code defect. Test correction committed; local validation pending.
**Correction commit:** `7dd6d3148d02f707592537e0d8217a10ef246985`.


## Ignore function-like text inside @font-face source URLs — 2027-01-01

- [x] Reconcile every root `debug*.log`: only `debug.log` exists (blob SHA `682e7b0480918a9d1e6c2525854b8de175bc8e48`). It pulled through `ec20f01d13246cff2c74bf732920a7a7592684db`; gofmt completed, and the focused format-list, tech-list, and SFNT face-alias tests all passed. The test command itself exited 0; a later wrapper/terminal step reported exit 1, which is not treated as a test failure.
- [x] Confirm the prior mixed-list failure was only a bad expectation. `tech(color-COLRv1, variations)` is now expected to be rejected because every technology in one `tech()` list is required.
- [x] Find a source-parser edge case: the old `strings.Index("tech("` / `strings.Index("format("` logic searched raw URL text as well as descriptors. A quoted URL containing a path segment such as `/fonts/tech(color-COLRv1).ttf` could be incorrectly rejected as requiring COLRv1.
- [x] Add a balanced top-level CSS function-argument scanner that skips quoted strings, escapes, and nested functions; use it for both `format()` and `tech()`.
- [x] Extend the existing `font_test.go` with regressions for function-like text inside quoted URLs and real descriptors following such URLs. No new test file.
- [ ] Run gofmt and focused format()/tech() parsing, source eligibility, and SFNT registration tests against the latest main commit. Inspect all root `debug*.log` files and correlate the run to the exact SHA. Ignore CI results.

**Status:** URL/descriptor token-boundary fix and regression committed; local validation pending. No new dependency or test file.

**Commits:** `df8ea588aee18cc507089b6ec659f6112f616d54` (scanner and parser integration); `9b3df4578a91e88c3811b00831b77e9eb361ae9d` (escape literal correction); `2de77c7a8da0ba24eff2c02d6057b14a33327d84` (regression).


## Repair malformed quote escape in CSS font-face scanner — 2027-01-01

- [x] Inspect every repository-root test log: only `debug.log` exists (Blob SHA `a062aef5a6f3d79b039abc8aa76f1886d9a6ee4b`). It pulled through `8d3946c3217e2d0b3306a3fd003fbc41ccf25403`; `gofmt -w css.go font_test.go` exited 2 and the focused CSS font-face tests exited 1 at compile time.
- [x] Locate the malformed single-quote rune literal in `cssFontFaceFunctionArgument`: the source contained two backslashes before the quote, terminating the rune literal incorrectly.
- [x] Correct the literal to the valid Go escaped-single-quote form. Existing `TestCSSFontFaceHintsIgnoreFunctionLikeURLText` already exercises URL text, nested function scanning, and actual descriptors; retain the module's existing test file.
- [ ] Run gofmt on `css.go` and `font_test.go`.
- [ ] Run focused CSS @font-face format/tech/source-scanner and SFNT face-registration tests against this exact commit.
- [ ] Inspect all repository-root `debug.log` and `debug*.log` files, record each Blob SHA and test/commit correspondence, and update this status. Ignore CI results.

**Status:** Production compile defect corrected in source; local validation pending. No new test file or dependency.

**Next focused command:**

```bash
gofmt -w css.go font_test.go
go test -p 1 . -run '^(TestCSSFontFaceFormatHintListsSelectSupportedSFNTFormat|TestCSSFontFaceTechHintsFilterUnsupportedSFNTRequirements|TestCSSFontFaceHintsIgnoreFunctionLikeURLText|TestSFNTFontSetRegistersCSSFontFaceAliases|TestFontFaceRegistrationIgnoresUnsupportedFormatForSharedURL)$' -count=1 -v -timeout=180s
```


## Local @font-face source resolution against configured SFNT fonts — 2027-01-01

- [x] Reconcile root debug files: only `debug.log` exists (Blob SHA `545e67a12bf6da60fbe00564897284a92de1ad92`). It pulled through `9f587491d684a53999c0113238e0991f382f57d1`; gofmt and all five focused CSS font-face scanner/registration tests passed. The log does not contain a full-suite run.
- [x] Add a bounded `local()` provider backed only by fonts explicitly configured through `WithSFNTFont` or `WithSFNTFontSet`; do not inspect host-installed fonts.
- [x] Resolve local family and family-plus-subfamily names before remote URL candidates, and mark a face resolved so later URL fallbacks are not fetched.
- [x] Merge local and downloaded registrations back into CSS @font-face rule order before constructing the page-owned font set.
- [x] Add a navigation regression to the existing `page_pipeline_test.go` proving a configured local font is aliased, selected by CSS family, and suppresses the later remote fallback request.
- [ ] Run gofmt and the focused local/remote @font-face navigation tests against the exact commit. Inspect every root `debug*.log` file and correlate its contents and Blob SHA with the tested commit. Ignore CI results.

**Status:** Implementation and regression committed; local validation pending. The local provider intentionally covers only caller-configured SFNT fonts; operating-system font discovery and PostScript-name matching remain unsupported.

**Next focused command:**

```bash
gofmt -w font_raster.go page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateResolvesCSSFontFaceLocalSourcesFromConfiguredSFNTFonts|TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestNavigateFallsBackToNextFontFaceSourceAfterHTTPFailure|TestSFNTFontSetRegistersCSSFontFaceAliases)$' -count=1 -v -timeout=180s
```


## CSS @font-face src order with local fallback — 2027-01-01

- [x] Reconcile root log Blob SHA `ae7d808fcdbda3613b19a03e83d3f1fa49b212d0`: it pulled implementation/test HEAD `73f9ae8863461597af5629e00b54c6c69dcfcd10`; gofmt and all five focused local/remote font-face tests passed. A separate broad `go test -timeout=60s` invocation failed three unrelated existing font tests (`TestSFNTShaperVariationSequences`, `TestSFNTMongolianFreeVariationSelectorsStayWithBaseGlyph`, `TestCSSFontStretchCoordinatePreservesFractionalValues`); do not claim full-suite success.
- [x] Preserve CSS `src` order: an available local source must not bypass a preceding remote candidate.
- [x] Retry matching local sources after every preceding supported remote URL has been attempted and failed.
- [x] Cover URL-first success and URL-first failure followed by local fallback in the existing navigation test.
- [ ] Run gofmt and the focused navigation tests against the exact source commit; inspect all root `debug*.log` files and correlate Blob SHAs. Ignore CI.

**Status:** Implementation and regression committed; local validation pending.

**Next focused command:**

```bash
gofmt -w page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateResolvesCSSFontFaceLocalSourcesFromConfiguredSFNTFonts|TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestNavigateFallsBackToNextFontFaceSourceAfterHTTPFailure)$' -count=1 -v -timeout=180s
```


### Validation and source-order follow-up — 2027-01-01

- [x] Read the latest root log: only `debug.log` exists; Blob SHA `ae7d808fcdbda3613b19a03e83d3f1fa49b212d0`. It pulled `main` through `73f9ae8863461597af5629e00b54c6c69dcfcd10`; gofmt exited 0 and all five focused local/remote font-face tests passed (exit 0).
- [x] Record unrelated broad test failures: `TestSFNTShaperVariationSequences`, `TestSFNTMongolianFreeVariationSelectorsStayWithBaseGlyph`, and `TestCSSFontStretchCoordinatePreservesFractionalValues` failed under `go test -timeout=60s`. Full-suite success is not claimed.
- [x] Preserve CSS `src` order: a configured `local()` face no longer bypasses an earlier supported remote URL; after each failed URL attempt, the resolver advances to a later matching local source.
- [x] Add navigation coverage for URL-first success (downloaded font wins) and URL-first failure (configured local font is selected).
- [x] Correct registration handoff so newly resolved local faces are appended once and entered in the shared resolved-face set.
- [ ] Run gofmt and focused navigation tests against current `main` HEAD `1c00bb1430936a17bc0b38f21fd9ca97118b186b`; inspect the next root debug log and correlate its Blob SHA to this exact commit.

**Commits:** implementation and regression `642527610e307415642a1113e5881948c81cff7b`; registration handoff correction `4e1103731912b09b369778c882124b641a6b8da0`; comment correction `1c00bb1430936a17bc0b38f21fd9ca97118b186b`.

**Status:** Source-order implementation and regression committed; local validation pending. Ignore CI results.

**Next focused command:**

```bash
gofmt -w page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateResolvesCSSFontFaceLocalSourcesFromConfiguredSFNTFonts|TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestNavigateFallsBackToNextFontFaceSourceAfterHTTPFailure)$' -count=1 -v -timeout=180s
```


## PostScript-name matching for configured local() fonts — 2027-01-01

- [x] Extend the SFNT name-table reader to expose PostScript name ID 6 using existing bounds validation and platform/language ranking.
- [x] Extend configured-font `local()` matching to accept PostScript names while preserving family and family-plus-subfamily matching.
- [x] Add an end-to-end navigation regression to the existing `page_pipeline_test.go` using Go Regular's `Go-Regular` PostScript name; no new test file or dependency.
- [ ] Run gofmt and focused SFNT name / local() navigation tests against the exact commit; inspect root `debug.log` and all visible `debug*.log` files and correlate the pulled source SHA. Ignore CI results.

**Status:** Production implementation and regression committed; local validation pending. `local()` remains limited to fonts explicitly configured in the browser's SFNT font set; operating-system font discovery is not included.


## Cache SFNT PostScript metadata in the immutable face set — 2027-01-01

- [x] Reuse the PostScript name already parsed by `NewSFNTFontSet`; store it in immutable `sfntFaceInfo`.
- [x] Remove repeated `FontContainer.Names()` / name-table copying and decoding from every CSS `local()` candidate comparison.
- [x] Add a focused assertion to the existing font-set matching test that the PostScript name is cached correctly.
- [x] Correct the SFNTFontSet capability comment: configured `local()` aliases are supported; only host font discovery remains unsupported.
- [ ] Run gofmt and focused SFNT font-set plus local() navigation tests against current `main`; inspect root debug logs and correlate the pulled source SHA. Ignore CI.

**Status:** Optimization and regression committed; local validation pending. No host-installed font enumeration is introduced.


## Cache normalized SFNT local() aliases — 2027-01-01

- [x] Read root `debug.log` (blob `040b0f0dae4d95431536950781c7967c82704f72`): it pulled through `fcdad48776e6586952c741acf41a08154d13b7d7`; gofmt and both selected local()/SFNT matching tests passed. The broader suite still reports three existing failures: variation-sequence coverage, Mongolian free variation selectors, and fractional CSS font-stretch coordinates.
- [x] Cache normalized original SFNT family, full-name, and PostScript-name aliases during `NewSFNTFontSet`.
- [x] Reuse those immutable aliases during CSS `local()` resolution instead of normalizing names for every candidate comparison.
- [x] Extend the existing `font_test.go` SFNT family/style/weight test to assert all cached aliases.
- [ ] Run gofmt and the focused local-font and SFNT matching tests against the new commit.

The cached aliases intentionally describe the physical SFNT name table, not the mutable CSS family alias applied by `@font-face` registration. This keeps `local()` resolution stable when the same font is registered under one or more CSS family names.


## Index configured SFNT local() aliases — 2027-01-01

- [x] Read root `debug.log` (blob `74a045ed215975e495f5416a74af9205c88fb09c`): it pulled `d64b16f9eca24a341db2c218e2d57763f4231aea`; gofmt and both focused SFNT/local() tests passed. The full suite still has the three previously recorded failures (variation-sequence coverage, Mongolian free variation selectors, and fractional font-stretch parsing).
- [x] Build a per-`SFNTFontSet` index for normalized family, full-name, and PostScript aliases at construction time.
- [x] Resolve CSS `local()` aliases through the index rather than scanning every configured font for every source candidate.
- [x] Preserve first-configured-font precedence for duplicate aliases and cover all aliases, unknown names, and duplicate family names in the existing `font_test.go` test.
- [ ] Run gofmt and focused SFNT/local() tests against this commit.

The alias index is immutable after construction. The first configured font remains the winner for colliding names, preserving the previous ordered-scan behavior.


- [x] Preserve Go's full Unicode `strings.EqualFold` behavior for uncommon simple-fold pairs: use the lowercase alias index as the fast path, then fall back to the prior ordered comparison only when the indexed candidate does not match. This prevents the optimization from narrowing accepted local font names.


## Validate indexed configured local() alias precedence — 2027-01-01

- [x] Inspect root `debug.log` (Blob SHA `a24bbf94ad6a78fd840b6eec5fe4248d85def542`): it pulled source commit `b8440910646ec44ffdfb9c51e9b58d372aa4193e`; gofmt exited 0; the navigation local-source test passed.
- [x] Identify the focused SFNT test failure: the test incorrectly expected the second configured face for a family alias shared by both fixtures, while the documented and separately asserted contract is first-configured-face precedence. The lookup result was correct; the test expectation was inconsistent.
- [x] Correct the existing test to expect the first configured bold face for the colliding family alias, and the regular face for its unique full-name and PostScript aliases.
- [ ] Re-run gofmt and focused local alias/navigation tests against this commit; inspect root `debug*.log` and correlate the pulled source SHA. Ignore CI.

**Status:** Validation exposed a regression-test expectation error, not a production lookup defect. The test correction is committed; local validation is pending.


## Unicode simple-fold regression for indexed local() aliases — 2027-01-01

- [x] Read root `debug.log` (Blob SHA `b9187736bf73b20e8108fea465c604e443baa62d`): it pulled `9f31d69201c59593501bbfa383b511dab389b987`; gofmt and both focused SFNT/local() tests passed.
- [x] Add a regression to the existing `TestSFNTFontSetMatchesCSSFamilyWeightAndStyle` for a Unicode simple-fold pair whose lowercase spellings differ (long-s `ſ` and ASCII `s`).
- [x] Exercise the fallback scan after the lowercase index misses, ensuring the optimization preserves the previous `strings.EqualFold` behavior.
- [ ] Run gofmt and focused SFNT/local() tests against this commit; inspect root `debug*.log` and correlate the pulled source SHA. Ignore CI.

**Status:** Previous focused tests pass. Unicode fallback regression is committed; validation of the new assertion is pending.


## Validate Unicode-fold local alias matching and local unicode-range handoff — 2027-01-01

- [x] Read the latest root `debug.log` (Blob SHA `849e03df9c87971eee3e22281de08f7733463a3d`). It pulled source commit `4d693a1e2610e2d48100b4c44e033b37a2d69dbe`; gofmt exited 0 and both explicitly selected SFNT/local-source tests passed, including the Unicode simple-fold regression.
- [x] Add a regression to the existing `page_pipeline_test.go` for a configured `local()` source with a CSS `unicode-range` descriptor.
- [x] Verify local source resolution preserves the descriptor, marks the originating face as registered, and applies the range to the resulting page-owned SFNT face.
- [ ] Run gofmt and the focused local-registration/unicode-range tests against this commit; inspect the next root `debug*.log` and correlate its pulled source SHA. Ignore CI.
 
**Status:** Previous Unicode alias regression is validated. Local `unicode-range` handoff regression is committed and awaits user-local validation. No new test file or dependency.


## Validate local() unicode-range through the shaping pipeline — 2027-01-01

- [x] Inspect root `debug.log` (Blob SHA `486f0b0307c1bf50e2024856d6fddcc642d2086d`): it pulled `e5ed47046956c37a07c957de8d81378429daea36`; gofmt exited 0 and all five focused unicode-range, SFNT alias, and local-source tests passed.
- [x] Extend the existing local-registration regression beyond metadata checks to shape adjacent in-range/out-of-range graphemes through the extended font set.
- [x] Assert the in-range grapheme receives a real glyph from the configured local font while the excluded grapheme remains an explicit glyph-zero last-resort cluster.
- [ ] Run gofmt and the focused local unicode-range shaping tests against this commit; inspect root debug logs and correlate the pulled source SHA. Ignore CI.

**Status:** Registration metadata and descriptor propagation are validated. This additional shaping-path assertion is committed and awaits local validation; no new test file or dependency.
