# Stage 926 — Verify Test262 discovery error atomicity

**Status: colocated regression test committed; exact-head CI pending.**

- [x] Place a valid case before a malformed case in deterministic walk order.
- [x] Verify malformed metadata reports the offending relative case ID.
- [x] Verify discovery returns no partial result slice when any case fails to schedule.
- [x] Keep the regression in the existing js/test262_discovery_test.go.
- [ ] Run focused JS tests and inspect exact-head CI; repair failures and continue development.

Regression test: a2011cf4829190f6dfae41904ef85aa1f73fdd04.
