#Requires -Version 5.1
<#
.SYNOPSIS
Builds the single-file Windows release binary.

.DESCRIPTION
Runs from the repository root (resolved from this script's location), so it
works from any current directory. The default output is build\NightKeeper.exe.
The GUI subsystem flag prevents a console window from opening on launch.

.PARAMETER Output
Output executable path. Relative paths resolve from the repository root.

.EXAMPLE
.\scripts\build.ps1
.EXAMPLE
.\scripts\build.ps1 -Output build\debug\NightKeeper-debug.exe
#>
[CmdletBinding()]
param(
    [string]$Output = 'build\NightKeeper.exe'
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $root
try {
    $outPath = if ([System.IO.Path]::IsPathRooted($Output)) {
        $Output
    } else {
        Join-Path $root $Output
    }
    $outDir = Split-Path -Parent $outPath
    if ($outDir) {
        New-Item -ItemType Directory -Force -Path $outDir | Out-Null
    }

    & go build -trimpath -ldflags '-s -w -H=windowsgui' -o $outPath .
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }

    Get-Item -LiteralPath $outPath |
        Select-Object FullName, Length, LastWriteTime |
        Format-List
}
finally {
    Pop-Location
}
