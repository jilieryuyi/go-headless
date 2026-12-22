param(
    [string]$WorkRoot = "D:\go-headless-tmp",
    [string]$CacheRoot = "D:\go-headless-cache",
    [string]$LogPath = "D:\go-headless-full.log"
)

$ErrorActionPreference = "Stop"

$workFull = [System.IO.Path]::GetFullPath($WorkRoot)
$cacheFull = [System.IO.Path]::GetFullPath($CacheRoot)
$logFull = [System.IO.Path]::GetFullPath($LogPath)
$workDriveRoot = [System.IO.Path]::GetPathRoot($workFull)
if (-not (Test-Path $workDriveRoot)) {
    throw "Work drive $workDriveRoot is not available. Pass a writable path with -WorkRoot."
}

New-Item -ItemType Directory -Force -Path $workFull, $cacheFull | Out-Null
$logDir = Split-Path -Parent $logFull
if ($logDir) {
    New-Item -ItemType Directory -Force -Path $logDir | Out-Null
}

# Go creates its per-invocation $WORK tree under GOTMPDIR. Keep the compiler
# cache and Windows temp paths on the same drive to avoid filling the system disk.
$env:TEMP = $workFull
$env:TMP = $workFull
$env:GOTMPDIR = $workFull
$env:GOCACHE = $cacheFull

Write-Host "=== Disk free space (GB) ==="
Get-PSDrive -PSProvider FileSystem -ErrorAction SilentlyContinue |
    Format-Table Name, Root, @{Name="FreeGB"; Expression={[math]::Round($_.Free / 1GB, 2)}} -AutoSize

Write-Host "=== Effective Go build paths ==="
Write-Host "TEMP=$env:TEMP"
Write-Host "TMP=$env:TMP"
Write-Host "GOTMPDIR=$env:GOTMPDIR"
Write-Host "GOCACHE=$env:GOCACHE"
go env GOENV GOTMPDIR GOCACHE

Write-Host "=== Running serialized full test suite ==="
Write-Host "Log: $logFull"
& go test -p 1 ./... -count=1 -v -timeout 10s *> $logFull
$testExitCode = $LASTEXITCODE

Write-Host "go test exit code: $testExitCode"
Write-Host "Log saved to: $logFull"
if ($testExitCode -ne 0) {
    Write-Host "=== Relevant failure lines ==="
    Select-String -Path $logFull -Pattern 'not enough space|FAIL|panic:|fatal error|error:' |
        Select-Object -First 100
}
exit $testExitCode
