# Stage 037 — Parent/first-child top margin collapsing

## Scope

Implement the bounded CSS block-flow case where a parent's top margin and its first in-flow block child's top margin collapse together. This increment intentionally does not implement last-child/bottom-edge collapsing, BFC boundaries, inline formatting, floats, or clearance.

The implementation is restricted to parents with no top border or top padding and no specified non-auto height. The first child is selected using the same currently supported block-flow visibility rules as layout.

## Implementation

- Added `firstInFlowBlockChild` to identify the first child represented by the current block-flow subset.
- For eligible parents, resolve the parent content origin using the collapsed parent/child top-margin strut.
- Offset the first child by its own top margin so its border edge begins at the parent's content edge rather than applying that margin a second time.
- Keep padding-top and border-top as explicit collapse barriers.
- Conservatively treat preceding non-whitespace text and inline/inline-block content as collapse barriers because inline formatting is not implemented.
- Keep all layout regression tests in `layout_test.go`.

## Regression coverage

- Positive margins: parent 20px and child 30px collapse to 30px.
- Negative margins: parent -10px and child -20px collapse to -20px.
- Mixed margins: parent 20px and child -8px collapse to 12px.
- Padding-top and border-top each prevent parent/first-child collapse.
- Preceding non-whitespace text prevents parent/first-child collapse.
- A following sibling remains positioned after the parent's collapsed top edge and content height.

## Changed files

- `layout.go`
- `layout_test.go`

## Verification

- Implementation commits: `a942970274fe3351c467170bce74a8b014275711`, `72f05c31502c38c4da5bc85650818803bfa307a3`.
- Test commit: `0690f636b97335c9322601d1d8538674bf9e236a`; blocker fixture correction: `84e1b9664ba0014781c5e250333c70879c1a889f`.
- Initial CI run [50181952042](https://github.com/jilieryuyi/go-headless/actions/runs/50181952042), targeting `84e1b9664ba0014781c5e250333c70879c1a889f`, failed in existing/new geometry assertions: the existing negative-margin fixture assumed no parent/first-child collapse, and the border barrier fixture counted the border twice in a content-box offset. Both assertions were corrected in commit `981ae0db0fbe9eb7b794b1d98bbb45ad42ece61f`.
- The corrected geometry assertions were followed by a conservative inline-content barrier and regression fixture in commits `90e4e827df7bd32f2be598c48b7936a28a975c78` and `2822ddb0249d18e3463aafdcb3a3d0fe00a40990`. The following-sibling geometry fixture was added in `457bd5fe6f5bf5cd3d1cbf9a129ebe79d69a1371`; Actions run [50182305221](https://github.com/jilieryuyi/go-headless/actions/runs/50182305221) passed tests and vet on Ubuntu and Windows, while macOS remained queued at last check. Stage 037 is therefore partially verified, not fully cross-platform accepted; no local Go test execution is claimed.
- Stage 036 exact-commit run [50181562613](https://github.com/jilieryuyi/go-headless/actions/runs/50181562613) had Ubuntu and Windows test/vet pass; macOS was still queued at last observation.

## Follow-up

Complete exact-commit CI. Then implement parent/last-child bottom-edge collapsing as a separate increment, with explicit tests for auto height, fixed height, bottom padding, and bottom border. Treat BFC boundaries separately.
