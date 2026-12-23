# Stage 1805 — Redirect-to-ancestor CSS import cycle coverage

## Goal

Verify that a CSS import whose redirect destination is already in the active import ancestry is skipped as a cycle, without failing navigation or discarding valid stylesheet rules.

## Coverage

Added `TestNavigateCSSImportRedirectToAncestorStopsCycle` to the existing `page_pipeline_test.go`.

The test builds an import chain where:
- The top-level `/root.css` imports `/alias-a.css`.
- `/alias-a.css` redirects to `/nested/a.css`.
- The nested stylesheet imports `/alias-root.css`, which redirects back to `/root.css`.

It asserts that:
- The redirect back to the active ancestor is not recursively parsed.
- The expected redirect and stylesheet request counts are observed.
- Rules from the root and intermediate stylesheets remain effective.
- Navigation succeeds despite the cyclic import.

## Progress

- [x] Cover a redirect target matching an active ancestor URL.
- [x] Verify request counts and retained cascade declarations.
- [x] Reuse the existing test file; no new test file.
- [ ] Focused and full local Go test verification — awaiting user output.
- [x] CI ignored as requested.

## Verification

```powershell
go test . -run '^TestNavigateCSSImportRedirectToAncestorStopsCycle$' -count=20 -v -timeout 300s
go test ./... -count=1 -v -timeout 300s
```
