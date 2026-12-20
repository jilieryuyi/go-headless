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
| `test/built-ins/Error/name.js` | `Error.prototype.name` | PASS |
| `test/built-ins/Array/prototype/includes/samevaluezero.js` | `Array.prototype.includes` SameValueZero search | PASS |

The integration test uses the exact fixture source and paths. The Test262 runner convention provides `assert.js` as baseline harness state for ordinary tests; because this project's executor currently models harness resources through explicit include metadata, the test adds the built-in `assert.js` include to its in-memory scheduled-case metadata. It does not rewrite the vendored upstream fixture files.

## Updating

When changing the upstream pin, re-fetch each source at the new immutable revision, preserve its complete license header and relative path, update this inventory, and review harness/feature requirements. Do not fetch network resources from Go tests. Keep unsupported fixture results as UNSUPPORTED rather than changing expected results to PASS.
