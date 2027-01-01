# Pinned Test262 fixture probes

These are a deliberately small set of upstream source fixtures used to smoke-test the local discovery and synchronous executor pipeline. They are not a representative sample and do not establish Test262 conformance.

## Upstream provenance

- Repository: https://github.com/tc39/test262
- Pinned revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Revision date recorded by the project: 2026-12-18
- License: each fixture retains its upstream copyright notice and BSD-license reference; see the upstream repository's `LICENSE`.

## Fixture inventory

| Local path (same as upstream test path) | Feature | Expected result |
| --- | --- | --- |
| `test/built-ins/Array/prototype/includes/samevaluezero.js` | `Array.prototype.includes` SameValueZero search | PASS |
| `test/built-ins/Atomics/store/expected-return-value-negative-zero.js` | Atomics.store ToInteger normalization of -0 | PASS |
| `test/built-ins/Atomics/waitAsync/negative-timeout.js` | Async immediate negative timeout | PASS |
| `test/built-ins/Atomics/waitAsync/symbol-for-timeout-throws.js` | Timeout Symbol conversion and abrupt-completion ordering | PASS |
| `test/built-ins/Atomics/waitAsync/symbol-for-value-throws.js` | Expected-value Symbol conversion and ordering before timeout | PASS |
| `test/built-ins/Atomics/waitAsync/undefined-for-timeout.js` | Undefined/NaN-like timeout conversion and same-agent notify completion | PASS |
| `test/built-ins/Atomics/waitAsync/validate-arraytype-before-timeout-coercion.js` | Waitable TypedArray validation before timeout conversion | PASS |
| `test/built-ins/Atomics/waitAsync/value-not-equal.js` | Immediate not-equal result | PASS |
| `test/built-ins/Error/name.js` | `Error.prototype.name` | PASS |

The integration test uses the exact fixture source and paths. The Test262 runner convention provides `assert.js` as baseline harness state for ordinary tests. The project executor now provides its bounded built-in `sta.js` and `assert.js` automatically to non-raw scripts, so the integration test executes the pinned fixture metadata unchanged. Caller-supplied harness source still takes precedence.

## Updating

When changing the upstream pin, re-fetch each source at the new immutable revision, preserve its complete license header and relative path, update this inventory, and review harness/feature requirements. Do not fetch network resources from Go tests. Keep unsupported fixture results as UNSUPPORTED rather than changing expected results to PASS.
