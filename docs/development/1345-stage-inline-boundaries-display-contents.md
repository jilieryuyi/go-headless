# Stage 1345 — preserve inline formatting boundaries through nested display: contents

## Goal

Verify that non-whitespace inline content promoted through nested `display: contents` wrappers remains a formatting boundary between adjacent empty block margin struts, while whitespace-only text remains transparent.

## Coverage

The test places two empty blocks inside a parent `flow-root`, with their content recursively promoted through `display: contents` wrappers. It checks three cases:

- Non-whitespace text between the empty blocks: each empty block's own top/bottom margins collapse internally (+30px/-12px => 18px; +25px/-20px => 5px), but inline content prevents those two struts from joining, so the gap is 23px.
- An inline element between the empty blocks: the same 23px gap is required.
- Whitespace-only text between the empty blocks: it does not interrupt block adjacency, so the combined extrema (+30px/-20px) produce a 10px gap.

Each case verifies that only the two block elements produce promoted block layout boxes.

## Implementation

- Added `TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts` to `layout_test.go`.
- The first broad BFC cursor/repositioning implementation was reverted in `6e2fa84`.
- The user subsequently reported the same 22 failures after that rollback. The earlier attribution of all 22 failures to the broad patch was therefore premature; the pre-Stage-1345 loop is restored, but Stages 1342–1344 have not been verified as passing on the user's checkout.
- Before another production patch, confirm the local checkout is current with remote `main` and capture the full 22 failure details. The GitHub connector cannot execute Go tests.
- No new test file; the existing grouped regression remains in `layout_test.go`.
- Updated `DEVELOPMENT_PLAN.md` with Stage 1345.

## Validation

- [ ] Run `TestLayoutParentBFCInlineContentThroughDisplayContentsSeparatesEmptyStruts` and adjacent inline/display-contents/empty-block margin regressions.
- [ ] Run `go test ./... -count=1 -v -timeout 10s` and `go vet ./...`; record actual local results.
- **Current status:** Stage 1345 remains unresolved. The broad implementation was reverted in commit `6e2fa84db517dfbd935fb8bb7e89a09c1c772013`; the earlier three failures are still pending. The same 22 failures were then reported after rollback, so verify local `HEAD` and isolate the baseline Stage 1342–1344 failures before further code changes. The GitHub connector cannot run Go commands, so this stage is not marked complete.
- CI results are intentionally ignored per project instruction.
