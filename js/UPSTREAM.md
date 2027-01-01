# JavaScript engine source

Goja source imported from https://github.com/dop251/goja at commit `58d95d85e9949a7bad069058977368acf30c72dd` (2026-12-20). The upstream MIT license is preserved in `LICENSE`. Internal module imports are rewritten to `github.com/jilieryuyi/go-headless/js`. Browser host APIs remain separate from the ECMAScript engine core.


## Import scope

- Imported 118 Go source and test files, preserving the upstream package layout and colocating tests.
- Imported the upstream test fixture `testdata/S15.10.2.12_A1_T1.js`.
- Excluded upstream `goja/main.go`: it is a standalone Node.js-oriented test runner, not part of the embeddable ECMAScript engine library; its Node.js host dependencies are intentionally not adopted.


## Maintenance direction

The local engine is now a first-class go-headless subsystem. Stage 830 (`docs/development/830-stage-v8-aligned-js-engine-roadmap.md`) defines the V8-aligned capability roadmap, conformance and benchmark policy, and the boundary between ECMAScript core and browser host APIs. Upstream Goja remains provenance, not the project roadmap: future engine work must be tracked as local stages with tests and explicit upstream-sync review.
