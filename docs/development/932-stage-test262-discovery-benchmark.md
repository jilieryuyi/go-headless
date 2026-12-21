# Stage 932 — Establish large-suite Test262 discovery benchmark

**Status: benchmark committed; measurements and exact-head CI pending.**

- [x] Add a 2,000-case synthetic Test262 discovery benchmark.
- [x] Construct the filesystem fixture outside the timed benchmark loop.
- [x] Report allocations and verify every iteration discovers the expected case count.
- [x] Keep benchmark in the existing js/test262_discovery_test.go.
- [ ] Run benchmark with benchmem on supported CI/local environments, record baseline and investigate regressions.

Benchmark commit: 62bead2ce79d42e381a89abb6efbfae8cab3ccf8.
