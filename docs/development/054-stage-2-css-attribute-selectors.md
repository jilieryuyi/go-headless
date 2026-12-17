# Stage 054 — CSS attribute presence and exact-value selectors

## Goal

Extend the deliberately bounded CSS selector subset with attribute-presence and quoted exact-value selectors, while preserving selector token boundaries and cascade specificity.

## Scope and decisions

- Support `[attribute]` and `[attribute="value"]` / `[attribute='value']`.
- Support quoted values containing whitespace and the empty string.
- Allow attribute selectors to compose with supported type, class, and ID selectors.
- Compare attribute names case-insensitively and attribute values exactly.
- Count each attribute selector as one class-level specificity contribution.
- Leave other attribute operators (including `~=`, `|=`, `^=`, `$=`, and `*=`), namespace selectors, and pseudo-classes unsupported and explicitly out of scope.
- Keep CSS selector tests in the existing module test file, `css_test.go`.

## Changes

- `css.go`: selector tokenization now preserves whitespace and combinator-like characters inside bracketed attribute selectors; compound normalization validates supported attribute selector forms; matching supports presence and quoted exact-value comparisons; specificity counts attribute selectors.
- `css_test.go`: added presence, exact-value, empty-value, quoted-whitespace, compound-selector, descendant-combinator, and specificity regression coverage.
- `docs/development/000-development-plan.md`: added Stage 054 scope and acceptance checklist.
- `docs/roadmap.md`: recorded Stage 054 progress and CI gate.

## Verification

- The regression test commit is `77f102e24af4c02087a75c682a8d86078d88b684`.
- The initial implementation commit was `437c3b9a95da22c0b44bf6b5058379e5811a0691`; CI exposed a value-validation edge case and a regression in universal compound selectors. Both were corrected in `b23ebdfc3e357e0ea24ce00b02324bf90b0b7548`.
- Initial run [50186593539](https://github.com/jilieryuyi/go-headless/actions/runs/50186593539) found the selector issues above. The corrected exact-head run is [50186697712](https://github.com/jilieryuyi/go-headless/actions/runs/50186697712). Ubuntu completed `go test ./...` but the repository suite still fails in three existing layout regression groups (`display:none` child filtering, overflow unset axis behavior, and important overflow shorthand/longhand precedence); none of the new Stage 054 selector tests appear in the failure output. The Windows job was still running and macOS was queued when this record was updated.
- The corrected run no longer reports the Stage 054 selector failures, but the full test command is still red because of the unrelated layout failures listed above. `go vet ./...` is skipped by the workflow after the test step fails. Cross-platform acceptance remains pending; do not mark this stage verified. This stage must remain unverified until all three operating systems pass.

## Follow-up

If this subset remains stable, a later stage can add the attribute operators as a separate bounded increment with positive and negative selector tests. Do not imply full Selectors conformance.
