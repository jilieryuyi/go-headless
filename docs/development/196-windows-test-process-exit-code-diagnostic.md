# BF-196 — Diagnose Windows test-process exit code 4294967295

**Status: DIAGNOSIS BLOCKED — repeated exit report received, but no process log or disk-state output supplied.**

## Report

The local command

```powershell
go test ./... -count=1 -v -timeout 300s
```

was reported to exit with code `4294967295`.

## Assessment

- On Windows, `4294967295` is the unsigned representation of signed exit code `-1` (`0xFFFFFFFF`).
- This is not the ordinary Go test-failure exit code (`1`).
- The value alone does not identify whether a test binary exited explicitly with `-1`, a process/runner was terminated, or the command wrapper misreported termination.
- Repository search found no direct `os.Exit(-1)`, `os.Exit(`, `runtime.Goexit`, or `TestMain` match. This does not rule out indirect termination or dependencies.
- Earlier repository troubleshooting recorded Windows linker failures with `There is not enough space on the disk`. This is a concrete historical lead, not proof that the current `-1` exit has the same cause.
- The repeated report contains no new test output, package name, panic, or disk-state evidence; repeating the same full-suite command alone cannot narrow the cause.
- No production-code change is justified until the failing package/test and process output are captured.

## Diagnostic steps

Run from the repository root in PowerShell. First capture free space and Go's actual temporary/cache locations; earlier Windows disk exhaustion makes this the first discriminator:

```powershell
go version
go env GOOS GOARCH CGO_ENABLED
go list ./...
go test ./... -count=1 -v -timeout 300s *> D:\go-headless-test.log
$testExit = $LASTEXITCODE
"GO_TEST_EXIT=$testExit"
Get-Content D:\go-headless-test.log -Tail 250
```

If the full command again returns `-1` / `4294967295`, run a serial package build/test and retain its log:

```powershell
go test -p 1 ./... -count=1 -v -timeout 300s *> D:\go-headless-test-serial.log
$serialExit = $LASTEXITCODE
"SERIAL_EXIT=$serialExit"
Get-Content D:\go-headless-test-serial.log -Tail 250
```

If free space is low or the log contains linker/temp-file disk errors, free space on the volume hosting `TEMP`/`TMP`, `GOTMPDIR`, and `GOCACHE`, or point those locations to a volume with adequate free space; do not delete caches blindly while Go processes are running. Then retry once. If serial execution still exits abnormally with adequate disk space, run each package printed by `go list ./...` separately. For a single failing package, preserve its complete log and rerun with `-x -work` to retain build/run commands and the work directory.

## Acceptance criteria

- [ ] Identify the exact package and test binary that exits abnormally, or establish that the Go command wrapper is responsible.
- [ ] Capture the final test output / panic / runtime fatal error or external termination evidence.
- [ ] Apply a narrowly scoped fix only after the cause is identified.
- [ ] User reruns `go test ./... -count=1 -v -timeout 300s`; record the actual result.

## Scope and policy

- No speculative production changes.
- Keep any eventual regression test in its existing module test file.
- Work directly on `main`; CI results are intentionally ignored.
