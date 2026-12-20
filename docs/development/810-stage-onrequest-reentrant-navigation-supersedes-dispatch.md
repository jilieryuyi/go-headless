# Stage 810 — Reentrant navigation supersedes an in-flight OnRequest dispatch

**Status: planned**

## Context

notifyRequest checks the navigation sequence before each callback. If an OnRequest callback starts a newer navigation synchronously, the older dispatch must stop before invoking remaining observers. The newer navigation must become the committed page; the outer navigation must report that it was superseded rather than overwrite the newer document.

## Scope

- Add a deterministic regression test where the first OnRequest callback starts a second navigation exactly once.
- Assert that the later observer for the superseded response is not called.
- Assert the nested navigation succeeds and its document remains current; assert the outer navigation returns the superseded error.
- Keep Page tests beside page.go in root page_test.go. No production change unless the test exposes a defect.

## Acceptance criteria

- [ ] Reentrant newer navigation succeeds.
- [ ] Remaining callbacks for the old response are skipped.
- [ ] Outer navigation returns the documented superseded error.
- [ ] Final page URL/title belongs to the newer navigation.
- [ ] Run focused/full/race tests and vet where available; CI remains non-blocking.

## Progress log

- 2026-12-20: planned after auditing navigation-sequence checks around OnRequest callback dispatch and final document commit.