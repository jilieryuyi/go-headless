## Stage 302 — Seed populated ClassDef Format 1 tables with a zero class bound (2026-12-28)

- [x] Add a four-glyph, all-class-zero Format 1 seed to the generic ClassDef fuzz target with `classCount=0`.
- [x] Add the matching populated-table seed to the contextual ClassDef fuzz target, retaining its existing determinism, bounds, parser-differential, and format round-trip checks.
- [x] Keep both seeds in the existing `font_test.go`; no new test file, production dependency, or parser behavior change.
- [x] Commit directly to `main`: `a4b4eb7d`.
- [ ] Obtain user-local `go test ./... -json -timeout=300s` validation for this exact commit. CI is ignored.

**Status:** IN_PROGRESS — populated zero-bound Format 1 corpus seeds are committed; awaiting the user's local full-suite result.

**Acceptance:** Both fuzz entry points exercise a populated Format 1 glyph domain containing only implicit class-zero entries when the exclusive class bound is zero, without weakening existing fuzz invariants.

undefined