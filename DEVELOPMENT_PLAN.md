## Font Stage 4706 — accept empty GVAR shared-tuple offset at glyph-data base (2026-12-30)

- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` in `font_test.go`; do not add a test file.
- [x] Construct a table with zero shared tuples and set the otherwise-unused shared tuple offset exactly equal to the glyph-data base.
- [x] Assert parsing accepts the inclusive boundary, creates no shared tuples, and still returns a valid empty glyph record.
- [x] Run `gofmt -w font_test.go`: exit 0.
- [x] Run focused `go test ./... -run '^TestOpenTypeGvarStructuralParsing$' -count=1 -v -timeout=180s`: exit 0.
- [x] Run related `go test ./... -run '^(TestOpenTypeGvarStructuralParsing|Test.*Gvar.*Offset|Test.*Gvar.*Shared)' -count=1 -v -timeout=180s`: exit 0.
- [x] Run `go vet ./...`: exit 0.
- [x] Run `go test -p 1 ./... -json -timeout=300s`: exit 0; 18,348 run events, 18,352 pass events, seven skip events, zero fail events, zero build-fail events.
- [x] Confirm the full JSONL stream explicitly records `TestOpenTypeGvarStructuralParsing/empty_shared_tuple_offset_may_equal_glyph-data_base` as run/pass.
- [x] Inspect all root-level `debug*.log` files: only `debug.log` exists; Blob SHA `c50515b4cead6bbe1e17d0d7b3aa940d88780cd6`, 24,841,005 bytes.
- [x] Verify test provenance: `git pull` advanced checkout from `3357e0143` to `416bed1be`, which contains code commit `057538ba01197880fc09b61e26e6eff4aef2892d`. Formatting, focused tests, related regressions, vet, and full tests ran after the pull. Full JSONL events span `2026-12-30T22:58:05.728817+08:00` to `2026-12-30T22:58:38.9037842+08:00`.
- [x] Ignore CI results; acceptance is based only on the user's local log.

**Status:** COMPLETED AND LOCALLY VALIDATED ON `main`. With zero shared tuples, the otherwise-unused shared-tuple offset is accepted when it equals the glyph-data base; the glyph remains a valid empty record. No parser behavior was changed.

**Code commit:** `057538ba01197880fc09b61e26e6eff4aef2892d`.

**Tested checkout baseline:** `416bed1beb43c81cfd9c9f8aa94aaa290c68fa82`.

**Validation log:** root `debug.log`, Blob SHA `c50515b4cead6bbe1e17d0d7b3aa940d88780cd6`, 24,841,005 bytes.

---

## Font Stage 4707 — accept empty GVAR shared-tuple offset at offset-array end (2026-12-30)

- [x] Extend the existing `TestOpenTypeGvarStructuralParsing` in `font_test.go`; do not add a test file.
- [x] Construct a zero-shared-tuple table with its otherwise-unused shared-tuple offset exactly at the end of the glyph-offset array (the minimum legal nonzero offset).
- [x] Assert parsing accepts the inclusive lower boundary, creates no shared tuples, and returns a valid empty glyph record.
- [ ] Run `gofmt -w font_test.go`.
- [ ] Run focused GVAR structural parsing tests.
- [ ] Run related GVAR offset and shared-tuple regressions.
- [ ] Run `go vet ./...`.
- [ ] Run the full local test suite.
- [ ] Inspect all root-level `debug*.log` files and verify this code commit is in the tested checkout.
- [ ] Ignore CI results.

**Status:** TEST IMPLEMENTATION COMMITTED TO `main`; AWAITING LOCAL VALIDATION. This covers the lower inclusive boundary of the zero-shared-tuple offset range, complementing Stage 4706's upper boundary. No parser behavior was changed.

**Code commit:** `a99f53b5b45a7c65d48adc1523ad2c73e19ffa13`.

**Focused local test command:**

```sh
go test ./... -run '^TestOpenTypeGvarStructuralParsing$' -count=1 -v -timeout=180s
```

**Related regression command:**

```sh
go test ./... -run '^(TestOpenTypeGvarStructuralParsing|Test.*Gvar.*Offset|Test.*Gvar.*Shared)' -count=1 -v -timeout=180s
```

**Full local test command:**

```sh
go test -p 1 ./... -json -timeout=300s
```
