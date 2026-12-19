# Stage 789 — Navigation commit and callback result semantics

**Status: plan created; API contract update in progress**

## Goals

- [ ] Define the navigation success boundary as the atomic document commit, before post-commit lifecycle callbacks.
- [ ] Clarify that OnRequest-triggered replacement before commit makes the old navigation fail as superseded.
- [ ] Clarify that OnChange/OnLoad-triggered replacement after commit does not retroactively fail the committed navigation.
- [ ] Add explicit regression assertions for both pre-commit and post-commit callback-triggered navigation results.
- [ ] Update Stage 788 checklist, roadmap, and master plan.
- [ ] Check exact-head Actions; local Go tests/race/vet remain unavailable through the current connector path.

## Contract

- `Navigate` returns nil once its candidate document has committed, even if a post-commit lifecycle callback synchronously starts a newer navigation.
- A navigation superseded before its commit point returns a supersession/cancellation error and cannot publish its candidate document.
- Callback dispatch for a replaced document stops, but that does not rewrite the result of an already committed navigation.
