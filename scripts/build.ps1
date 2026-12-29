#Requires -Version 5.1
<#
.SYNOPSIS
Builds the single-file Windows release binary, optionally into a versioned zip.

.DESCRIPTION
Runs from the repository root (resolved from this script's location), so it
works from any current directory. The default output is build\NightKeeper.exe.
The GUI subsystem flag prevents a console window from opening on launch.

.PARAMETER Output
Output executable path. Relative paths resolve from the repository root.

.PARAMETER Version
Version string injected into main.version via -ldflags -X. When empty, tries
`git describe --tags --always --dirty` (pure PowerShell invocation, no bash) and
falls back to `0.1.0-dev`. Displayed on the title screen.

.PARAMETER Package
After building, create build\NightKeeper-<version>-windows-amd64.zip containing
NightKeeper.exe, LICENSE, THIRD_PARTY_NOTICES.md, README.md, PLAY.txt and an
internal SHA256SUMS.txt (SHA256 of each payload file). Also write a sibling
SHA256SUMS.txt entry file <zipname>.sha256 in build\ for verifying the zip itself.
The archive is re-extracted to a temp folder to verify every embedded SHA256.

.EXAMPLE
.\scripts\build.ps1
.EXAMPLE
.\scripts\build.ps1 -Version 1.0.0 -Package
.EXAMPLE
.\scripts\build.ps1 -Output build\debug\NightKeeper-debug.exe
#>
[CmdletBinding()]
param(
    [string]$Output = 'build\NightKeeper.exe',
    [string]$Version = '',
    [switch]$Package
)

$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
Push-Location -LiteralPath $root
try {
    $resolvedVersion = $Version.Trim()
    if ($resolvedVersion -eq '') {
        $gitOut = ''
        $prevEap = $ErrorActionPreference
        try {
            $ErrorActionPreference = 'Continue'
            $gitOut = (& git describe --tags --always --dirty 2>&1 | Out-String).Trim()
        } catch {
            $gitOut = ''
        } finally {
            $ErrorActionPreference = $prevEap
        }
        if ($LASTEXITCODE -eq 0 -and $gitOut -ne '' -and -not $gitOut.Contains('fatal')) {
            $resolvedVersion = ($gitOut -split "`r?`n")[0].Trim()
        } else {
            $resolvedVersion = '0.1.0-dev'
        }
    }
    # Sanitize version for ldflags token and filename safety (no spaces/quotes).
    $safeVersion = $resolvedVersion -replace '[\s"''\\/:*?<>|]', '-'
    if ($safeVersion -eq '') { $safeVersion = '0.1.0-dev' }

    $outPath = if ([System.IO.Path]::IsPathRooted($Output)) {
        $Output
    } else {
        Join-Path $root $Output
    }
    $outDir = Split-Path -Parent $outPath
    if ($outDir) {
        New-Item -ItemType Directory -Force -Path $outDir | Out-Null
    }

    $ldflags = "-s -w -H=windowsgui -X main.version=$safeVersion"
    Write-Host "Building NightKeeper.exe (version=$safeVersion) -> $outPath"
    & go build -trimpath -ldflags $ldflags -o $outPath .
    if ($LASTEXITCODE -ne 0) {
        exit $LASTEXITCODE
    }

    Get-Item -LiteralPath $outPath |
        Select-Object FullName, Length, LastWriteTime |
        Format-List

    if ($Package) {
        $buildDir = Join-Path $root 'build'
        $zipName = "NightKeeper-$safeVersion-windows-amd64.zip"
        $zipPath = Join-Path $buildDir $zipName
        $staging = Join-Path $env:TEMP ("nk_pkg_" + [Guid]::NewGuid().ToString('N'))
        $verifyDir = Join-Path $env:TEMP ("nk_pkg_verify_" + [Guid]::NewGuid().ToString('N'))
        try {
            New-Item -ItemType Directory -Force -Path $staging | Out-Null
            Copy-Item -LiteralPath $outPath -Destination (Join-Path $staging 'NightKeeper.exe') -Force
            foreach ($doc in @('LICENSE', 'THIRD_PARTY_NOTICES.md', 'README.md')) {
                $src = Join-Path $root $doc
                if (-not (Test-Path -LiteralPath $src)) {
                    throw "Required release file missing: $src"
                }
                Copy-Item -LiteralPath $src -Destination (Join-Path $staging $doc) -Force
            }

            $playText = @(
                'Night Keeper (Ye Xing Deng Shou)'
                ''
                'Run NightKeeper.exe (Windows 10/11 64-bit). All art and fonts are embedded.'
                'Save file: %AppData%\nightkeeper\profile.json (or NIGHTKEEPER_PROFILE env var).'
                'Controls, gameplay guide and build info: see README.md (UTF-8).'
                'Licenses: see LICENSE (MIT) and THIRD_PARTY_NOTICES.md.'
                'Verify files: PowerShell Get-FileHash -Algorithm SHA256 <file> and compare SHA256SUMS.txt.'
            ) -join "`r`n"
            [System.IO.File]::WriteAllText((Join-Path $staging 'PLAY.txt'), $playText, (New-Object System.Text.UTF8Encoding($false)))

            # Build internal SHA256SUMS.txt covering every payload file in the zip.
            $payloadFiles = Get-ChildItem -LiteralPath $staging -File | Sort-Object Name
            $lines = New-Object System.Collections.Generic.List[string]
            foreach ($f in $payloadFiles) {
                $h = (Get-FileHash -LiteralPath $f.FullName -Algorithm SHA256).Hash.ToLowerInvariant()
                $lines.Add("$h  $($f.Name)")
            }
            $sumsPath = Join-Path $staging 'SHA256SUMS.txt'
            [System.IO.File]::WriteAllLines($sumsPath, $lines.ToArray(), (New-Object System.Text.UTF8Encoding($false)))

            if (Test-Path -LiteralPath $zipPath) {
                Remove-Item -LiteralPath $zipPath -Force
            }
            Compress-Archive -Path (Join-Path $staging '*') -DestinationPath $zipPath -CompressionLevel Optimal -Force

            # Verify archive integrity by extracting and checking embedded SHA256SUMS.txt.
            New-Item -ItemType Directory -Force -Path $verifyDir | Out-Null
            Expand-Archive -LiteralPath $zipPath -DestinationPath $verifyDir -Force
            foreach ($line in [System.IO.File]::ReadAllLines((Join-Path $verifyDir 'SHA256SUMS.txt'))) {
                if ([string]::IsNullOrWhiteSpace($line)) { continue }
                $parts = $line -split '\s+', 2
                $expected = $parts[0].Trim().ToLowerInvariant()
                $fname = $parts[1].Trim()
                $actual = (Get-FileHash -LiteralPath (Join-Path $verifyDir $fname) -Algorithm SHA256).Hash.ToLowerInvariant()
                if ($actual -ne $expected) {
                    throw "SHA256 verification failed inside package for $fname"
                }
            }

            # External .sha256 sidecar for verifying the downloaded zip itself.
            $zipHash = (Get-FileHash -LiteralPath $zipPath -Algorithm SHA256).Hash.ToLowerInvariant()
            $sidecarPath = Join-Path $buildDir ($zipName + '.sha256')
            [System.IO.File]::WriteAllText($sidecarPath, "$zipHash  $zipName`r`n", (New-Object System.Text.UTF8Encoding($false)))

            Write-Host "Package created and SHA256-verified: $zipPath"
            Write-Host "Zip SHA256: $zipHash"
            Write-Host "Sidecar hash file: $sidecarPath"
        }
        finally {
            if (Test-Path -LiteralPath $staging) { Remove-Item -LiteralPath $staging -Recurse -Force -ErrorAction SilentlyContinue }
            if (Test-Path -LiteralPath $verifyDir) { Remove-Item -LiteralPath $verifyDir -Recurse -Force -ErrorAction SilentlyContinue }
        }
    }
}
finally {
    Pop-Location
}
