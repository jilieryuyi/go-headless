# Stage 810 — Reentrant navigation supersedes an in-flight OnRequest dispatch

**Status: regression test committed; verification pending**

## Context

notifyRequest checks the navigation sequence before each callback. If an OnRequest callback starts a newer navigation synchronously, the older dispatch must stop before invoking remaining observers. The newer navigation must become the committed page; the outer navigation must report that it was superseded rather than overwrite the newer document.

## Scope

- Add a deterministic regression test where the first OnRequest callback starts a second navigation exactly once.
- Assert that the later observer for the superseded response is not called.
- Assert the nested navigation succeeds and its document remains current; assert the outer navigation returns the superseded error.
- Keep Page tests beside page.go in root page_test.go. No production change unless the test exposes a defect.

## Acceptance criteria

- [x] Reentrant newer navigation succeeds.
- [x] Remaining callbacks for the old response are skipped.
- [x] Outer navigation returns the documented superseded error.
- [x] Final page URL/title belongs to the newer navigation.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing navigation-sequence checks around OnRequest callback dispatch and final document commit.
### Implementation checkpoint

- Regression test commit: ffdd4ce2212e383befaa8f2cecb6c309409e5806, corrected in 2b2e61c02a0935df3a5c1cf3e05520f59effe73d (root page_test.go).
- No production change was required: notifyRequest checks navigation sequence before each observer, and Navigate guards the final document commit.
- Exact-head CI/local verification will be recorded after the latest archive update; no test pass is claimed.