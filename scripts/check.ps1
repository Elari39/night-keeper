#Requires -Version 5.1
<#
.SYNOPSIS
Runs the repository quality gates: gofmt, go vet and go test.

.DESCRIPTION
Checks formatting of the Go sources at the repository root, then runs
`go vet ./...` and `go test ./...` from the repository root regardless of the
caller's current directory.

.PARAMETER Short
Pass -short to go test (skips software-rendered snapshot/scaled render suites and
real multi-megabyte BGM PCM synthesis; pure logic, Bot balance assertions and
fake-builder music engine state tests still run).

.PARAMETER Race
Pass -race to go test (slower under instrumentation; with -Short uses fast fake
music builders so race checks stay practical for CI).

.EXAMPLE
.\scripts\check.ps1 -Short
.EXAMPLE
.\scripts\check.ps1 -Race
#>
[CmdletBinding()]
param(
    [switch]$Short,
    [switch]$Race
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $root
try {
    $goFiles = @(Get-ChildItem -LiteralPath $root -Filter '*.go' -File |
        ForEach-Object { $_.FullName })
    $unformatted = @(& gofmt -l @goFiles)
    if ($LASTEXITCODE -ne 0) {
        Write-Host 'gofmt failed to run.'
        exit $LASTEXITCODE
    }
    if ($unformatted.Count -gt 0) {
        Write-Host 'Unformatted Go files (run: gofmt -w <file>):'
        $unformatted | ForEach-Object { Write-Host "  $_" }
        exit 1
    }
    Write-Host '[1/3] gofmt: clean'

    & go vet ./...
    if ($LASTEXITCODE -ne 0) {
        Write-Host '[2/3] go vet: FAILED'
        exit $LASTEXITCODE
    }
    Write-Host '[2/3] go vet: ok'

    $testArgs = @('test')
    if ($Short) { $testArgs += '-short' }
    if ($Race) { $testArgs += '-race' }
    $testArgs += './...'
    & go @testArgs
    if ($LASTEXITCODE -ne 0) {
        Write-Host '[3/3] go test: FAILED'
        exit $LASTEXITCODE
    }
    Write-Host '[3/3] go test: ok'
    Write-Host 'All checks passed.'
}
finally {
    Pop-Location
}
