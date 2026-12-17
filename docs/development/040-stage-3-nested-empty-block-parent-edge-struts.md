# Stage 040 — Nested empty-block parent-edge margin struts

## Scope

Extend regression coverage for an eligible nested empty block whose parent top and bottom margins and nested child's bottom margin all participate in the same adjoining vertical margin strut. Nested child top margins remain conservatively required to be zero in this increment; this does not claim general recursive parent/first-child edge propagation.

## Implementation

- No layout algorithm expansion in this test-focused increment.
- Exercise the Stage 039 empty-subtree strut collector together with the existing bounded parent/first-child and parent/last-child edge-collapse paths.
- Keep layout regression coverage colocated in `layout_test.go`.

## Regression coverage

- Positive parent/child edge margins combined with preceding and following sibling margins.
- Negative parent/child edge margins combined through one strut.
- Mixed positive and negative parent/child edge margins, preserving independent extrema.
- Assert both nested boxes remain zero content-height and verify the following sibling's content Y relative to the preceding block's bottom edge.

## Verification

- Test commit: `5f85a63d3711561d4f4d8ef9cb9d610caf53a89a`.
- Exact-commit Actions run [50183452339](https://github.com/jilieryuyi/go-headless/actions/runs/50183452339) is active. Windows test/vet steps passed; Ubuntu was still running and macOS remained queued at last check. Stage 040 is not yet accepted.
- Stage 039 follow-up run [50183225079](https://github.com/jilieryuyi/go-headless/actions/runs/50183225079) passed test/vet on Ubuntu and Windows; macOS remained queued at last lookup.
- No local Go test execution is claimed.

## Follow-up

Use exact-head CI results to decide whether to unify recursive parent/child edge-collapse state or first model BFC boundaries explicitly. Do not broaden the current empty-block subset to inline content, floats, or clearance.
