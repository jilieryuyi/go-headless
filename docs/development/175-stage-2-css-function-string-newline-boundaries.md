# Stage 175 — CSS function string newline boundaries

## Goal

Make the shared CSS function-end scanner reject malformed quoted strings that contain unescaped CSS newlines, while preserving valid escaped line continuations.

## Audit finding

The findCSSFunctionEnd scanner consumed escapes before quote handling, correctly preserving escaped LF/CRLF continuations. However, while inside a quoted string it only looked for the closing quote and did not reject unescaped LF, CR, or form feed. A later quote could therefore make malformed input appear to have a valid function boundary. The scanner is shared by CSS variable substitution and custom-property dependency scanning, so the fix belongs at this shared boundary.

## Plan

1. Add direct regression cases in root css_test.go for unescaped LF, CR, and form feed.
2. Add positive cases for escaped LF and CRLF continuations.
3. Reject an unescaped newline while the scanner is inside a quoted string.
4. Run focused Go tests, full CGO-disabled tests/vet, and bounded CSS Fuzz; record exact-head platform status without blocking further work.

## Progress

- [x] Audit shared scanner string handling.
- [x] Add direct regression tests in root css_test.go; tests remain beside the root CSS implementation.
- [x] Update findCSSFunctionEnd to reject unescaped LF, CR, and form feed inside quoted strings.
- [x] Preserve escaped LF and CRLF handling through consumeCSSEscape.
- [ ] Verify exact production/test head in CI and record outcomes.

## Changed files

- css.go
- css_test.go
- docs/development/000-development-plan.md
- docs/development/174-stage-2-css-function-boundary-delimiter-pairing.md
- docs/roadmap.md

## Verification

Pending exact-head Go CI and bounded CSS Fuzz. Do not mark this stage complete until relevant checks finish successfully.


## CI progress update

- [x] Exact code/test commit `903cfd084020d4108e1075eb09058dd1fd133c63`: Ubuntu test and vet passed in [Go run 50262338845](https://github.com/jilieryuyi/go-headless/actions/runs/50262338845).
- [x] Windows test and vet steps completed successfully in the same run; the job was still finalizing at the latest observation.
- [ ] macOS job remains queued in Go run 50262338845.
- [ ] Bounded CSS Fuzz run [50262338779](https://github.com/jilieryuyi/go-headless/actions/runs/50262338779) is still running. It exercises the repository's configured CSS fuzz targets, not a dedicated findCSSFunctionEnd target.
- Stage remains IN PROGRESS; these queued/running jobs do not block the next increment.


## Follow-up status

- Stage 175 code and regression tests are committed. The Go workflow run `50262338845` was still reported as queued at the workflow level; its latest job snapshot showed Ubuntu passed, Windows test/vet steps completed successfully, and macOS queued. Bounded CSS Fuzz run `50262338779` remained in progress at the latest check.
- Stage 175 exact-head verification remains open; CI does not block Stage 176 work.
- [x] Audited adjacent `splitCSSVarArguments` path and identified independent delimiter counters with the same crossed-closer weakness.
- Follow-up fix and regressions are tracked in Stage 176.


## Final fuzz status update

- [x] Bounded CSS Fuzz run [50262338779](https://github.com/jilieryuyi/go-headless/actions/runs/50262338779) completed successfully.
- [x] Ubuntu and Windows test/vet jobs passed for the Stage 175 code/test head; macOS remained queued at the latest check in Go run [50262338845](https://github.com/jilieryuyi/go-headless/actions/runs/50262338845).
- [ ] Stage 175 remains open for macOS completion; this does not block Stage 176.
