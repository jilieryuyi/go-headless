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
