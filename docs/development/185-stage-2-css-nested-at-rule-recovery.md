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


## CI snapshot

- Exact test-head Go run [50267136287](https://github.com/jilieryuyi/go-headless/actions/runs/50267136287): Ubuntu passed; Windows in progress; macOS queued.
- Exact test-head CSS Fuzz run [50267136257](https://github.com/jilieryuyi/go-headless/actions/runs/50267136257): in progress.
- No failures have been reported in this run so far. Stage remains IN PROGRESS.


## Follow-up audit — recovery lookahead boundary

- Added a regression where a malformed function is followed by a valid rule containing `rotate(1deg)`; a closer from that later rule must not be borrowed to complete the earlier malformed function.
- Updated `hasCSSComponentCloser` to stop its lookahead at a declaration/rule boundary while the original component remains open. Also reset malformed quoted-string state on an unescaped CSS newline.
- Regression commit: `43ff2cc732ccf1676d9607337c2bd2088bac12a5`.
- Scanner fix: `2e65fb4925dcf6f042005ccc1d71faeef0e5b892`.
- The first scanner-fix CI run `50267497214` failed at compile time because the boundary guard was initially inserted into the integer-returning declaration-colon scanner. The guard was moved into `hasCSSComponentCloser` in the follow-up commit; that failure is recorded rather than hidden.
- Corrected-head Go run `50267596934` and CSS Fuzz run `50267597077` are queued. Stage remains IN PROGRESS.


### CI-discovered compatibility correction

- Corrected-head run `50267596934` failed on Ubuntu and Windows at the existing `TestParseCSSDeclarationsRespectsComponentValueBoundaries`: the new lookahead boundary rule treated semicolons inside a nested curly component value as declaration boundaries.
- Narrowed the new boundary guard to dangling parenthesis/bracket stacks only; existing curly simple-block scanning retains its matching-closer behavior.
- Follow-up fix: `256bafee13038b2a2c53610ab540ec6291c59ebe`.
- New exact-head Go run `50267770424` and CSS Fuzz run `50267770283` are queued. The previous Fuzz run `50267597077` was still running at last check.
