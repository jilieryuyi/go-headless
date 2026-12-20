# Stage 843 — Test262 filesystem discovery and harness boundary

**Status: implementation and colocated regression tests committed; local execution and exact-head CI verification pending**

## Goal

Discover real JavaScript test files from an explicitly supplied, locally available Test262 checkout, feed them through the existing metadata scheduler, and produce deterministic scheduled cases without treating discovery as execution or silently loading harness code.

## Work items

- [x] Archive this stage before implementation.
- [x] Add an fs.FS-based discovery API rooted at the upstream Test262 test/ directory.
- [x] Recursively discover .js test files in stable slash-separated path order.
- [x] Exclude the harness/ subtree from test cases; harness sources remain explicit caller-provided includes.
- [x] Preserve relative suite paths as stable case IDs and pass source through the existing scheduler.
- [x] Return contextual errors for unreadable files, malformed metadata, and invalid roots.
- [x] Add colocated tests for nested discovery, deterministic ordering, harness exclusion, unsupported cases, malformed frontmatter, and filesystem errors.
- [x] Document that discovery requires a caller-supplied Test262 checkout and never downloads or executes tests.
- [ ] Run focused/full/race/vet checks and inspect exact-head CI; CI remains non-blocking.

## Design constraints

- Use only the standard library io/fs; callers decide how Test262 is obtained and pinned.
- Accept fs.FS so production callers can use os.DirFS, embedded fixtures, or test filesystems.
- The supplied root must identify the upstream test directory, not the repository root.
- Do not implicitly read test/harness, fetch includes, or vendor upstream files.
- Preserve explicit skip and capability classification by delegating to scheduleTest262Case.
- Discovery produces READY/SKIP/UNSUPPORTED only; PASS/FAIL remain executor outcomes.
- Keep implementation and tests together in js/test262_discovery.go and js/test262_discovery_test.go.

## Verification

The GitHub editing connection can archive source changes but does not execute Go commands locally. Record CI state independently; a failed or queued CI run must not block subsequent development.
