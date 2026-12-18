# Stage 132 — Fuzz CSS `:has()` relative-selector matching

## Plan

The existing CSS fuzz target exercises stylesheet declarations and ordinary selector parsing, but does not drive the dedicated relative-selector parser and matcher used by `:has()`. Add a focused fuzz target that validates deterministic, panic-free matching for accepted relative selector lists against a small fixed DOM.

## Implementation

- Added `FuzzCSSHasRelativeSelectorNoPanic` to root `css_test.go`.
- Seeded leading child, descendant, adjacent-sibling, and general-sibling selectors, mixed selector lists, malformed combinators, nested functional syntax, and empty input.
- Parse relative selector lists before matching; malformed inputs are rejected by the parser and do not enter the matcher.
- Run each accepted selector list twice against the same anchor and assert deterministic results.
- Bound fuzz input to 64 KiB to keep individual fuzz cases manageable.
- Kept all CSS tests and fuzz targets together in root `css_test.go`.

## Verification

- Source commit: `e5eefb32904bd034080665b3c02513317eb4b8dc`.
- Exact-head CI has not yet been inspected.
- This fuzz target's seed corpus is exercised by ordinary `go test`; extended fuzzing still requires an explicit fuzz run.
- No performance or standards-conformance claim is made.

## Follow-up

Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` on the exact commit across supported CI platforms. If the seed corpus passes, run a bounded fuzz session for `FuzzCSSHasRelativeSelectorNoPanic` and record any minimized regression cases in `css_test.go`.

## CI snapshot

GitHub Actions run [50218843117](https://github.com/jilieryuyi/go-headless/actions/runs/50218843117) was created for the source commit. At the latest inspection, Ubuntu and Windows jobs were in progress and macOS was queued. No platform is marked passed until its job completes successfully.
