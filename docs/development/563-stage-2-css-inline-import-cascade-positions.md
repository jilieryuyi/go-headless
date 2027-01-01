# Stage 563 — Inline stylesheet import cascade positions

## Goal

Lock down navigation-time behavior for `@import` statements inside embedded `<style>` blocks.

## Acceptance

- Resolve an embedded stylesheet's relative imports against the final document URL.
- Insert imported rules before the importing style block's own rules.
- Preserve the order between embedded styles and external stylesheet links.
- Verify the final computed style through `Document.ComputedStyle`.
- Verify each expected resource is fetched exactly once.
- Keep the regression in the existing root `page_pipeline_test.go`.

## Progress

- [x] Add an end-to-end navigation fixture with two embedded style blocks, a linked stylesheet between them, and relative imports from both inline blocks.
- [x] Assert imports resolve from `/pages/index.html` rather than a stylesheet directory.
- [x] Assert the last embedded import wins the color cascade after the intervening external stylesheet.
- [ ] Run focused/full Go tests and vet.
- [ ] Inspect exact-head Ubuntu, macOS, and Windows CI; correct any demonstrated failure.
- [ ] Close validation only after exact-commit results are available.

## Verification

- Test commit: `77d1cd78409c69a9487516c336f88bd5a8ed5a98`.
- Stage 562 cross-platform CI run `50724604639` was queued at the last observed check; it remains independently validation-pending.
- CI queue delays do not block subsequent stages.

## CI snapshot

- Exact test commit `77d1cd78409c69a9487516c336f88bd5a8ed5a98`: Go workflow [50724758019](https://github.com/jilieryuyi/go-headless/actions/runs/50724758019), with Ubuntu, macOS, and Windows jobs queued at the last check.
- Stage 562 test commit `67d676cce908c710cd5acfb3ccc478722384d1cb`: Go workflow [50724604639](https://github.com/jilieryuyi/go-headless/actions/runs/50724604639), all three platform jobs still queued at the last check.
- Neither stage is marked validated until its exact-head jobs finish.
