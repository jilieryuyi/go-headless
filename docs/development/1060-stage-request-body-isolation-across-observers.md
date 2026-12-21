# Stage 1060 — Verify request-body isolation across observers

**Status: COLOCATED REGRESSION COMMITTED; VALIDATION PENDING.**

## Motivation

Stage 1059 verifies the clone helper in isolation. The important public behavior is that each registered OnRequest callback receives its own replayable request-body reader, and the paired response.Request points to that callback's request snapshot.

## Changes

- [x] Add `TestPageOnRequestReplayableRequestBodiesAreIsolated` to the existing `page_test.go`.
- [x] Verify each callback can independently read the complete request body.
- [x] Verify closing the first callback's body does not prevent the second callback from reading.
- [x] Verify `response.Request` is the same request snapshot supplied to its callback.
- [x] Verify callbacks do not consume the original request Body.
- [x] Avoid creating another test file.

## Validation

- [ ] Run the focused observer body tests and existing snapshot tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...`.
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; repair failures and continue.

## Scope

This stage covers replayable request bodies. Non-replayable bodies retain the documented shallow-copy fallback and are not made independently readable by consuming the original stream.
