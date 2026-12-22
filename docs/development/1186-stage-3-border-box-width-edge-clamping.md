# Stage 1186 — Border-box width constraints below horizontal edges

## Goal

Verify that fixed, minimum, and maximum border-box width constraints never produce a negative content-box width when horizontal borders and padding exceed the requested outer width.

## Scope

- Keep the three cases together in the existing root `layout_test.go`.
- Cover fixed width, max-width, and min-width constraints with asymmetric border edges and symmetric padding.
- Assert the content width clamps to zero while the content origin and all horizontal edge values remain intact.
- Do not change production layout code unless the regression exposes a reproducible defect.

## Progress

- [x] Add the grouped regression `TestLayoutBorderBoxWidthClampsBelowHorizontalEdges`.
- [x] Commit directly to `main` as `61019a0a0d8bbea735f298c40734762f36271d6e`.
- [ ] Run the focused test with a 10-second timeout.
- [ ] Run the complete Go test suite and `go vet ./...`; fix failures and continue.
- [ ] Record actual local verification results. GitHub Actions results are intentionally ignored.

## Verification status

Test source is committed; execution has not been performed in this environment. This stage is not marked validated.
