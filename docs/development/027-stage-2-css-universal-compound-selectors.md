# Stage 2 — Universal selectors in compound selectors

## Scope

Correct the supported selector parser so a universal selector can participate in a compound selector with an ID or class, and ensure specificity treats the universal selector as zero.

## Findings

- The compound parser previously accepted `*` only as a complete selector.
- Valid forms such as `*.card` and `*#target` were rejected, despite being part of the supported type/ID/class selector subset.
- The universal selector contributes zero specificity. The existing specificity counter already ignores it when the normalized compound begins with an ID or class; this increment adds cascade regression coverage to lock that behavior down.

## Changes

- Updated `normalizeCSSCompound` to accept a leading universal selector followed by ID/class components.
- Reject a universal selector followed by a type name, and reject a type name followed by a universal selector.
- Added matching and cascade tests for `*.card`, `*#target`, zero universal specificity, and invalid type/universal combinations.
- Kept all CSS tests in `css_test.go`.

## Changed files

- `css.go`
- `css_test.go`
- `docs/development/000-development-plan.md`
- `docs/roadmap.md`
- `docs/development/027-stage-2-css-universal-compound-selectors.md`

## Verification

Implementation commit: `7c94804`. Test commit: `b58ff65`. GitHub Actions run `50090494792` for test commit `b58ff65`: Ubuntu `CGO_ENABLED=0 go test ./...` and `go vet ./...` passed; Windows was setting up Go and macOS was queued at the latest check. The increment is not yet fully verified. No local Go test execution is claimed.

## Compatibility boundary

This change does not add attribute selectors, pseudo selectors, namespaces, selector functions, or full Selectors conformance.
