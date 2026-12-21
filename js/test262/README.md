# Test262 integration notes

The engine's conformance work is tracked in the development records under `docs/development/`.

## Upstream reference

- Project: https://github.com/tc39/test262
- Pinned reference revision: `2d7b22ad527737bf5017469aacffb5fa7ba19c60`
- Revision date: 2026-12-18

This directory vendors only a small, explicitly pinned set of upstream Test262 fixture files under `fixtures/test/`; it does not vendor the full upstream suite. The local smoke probes and metadata parser are project-authored. Do not describe the small fixture set as proof of Test262 compliance.

## Current support boundary

- `js/test262_metadata.go` extracts description, features, flags, includes, and negative phase/type from YAML frontmatter.
- `classifyTest262` compares requirements against caller-supplied capability maps. An empty or missing capability entry is unsupported.
- `js/test262_scheduler.go` schedules cases as READY, SKIP, or UNSUPPORTED. READY is eligibility, not a conformance pass.
- `js/test262_executor.go` executes READY classic synchronous scripts in a fresh Runtime. It applies `onlyStrict`/`noStrict`, provides the bounded baseline `sta.js` and `assert.js` to ordinary non-raw tests (caller-supplied source wins), resolves other explicitly requested includes, and checks parse/runtime negative error names.
- Async classic scripts using the bounded `$DONE` protocol are supported; after script execution, the executor drains Runtime-owned async completions and Promise reactions on the owner goroutine. Timers, worker agents, modules, resolution-negative, and missing-include cases remain outside the supported boundary. No harness include is downloaded or read implicitly.
- PASS is assigned only after successful execution or a matching expected-negative assertion. Compilation/runtime errors and mismatched negative expectations are FAIL.
- The executor is a bounded first step, not full Test262 support. This repository vendors only the selected fixture files listed in `fixtures/README.md`, not the full upstream Test262 suite.

Before importing upstream test files, preserve their source paths and copyright/license headers and review their associated Test262 license and harness requirements. Keep the upstream revision pin explicit when updating fixtures.


## Batch execution and reporting

`executeTest262Suite` accepts scheduled cases, sorts a copy by stable case ID, rejects duplicates, executes serially, and reports explicit PASS/FAIL/SKIP/UNSUPPORTED counts. It does not discover upstream files or imply full-suite coverage.


## Filesystem discovery

`discoverTest262Cases` accepts an `io/fs.FS` and a root pointing to the upstream checkout's `test/` directory. It recursively schedules `.js` files using stable relative paths as IDs, excludes `harness/`, and delegates capability/skip decisions to the scheduler. It does not execute tests, download a checkout, or load harness files. Callers remain responsible for obtaining the pinned upstream revision and supplying any non-baseline harness includes required by execution.


## Explicit harness include loading

`loadTest262Includes` reads only include names explicitly requested by the caller from a supplied `io/fs.FS` and harness root. It rejects invalid and escaping paths, deduplicates repeated names, and returns raw source strings suitable for `test262ExecutionOptions.Includes`. It does not evaluate resources, recursively discover dependencies, fetch files, or implement the Test262 `$262` host API. The caller remains responsible for supplying a checkout at the documented pinned revision and choosing which non-baseline harness resources to load.


## Initial `$262` host subset

The Test262 executor installs a fresh `$262` host object into each case Runtime. The implemented subset exposes `$262.global` (the current realm's global object) and `$262.evalScript(source)` for string input. `evalScript` runs in the same Runtime/global environment and propagates JavaScript exceptions. `$262.createRealm()` now returns another bounded Realm host object backed by a fresh project-owned Runtime. Each returned object exposes its own `global`, `evalScript`, and recursive `createRealm`; parent, child, and sibling globals are isolated. This is an initial isolated-Runtime bridge, not complete ECMAScript Realm semantics: cross-Realm intrinsic identity/prototype behavior, agents, `detachArrayBuffer`, `gc`, and the complete Test262 host contract remain unsupported.


## Core assertion include (Stage 846)

When a case explicitly declares `assert.js`, the executor can provide a project-maintained synchronous subset if the caller has not supplied that include. The subset includes callable `assert(condition, message)`, `assert.fail`, `assert.sameValue`, `assert.notSameValue`, synchronous `assert.throws`, and `assert.compareArray`. It uses `Object.is` for SameValue comparisons, including NaN and signed zero. Caller-provided include source takes precedence. This is not the complete upstream `assert.js`: async assertions and additional harness helpers are not implemented, and no full Test262 compatibility claim is made.


## Synchronous throw assertions (Stage 847)

The project-maintained built-in `assert.js` subset additionally exposes:

- `assert.throws(expectedErrorConstructor, callback, message)`: expects a non-null thrown object whose `constructor` is exactly the supplied constructor, and returns that value. Use `assert.throwsInstanceOf` when prototype-chain matching is intended.
- `assert.throwsValue(expectedValue, callback, message)`: expects an exact thrown value using `Object.is`/SameValue semantics (including NaN and signed zero).
- `assert.throwsInstanceOf(callback, expectedErrorConstructor, message)`: callback-first instance assertion; returns the thrown value.

These helpers are synchronous only. A non-throwing callback, mismatched thrown value/type, or invalid argument fails the case. This remains a deliberately bounded compatibility subset, not the complete upstream harness; async assertions and `throwsAsync` are not supported.


## Pinned upstream fixture probes (Stage 848)

A small fixture set is vendored under `js/test262/fixtures/test/` from the pinned upstream revision `2d7b22ad527737bf5017469aacffb5fa7ba19c60`. The original upstream relative paths, copyright notices, and BSD-license references are retained. See [the fixture manifest](fixtures/README.md) for the exact inventory.

`js/test262_fixture_test.go` discovers these files through `io/fs`, validates their frontmatter/provenance, schedules them with explicit feature capabilities, supplies the project's bounded built-in `assert.js` as baseline harness state, and executes them through the normal synchronous suite runner. This is a smoke probe of two selected cases only—not a conformance score, broad compatibility claim, or substitute for running upstream Test262. Go test/race/vet and exact-head Actions results must be recorded separately.


## Runtime negative Error matching (Stage 849)

For `negative.phase: runtime`, the executor now requires the thrown value to be a JavaScript exception whose value is an object instance of the requested built-in Error constructor. Matching follows the prototype chain, so subclasses of the requested constructor are accepted. Primitive throws, plain objects with a spoofed `name`, and Error instances whose own `name` property was changed do not satisfy the expected type.

Parse-negative tests remain separate and currently classify compiler diagnostics using their diagnostic names; they are not converted into runtime Error objects. This is an explicit boundary until the parser exposes structured diagnostic kinds. Runtime-negative matching is not a claim of complete negative-test compatibility.


## Parse-negative diagnostic classification (Stage 850)

Parse-negative cases expecting `SyntaxError` are matched against the concrete internal `*CompilerSyntaxError` diagnostic type via Go error unwrapping, not by inspecting the formatted error string. Unknown diagnostic types and other expected error names are not guessed. Runtime-negative cases continue to use actual thrown Error object identity as described above. This is a bounded diagnostic bridge, not complete ECMAScript early-error classification.


## Default assertion harness (Stage 851)

Ordinary non-raw scripts receive the project's bounded `assert.js` subset as baseline harness state even when `assert.js` is absent from frontmatter `includes`. A caller-supplied `Includes["assert.js"]` takes precedence, and an explicit `assert.js` include does not cause a second evaluation. Raw tests receive no implicit harness source; raw tests declaring includes remain UNSUPPORTED. This stage does not add other implicit harness files or claim complete upstream harness compatibility.


## Default `sta.js` baseline (Stage 852)

The executor provides the project-maintained subset of the pinned upstream `harness/sta.js` before baseline `assert.js` for ordinary non-raw tests. The subset contains `Test262Error`, its `toString` and `thrower` helpers, and `$DONOTEVALUATE`. Caller-provided `Includes["sta.js"]` takes precedence; explicitly listing `sta.js` does not evaluate it twice. The implementation retains the pinned upstream BSD notice and does not claim to implement the complete upstream harness.

## Bounded async completion (`$DONE`, Stage 855)

For classic scripts carrying the `async` flag, the executor installs a fresh per-case `$DONE` callback and uses the Runtime's existing Promise-job checkpoint. A case passes only when `$DONE()` is called exactly once before the checkpoint completes. Missing completion, duplicate completion, and `$DONE(error)` are failures. Async negative tests remain unsupported. This is not general upstream async Test262 support: timers, browser task queues, agents, async harness helpers, and time-based waiting are not implemented.


## Async unhandled Promise rejection checkpoint (Stage 858)

Async Test262 cases install a per-Runtime Promise rejection tracker alongside the per-case $DONE callback. A rejection notification adds the Promise to the case's pending-unhandled set; a later handler notification removes it. After the existing Runtime Promise-job checkpoint, the executor fails the case if any rejected Promise remains unhandled. This catches rejected derived Promises as well as direct rejections and permits handlers attached during the same Promise-job checkpoint. It does not implement browser/Node rejection-event timing, timers, or a host task loop. Synchronous cases do not install this tracker.


## Scheduler/executor boundary alignment (Stage 860)

The metadata classifier marks resolution-phase negative cases UNSUPPORTED because they require a module linker; async negative cases remain UNSUPPORTED because the bounded $DONE protocol does not implement their completion semantics; module-flagged tests remain UNSUPPORTED regardless of caller capability maps because module execution is not implemented; and raw tests with includes are UNSUPPORTED because raw source cannot receive injected harness files. This keeps scheduler READY eligibility aligned with the executor's actual support boundary rather than deferring known unsupported states until execution.


## Async completion error truthiness (Stage 861)

The bounded `$DONE(error)` callback uses JavaScript truthiness: omitted/undefined, null, false, numeric zero, and the empty string complete successfully; truthy strings and objects (including Error instances) fail the case. Duplicate calls still fail, and the check occurs after the existing Promise-job checkpoint. This is a narrow completion-protocol correction, not full upstream async harness support.


## Early-phase negative diagnostics (Stage 862)

Test262 `negative.phase: early` is accepted and checked through the same structured `*CompilerSyntaxError` diagnostic bridge as `parse` negatives. This reflects the current compiler's diagnostic granularity: it does not yet distinguish parser syntax errors from all ECMAScript early errors. Resolution-phase and unknown negative phases remain unsupported; this bounded mapping is not complete early-error conformance.


## Cross-Realm value preservation (Stage 863)

The bounded `$262.createRealm()` host bridge returns values from child-Realm `evalScript` directly rather than cloning them. Regression coverage verifies child-Realm object identity and constructor association, primitive/undefined results, and preservation of a thrown child-Realm TypeError object when caught in the parent Realm. This does not imply support for agents, modules, shared memory, or full host-defined Realm lifecycle semantics.


## Strictness flag validation (Stage 864)

The metadata classifier and executor reject cases declaring both `onlyStrict` and `noStrict`. These flags are mutually exclusive; accepting both would otherwise make the resulting strictness depend on metadata ordering. Either flag alone remains supported when the caller advertises that flag capability. The default mode is unchanged.


## Harness/test compilation isolation (Stage 866)

Baseline and declared harness includes are compiled as a separate prelude Program and executed in the same per-case Runtime before the test source is compiled and executed. A syntax error in an include is reported as a harness failure and cannot satisfy a test's expected parse/early SyntaxError. The test's negative diagnostic is matched only against compilation of the test body. This preserves shared global state and include order while keeping the harness and test as distinct scripts; it is not a complete model of every upstream harness execution detail.


## Strictness mode execution checks (Stage 867)

Focused executor regressions verify that `onlyStrict` enables strict script semantics (including undefined `this` for a plain function call) and `noStrict` preserves the default sloppy-script `this` binding to the global object. These tests validate the flag-to-compiler mode mapping only; they do not establish broad strict-mode conformance.


## Core assertion semantic alignment (Stage 869)

The built-in synchronous assertion subset now follows key observable rules from the pinned upstream `harness/assert.js`: callable `assert` accepts only the boolean value `true` (not arbitrary truthy values); `assert.throws` checks the thrown object's exact `constructor` rather than accepting subclasses through `instanceof`; and `assert.compareArray` rejects primitive inputs before comparing array-like lengths and SameValue elements. The built-in subset also exposes the bounded helpers `compareArray`, `isNegativeZero`, and `isPrimitive`. Project-specific `throwsValue` and `throwsInstanceOf` remain available. This is targeted semantic alignment, not a complete upstream harness implementation.


## Assertion formatting helpers (Stage 870)

The bounded built-in `assert.js` now also exposes `assert._isSameValue`, `assert._formatIdentityFreeValue`, and `assert._toString`. SameValue and compareArray failures include formatted values and the pinned harness's diagnostic shape; formatting handles negative zero, BigInt, Symbols, and objects whose string conversion throws a TypeError. These helpers are maintained against the pinned harness revision and remain a deliberately bounded subset. The project-specific `assert.throws` return-value behavior is retained for compatibility with existing callers.


## Exact-constructor throw diagnostics (Stage 871)

The bounded `assert.throws` reports whether the callback threw a primitive, the wrong constructor (including a distinct constructor with the same name), or no exception. Optional messages are prefixed to the diagnostic. Exact constructor identity remains required; successful calls retain the project's thrown-object return-value extension. These diagnostics are aligned with the pinned harness without claiming complete harness compatibility.
