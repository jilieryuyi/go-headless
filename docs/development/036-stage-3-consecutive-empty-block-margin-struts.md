# Stage 036 — Consecutive empty-block margin-strut regression coverage

## Scope

Extend Stage 035 regression coverage from one empty block to a chain of two consecutive empty in-flow blocks. This is a test-only increment: no production implementation changes.

## Cases

- Positive-only chain: the largest positive margin in the entire adjoining chain determines the collapsed gap.
- Negative-only chain: the most negative margin determines the collapsed gap.
- Mixed chain: retain both the largest positive and most negative values across the preceding sibling, both empty blocks, and the following sibling.

All cases are in `layout_test.go`, alongside the existing layout module tests. The test asserts the following sibling's content Y coordinate relative to the preceding sibling's content bottom.

## Changed files

- `layout_test.go`

## Verification

- Commit: `2a6e8f8a58f0608aa55c0265eaba5257b7f33a2b`.
- GitHub Actions run [50181562613](https://github.com/jilieryuyi/go-headless/actions/runs/50181562613) is running for the exact test commit. Ubuntu and Windows `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go vet ./...` have passed; macOS is still queued. No local Go test execution is claimed.
- Stage 035's implementation run [50181314705](https://github.com/jilieryuyi/go-headless/actions/runs/50181314705) also has Ubuntu and Windows test/vet jobs completed successfully; macOS remains queued.

## Follow-up

Obtain CI execution for the current `main` head before treating this test-only increment as accepted. Then proceed to parent/child edge collapsing as a separate implementation stage with dedicated geometry tests.
