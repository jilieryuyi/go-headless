# Stage 937 follow-up — Declare the harness capability in discovery

**Status: integration fixture corrected; exact-head CI pending.**

- [x] Declare `helper.js` in scheduler capabilities so the discovered case remains READY rather than UNSUPPORTED.
- [x] Keep the test's include loading and execution path intact.
- [x] Preserve the independent Temporal unsupported case and exact status counts.

Correction commit: cb10d312cb01732c17a6190c2f509a5292a4a82e.
