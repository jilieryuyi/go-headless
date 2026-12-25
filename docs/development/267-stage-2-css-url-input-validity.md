# Stage 267 — URL input type static validity

## Goal

Replace the weak `type=url` substring check with structured absolute-URL validation. Preserve opaque and custom-scheme URLs while rejecting malformed input and incomplete network URLs.

## Plan and progress

- [x] Audit the existing `strings.Contains(value, "://")` check and identify malformed values it accepts.
- [ ] Parse absolute URLs and validate network-scheme hosts.
- [ ] Reject whitespace and malformed percent escapes.
- [ ] Add colocated control/form aggregate tests in `css_validity_container_test.go`.
- [ ] Run focused/full tests, vet, and exact-head cross-platform CI.

## Status

- Plan recorded; implementation pending.

## Progress update

- [x] Replaced the `://` substring check with `net/url` parsing and an absolute-scheme requirement.
- [x] Require hosts for HTTP/HTTPS/FTP/WS/WSS; accept opaque and custom-scheme URLs when structurally present.
- [x] Reject ASCII whitespace, control characters, and malformed URL escapes.
- [x] Added colocated control and form-aggregate regressions in `css_validity_container_test.go`.
- [ ] Focused/full tests, vet, and exact-head cross-platform CI pending.

Implementation commits: [cfbb717a10ed94ad1a85570f12d29108dbd5181c](https://github.com/jilieryuyi/go-headless/commit/cfbb717a10ed94ad1a85570f12d29108dbd5181c), [7f47039cc089526de772c7b59db2481e39266b97](https://github.com/jilieryuyi/go-headless/commit/7f47039cc089526de772c7b59db2481e39266b97).
Test commit: [f31f2f881b148e235fb4f3d77839d23871662506](https://github.com/jilieryuyi/go-headless/commit/f31f2f881b148e235fb4f3d77839d23871662506).

## CI diagnosis and correction

The first run on the earlier test commit [50301631579](https://github.com/jilieryuyi/go-headless/actions/runs/50301631579) exposed an incorrectly escaped whitespace character set in the new helper: the source treated the letters `t`, `r`, `n`, and `f` as forbidden URL characters. Corrected the Go string escapes in [7f47039](https://github.com/jilieryuyi/go-headless/commit/7f47039cc089526de772c7b59db2481e39266b97) and added a direct helper/static-control assertion in [a449393](https://github.com/jilieryuyi/go-headless/commit/a4493938fd037e00908ba4013393961f69279855).

- [x] Correct the whitespace character set and add direct helper coverage.
- [x] Exact-head run [50301845228](https://github.com/jilieryuyi/go-headless/actions/runs/50301845228): Ubuntu full tests and vet passed.
- [x] Windows full tests and vet also passed in exact-head run [50301845228](https://github.com/jilieryuyi/go-headless/actions/runs/50301845228).
- [ ] macOS remains queued at last check.
