# Stage 789 — Navigation commit and callback result semantics

**Status: plan created; API contract update in progress**

## Goals

- [x] Define the navigation success boundary as the atomic document commit, before post-commit lifecycle callbacks.
- [x] Clarify that OnRequest-triggered replacement before commit makes the old navigation fail as superseded.
- [x] Clarify that OnChange/OnLoad-triggered replacement after commit does not retroactively fail the committed navigation.
- [x] Existing Stage 788 regression assertions verify OnRequest old-call error and OnChange/OnLoad outer-call success; added test comments make the result contract explicit.
- [ ] Update Stage 788 checklist, roadmap, and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet remain unavailable through the current connector path.

## Contract

- `Navigate` returns nil once its candidate document has committed, even if a post-commit lifecycle callback synchronously starts a newer navigation.
- A navigation superseded before its commit point returns a supersession/cancellation error and cannot publish its candidate document.
- Callback dispatch for a replaced document stops, but that does not rewrite the result of an already committed navigation.


## Commits

- Plan: 789-stage plan commit recorded in commit history.
- API contract: 1252e874b3ecde38f83256f94725fa4c503f8646.
- Regression test contract comments: d8df068ec7b90461c3c779f1b314d96bd3deab9e.
- Local Go tests/race/vet were not run; no passing result is claimed.
