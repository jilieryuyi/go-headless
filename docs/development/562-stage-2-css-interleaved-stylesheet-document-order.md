# Stage 562 — Preserve interleaved stylesheet document order

## Goal

Verify that linked external stylesheets and embedded `<style>` blocks participate in the cascade in their original document order, even though navigation fetches external resources in a separate preparation phase.

## Scope

- Add a focused navigation integration test to the existing `page_pipeline_test.go`.
- Cover both orderings: embedded style before linked stylesheet, and linked stylesheet before embedded style.
- Assert the final computed style through the public `Document.ComputedStyle` API.
- Keep tests colocated with the page pipeline; do not add a new test file.
- Change production code only if the regression demonstrates an ordering defect.

## Progress

- [x] Add the two-direction interleaving regression in `page_pipeline_test.go`.
- [ ] Run focused/full tests and vet.
- [ ] Inspect exact-head Ubuntu, macOS, and Windows CI.
- [ ] If the regression fails, correct cascade collection to follow document order and rerun exact-head CI.
- [ ] Close the stage only after the observed result is recorded.

## Verification

- Test commit: `67d676cce908c710cd5acfb3ccc478722384d1cb`.
- Local Go execution is unavailable through the connected GitHub interface; exact-head CI is the validation source.
- Queued or failed CI does not block subsequent development, but the stage remains validation-pending until the exact commit is verified.
