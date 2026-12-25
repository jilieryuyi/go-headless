param(
    [ValidateSet("Full", "BF117", "BF121", "Adjacent", "ResponseBody")]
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
        # Full-suite mode is executed package-by-package below. Separate go
        # processes let each package's temporary $WORK tree be cleaned before
        # the next test binary is linked, reducing peak scratch-disk usage.
        $testArgs = $null
    }
    "BF117" {
        $testArgs = @("test", "-p", "1", ".", "-run", "^TestStartAsyncScriptResourceFetchesReleasesCoordinatorAfterPartialHandoffFailure$", "-count=20", "-v", "-timeout", "60s")
    }
    "BF121" {
        $testArgs = @("test", "-p", "1", ".", "-run", "^TestStartAsyncScriptResourceFetchesTreatsAggregateBudgetAsFatal$", "-count=20", "-v", "-timeout", "15s")
    }
    "Adjacent" {
        $pattern = "^(TestStartAsyncScriptResourceFetches|TestExecuteDocumentScripts|TestFetchAsyncScriptResources|TestPageRuntimeOwner.*(HostCompletion|PendingHostCompletions|QueuedHostCompletions))"
        $testArgs = @("test", "-p", "1", ".", "-run", $pattern, "-count=3", "-v", "-timeout", "90s")
    }
    "ResponseBody" {
        $pattern = "^TestPageResponseBodyFailuresPreserveCommittedState$/^body_exceeds_navigation_limit$"
        $testArgs = @("test", "-p", "1", ".", "-run", $pattern, "-count=1", "-v", "-timeout", "30s")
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
Write-Host "Log: $logFull"

if ($TestMode -eq "Full") {
    "Full test run started: $(Get-Date -Format o)" | Set-Content -Path $logFull
    "Discovering packages with: go list ./..." | Add-Content -Path $logFull
    $packages = @(& go list ./... 2>&1)
    $listExitCode = $LASTEXITCODE
    if ($listExitCode -ne 0) {
        $packages | Out-File -FilePath $logFull -Append -Encoding utf8
        $testExitCode = $listExitCode
    }
    else {
        $testExitCode = 0
        $packageIndex = 0
        foreach ($package in $packages) {
            if ([string]::IsNullOrWhiteSpace([string]$package)) {
                continue
            }
            $packageIndex++
            $packageHeader = "===== [$packageIndex/$($packages.Count)] go test $package -count=1 -v -timeout 10s ====="
            Write-Host $packageHeader
            $packageHeader | Add-Content -Path $logFull
            & go test -p 1 $package -count=1 -v -timeout 10s *>> $logFull
            $packageExitCode = $LASTEXITCODE
            if ($packageExitCode -ne 0) {
                $testExitCode = $packageExitCode
                "Package failed with exit code $packageExitCode : $package" | Add-Content -Path $logFull
                Write-Host "Stopping after first failed package: $package"
                break
            }
        }
    }
}
else {
    Write-Host ("Command: go " + ($testArgs -join " "))
    & go @testArgs *> $logFull
    $testExitCode = $LASTEXITCODE
}

Write-Host "go test exit code: $testExitCode"
Write-Host "Log saved to: $logFull"
if ($testExitCode -ne 0) {
    Write-Host "=== Relevant failure lines ==="
    Select-String -Path $logFull -Pattern 'not enough space|FAIL|panic:|fatal error|error:|timeout' |
        Select-Object -First 100
}
exit $testExitCode
