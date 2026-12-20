# JavaScript engine source

Goja source imported from https://github.com/dop251/goja at commit `58d95d85e9949a7bad069058977368acf30c72dd` (2026-12-20). The upstream MIT license is preserved in `LICENSE`. Internal module imports are rewritten to `github.com/jilieryuyi/go-headless/js`. Browser host APIs remain separate from the ECMAScript engine core.


## Import scope

- Imported 118 Go source and test files, preserving the upstream package layout and colocating tests.
- Imported the upstream test fixture `testdata/S15.10.2.12_A1_T1.js`.
- Excluded upstream `goja/main.go`: it is a standalone Node.js-oriented test runner, not part of the embeddable ECMAScript engine library; its Node.js host dependencies are intentionally not adopted.
