# Stage 856 — Repair remaining malformed Page test declaration

**Status: syntax repair committed; exact-head verification pending**

## Context

The exact-head GitHub Actions run for `ae2a3b165157bbdedf6b4b027e043f56035167a7` failed on Ubuntu and Windows before the root package could compile:

```
page_test.go:1393:2: expected declaration, found server
```

Inspection identifies a literal escaped newline embedded in a line comment immediately before `TestPageOnLoadCallbackNavigationStopsStaleCallbackBatch`. The earlier Stage 854/855 follow-up corrected a different malformed comment; this second occurrence remains and blocks root-package test discovery. The JavaScript package tests completed successfully in the same run.

## Goals and acceptance criteria

- [x] Archive this focused plan before changing implementation/tests.
- [x] Inspect the affected source range and search for other malformed escaped-newline test declarations; no remaining `\\nfunc TestPage` declarations were found in `page_test.go`.
- [x] Replace the literal escaped newline with a real source newline without changing test behavior.
- [x] Keep the regression in root `page_test.go`, beside `page.go`.
- [x] Update the development plan and roadmap with the fix; exact-head CI evidence is tracked below.
- [ ] Confirm the root package compiles and full `CGO_ENABLED=0 go test ./...` / `go vet ./...` on the exact follow-up head; CI remains non-blocking.

## Constraints

- Do not alter Page lifecycle behavior or weaken existing assertions.
- Do not move Page tests into a separate directory/package.
- Do not claim the previous failing run passed; record its exact failure and the follow-up result separately.
- Continue other planned work if CI is queued or fails for an unrelated reason.

## Progress

- Base HEAD: `ae2a3b165157bbdedf6b4b027e043f56035167a7`.
- Fix commit: `d6e6408a45263344ecba3b31867089e245ed72fc` (`test: repair malformed Page lifecycle test declaration`).
- Actions run [50688717890](https://github.com/jilieryuyi/go-headless/actions/runs/50688717890): Ubuntu and Windows failed at Go parser setup with the diagnostic above; macOS was still running when inspected. The JS package and its subpackages passed on the two completed platforms.
- The malformed line now has a real newline between the comment and function declaration; no other escaped-newline `TestPage` declaration remains in the file.
- Latest documentation head at inspection: `137749ce79b2d7fe2d1622c722da33d7e68f5963`.
- Follow-up Actions run [50689032804](https://github.com/jilieryuyi/go-headless/actions/runs/50689032804) checked out the updated `main`; Ubuntu was running `CGO_ENABLED=0 go test ./...`, macOS and Windows were still in setup when inspected. No result is claimed yet.
- Local Go toolchain is not available through this GitHub editing workflow; exact-head Actions verification remains pending.
