# Stage 119 — Filter mixed `:has()` sibling branches by candidate region

## Plan

- Preserve the shared traversal for selector lists containing both leading adjacent-sibling (`+`) and general-sibling (`~`) branches.
- Track whether the candidate subtree belongs to the immediate next element sibling.
- Skip leading `+` branches for candidates in later sibling subtrees, since those branches cannot match there.
- Retain `~` branch evaluation for all following sibling subtrees.
- Add a focused positive/negative regression with mixed `+` and `~` branches.
- Keep CSS regression coverage grouped in root `css_test.go`.

## Implementation

- Updated `matchesCSSHas` to pass immediate-sibling region information into candidate matching.
- Filtered guaranteed-inapplicable leading `+` branches from later sibling regions without changing the general-sibling scan.
- Added `TestCSSHasMixedAdjacentAndGeneralSiblingBranches` in root `css_test.go`.

## Verification

- Implementation commit: `f30daa269c5767984dbcc19ed29cd3ed8a696ff6`.
- Regression test commits: `661b59b1dad9bdd5dada651b0aa5247cc61f4ac8`, `3c87f47be977d0248618738e7a9d9b34281c9c54`.
- Exact-head CI run `50216110220` on commit `f7f37bd7b957485866b0e97516ce020a859ac4cc`:
  - Ubuntu: `go test ./...` and `go vet ./...` passed with `CGO_ENABLED=0`.
  - Windows: `go test ./...` and `go vet ./...` passed with `CGO_ENABLED=0`.
  - macOS: job remains queued; test and vet results are pending.
- An initial test compile failure (`undefined: ParseHTML`) was fixed in commit `f7f37bd7b957485866b0e97516ce020a859ac4cc` by using the package's existing `parseDocument` helper. The subsequent exact-head CI run confirmed both Ubuntu and Windows test/vet jobs pass.

## Related validation

- Stage 118 CI run `50215330915` remains queued on macOS; Ubuntu and Windows jobs succeeded.
- Stage 118 is not marked fully verified until all three platforms finish.
- Stage 119 validation must be performed against its exact final commit.
