# Stage 185 — CSS nested at-rule recovery boundaries

## Goal

Verify that the stylesheet parser can skip unsupported nested at-rules without allowing malformed delimiters or comment-like content inside those blocks to consume or corrupt subsequent top-level rules.

## Scope

- Preserve the current behavior of skipping at-rule contents (this stage does not add @media/@supports evaluation).
- Exercise malformed nested component recovery inside an at-rule.
- Exercise comment delimiter text inside an at-rule before a following top-level rule.
- Keep CSS regression tests colocated in the root `css_test.go`.

## Progress

- [x] Add regression for an unclosed function/bracket in a nested rule inside @media, followed by a valid top-level rule.
- [x] Add regression for comment-like delimiters inside @supports, followed by a valid top-level rule.
- [ ] Verify exact-head Go tests/vet and bounded CSS Fuzz.
- [ ] Review any CI failures and update this record without treating queued/running jobs as passed.

## Implementation record

- Tests: commit `1f474014dcd7516f62ff257307c5914c7918230e`.
- Stage 184 remains open separately: Go run 50266577629 passed Ubuntu/Windows; macOS is queued; CSS Fuzz run 50266577647 passed.
