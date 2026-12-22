param(
    [ValidateSet("Full", "BF117", "BF121", "Adjacent")]
    [string]$TestMode = "Full",
    [string]$WorkRoot = "D:\go-headless-tmp",
    [string]$CacheRoot = "D:\go-headless-cache",
    [string]$LogPath = ""
)

$ErrorActionPreference = "Stop"

$workFull = [System.IO.Path]::GetFullPath($WorkRoot)
$cacheFull = [System.IO.Path]::GetFullPath($CacheRoot)
if ([string]::IsNullOrWhiteSpace($LogPath)) {
    $LogPath = "D:\go-headless-$($TestMode.ToLowerInvariant()).log"
}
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

# Pin all Go build scratch files and cache to the selected writable volume.
$env:TEMP = $workFull
$env:TMP = $workFull
$env:GOTMPDIR = $workFull
$env:GOCACHE = $cacheFull

switch ($TestMode) {
    "Full" {
        $testArgs = @("test", "-p", "1", "./...", "-count=1", "-v", "-timeout", "10s")
    }
    "BF117" {
        $testArgs = @("test", "-p", "1", "./...", "-run", "^TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure$", "-count=20", "-v", "-timeout", "60s")
    }
    "BF121" {
        $testArgs = @("test", "-p", "1", "./...", "-run", "^TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal$", "-count=20", "-v", "-timeout", "15s")
    }
    "Adjacent" {
        $pattern = "^(TestStartAsyncScriptResourceFetches|TestExecuteDocumentScripts|TestFetchAsyncScriptResources|TestPageRuntimeOwner.*(HostCompletion|PendingHostCompletions|QueuedHostCompletions))"
        $testArgs = @("test", "-p", "1", "./...", "-run", $pattern, "-count=3", "-v", "-timeout", "90s")
    }
}

Write-Host "=== Disk free space (GB) ==="
Get-PSDrive -PSProvider FileSystem -ErrorAction SilentlyContinue |
    Format-Table Name, Root, @{Name="FreeGB"; Expression={[math]::Round($_.Free / 1GB, 2)}} -AutoSize

Write-Host "=== Effective Go build paths ==="
Write-Host "TEMP=$env:TEMP"
Write-Host "TMP=$env:TMP"
Write-Host "GOTMPDIR=$env:GOTMPDIR"
Write-Host "GOCACHE=$env:GOCACHE"
go env GOENV GOTMPDIR GOCACHE

Write-Host "=== Running $TestMode test mode ==="
Write-Host ("Command: go " + ($testArgs -join " "))
Write-Host "Log: $logFull"
& go @testArgs *> $logFull
$testExitCode = $LASTEXITCODE

Write-Host "go test exit code: $testExitCode"
Write-Host "Log saved to: $logFull"
if ($testExitCode -ne 0) {
    Write-Host "=== Relevant failure lines ==="
    Select-String -Path $logFull -Pattern 'not enough space|FAIL|panic:|fatal error|error:|timeout' |
        Select-Object -First 100
}
exit $testExitCode
