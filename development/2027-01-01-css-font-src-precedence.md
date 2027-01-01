# CSS @font-face src candidate precedence

Date: 2027-01-01

## Plan and status

- [x] Preserve each @font-face rule's source-order identity on registrations.
- [x] Keep the first successfully decoded SFNT URL candidate for each rule; a failed earlier candidate leaves later candidates eligible.
- [x] Load font URLs sequentially and skip alternatives once all referencing active faces have succeeded.
- [x] Preserve shared URLs when another unresolved face still needs them.
- [x] Add unit and navigation-level request-count regression tests in the existing `page_pipeline_test.go`.
- [x] Review root `debug.log`: it pulled through `deb344c758f3f16d0fff9865f8f00ea8ca211443`; gofmt and focused font-face tests passed. The command did not include `TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource`, so that integration test remains unvalidated by that log.
- [ ] Run the expanded local tests below against the current `main` commit.

## Implementation

The navigation pipeline fetches supported SFNT `@font-face` candidates in stylesheet/source order through the existing bounded `fetchResource` boundary. A successful parse registers the font for its owning face; failed fetches, non-success HTTP statuses, and invalid font containers remain non-fatal and leave later candidates eligible. A later URL shared by multiple faces is retained while any active referencing face remains unresolved.

## Follow-up coverage

- `TestFontFaceResourceNeededSkipsResolvedSourceAlternatives` covers shared URL eligibility and skipping resolved alternatives.
- `TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource` covers suppressing the later network request after the first candidate succeeds.
- `TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure` covers fetching and accepting the next source after an earlier HTTP-successful response contains invalid font data.

`DEVELOPMENT_PLAN.md` is 4.1 MB; focused status is tracked here to avoid rewriting the historical plan through the GitHub file update path.

## Next local validation

```bash
gofmt -w page_pipeline.go page.go page_pipeline_test.go
go test -p 1 . -run '^(TestNavigateFetchesOnlyFirstSuccessfulFontFaceSource|TestNavigateFallsBackToNextFontFaceSourceAfterDecodeFailure|TestFontFace.*|TestSFNTFontSetRegistersCSSFontFaceAliases|TestSFNTFontSetHonorsCSSUnicodeRange)$' -count=1 -v -timeout=180s
```
