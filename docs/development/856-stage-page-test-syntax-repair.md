# Stage 856 — Repair remaining malformed Page test declaration

**Status: plan archived; implementation in progress**

## Context

The exact-head GitHub Actions run for `ae2a3b165157bbdedf6b4b027e043f56035167a7` failed on Ubuntu and Windows before the root package could compile:

```
page_test.go:1393:2: expected declaration, found server
```

Inspection identifies a literal escaped newline embedded in a line comment immediately before `TestPageOnLoadCallbackNavigationStopsStaleCallbackBatch`. The earlier Stage 854/855 follow-up corrected a different malformed comment; this second occurrence remains and blocks root-package test discovery. The JavaScript package tests completed successfully in the same run.

## Goals and acceptance criteria

- [x] Archive this focused plan before changing implementation/tests.
- [ ] Inspect the affected source range and search for other malformed escaped-newline test declarations.
- [ ] Replace the literal escaped newline with a real source newline without changing test behavior.
- [ ] Keep the regression in root `page_test.go`, beside `page.go`.
- [ ] Update the development plan and roadmap with the fix and exact-head CI evidence.
- [ ] Confirm the root package compiles and full `CGO_ENABLED=0 go test ./...` / `go vet ./...` on the exact follow-up head; CI remains non-blocking.

## Constraints

- Do not alter Page lifecycle behavior or weaken existing assertions.
- Do not move Page tests into a separate directory/package.
- Do not claim the previous failing run passed; record its exact failure and the follow-up result separately.
- Continue other planned work if CI is queued or fails for an unrelated reason.

## Progress

- Base HEAD: `ae2a3b165157bbdedf6b4b027e043f56035167a7`.
- Actions run [50688717890](https://github.com/jilieryuyi/go-headless/actions/runs/50688717890): Ubuntu and Windows failed at Go parser setup with the diagnostic above; macOS was still running when inspected. The JS package and its subpackages passed on the two completed platforms.
- Local Go toolchain is not available through this GitHub editing workflow; verification will be recorded from exact-head Actions.
