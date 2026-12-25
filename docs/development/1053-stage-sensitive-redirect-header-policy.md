# Stage 1053 — Verify the complete sensitive-header redirect policy

**Status: regression coverage and roadmap committed; runtime validation pending.**

## Scope

Extend the cross-host redirect regression to verify the standard net/http redirect policy for sensitive credentials and ensure ordinary application headers remain intact.

## Coverage

- [x] Verify Authorization is stripped on a cross-host redirect.
- [x] Verify Cookie is stripped on a cross-host redirect.
- [x] Verify an unrelated custom header remains on the final request.
- [x] Verify observer snapshots do not resurrect stripped credentials or lose the unrelated header.
- [x] Verify original ResourceRequest metadata remains unchanged and retains the caller-provided credentials.
- [x] Reuse the existing page_pipeline_test.go test file.
- [ ] Run focused redirect and snapshot tests repeatedly.
- [ ] Run focused tests under the race detector.
- [ ] Run CGO_ENABLED=0 go test ./... and CGO_ENABLED=0 go vet ./....
- [ ] Verify exact-head Ubuntu, macOS, and Windows CI; queued workflows are not passes.

## Follow-up

If CI exposes platform-specific DNS or redirect behavior in the loopback alias test, replace only the test setup with a deterministic transport-level redirect fixture while preserving the security assertions.
