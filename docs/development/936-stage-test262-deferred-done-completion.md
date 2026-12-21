# Stage 936 — Cover deferred duplicate async completion

**Status: regression test committed; exact-head CI pending.**

- [x] Cover a second `$DONE()` invocation queued in a later Promise job, not only two synchronous calls.
- [x] Assert the Promise-job checkpoint observes the duplicate and reports FAIL.
- [x] Keep async regression coverage in the existing `js/test262_executor_test.go`.
- [ ] Run focused async executor tests and exact-head CI across supported platforms.

Test commit: cacba0355e79bff3d23a6ece9745ae9916c1ca70.
