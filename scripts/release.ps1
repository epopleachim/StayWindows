# Versioned Windows packages. Writes nothing unless -Commit.
param(
    [string]$Version = '',
    [string]$Output = 'dist',
    [switch]$Commit
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function ConvertTo-ReleaseVersion {
    param([string]$Version)
    $number = $Version
    if ($number.StartsWith('v')) { $number = $number.Substring(1) }
    if ($number -notmatch '^[0-9]+\.[0-9]+\.[0-9]+$') {
        throw "version must look like v1.2.3 or 1.2.3, got: $Version"
    }
    return $number
}

function Get-ReleasePlan {
    param([string]$Version)
    $number = ConvertTo-ReleaseVersion $Version
    [pscustomobject]@{
        Version = $number
        Files   = @(
            "staywindows-$number-windows-amd64.zip",
            "staywindows-$number-windows-arm64.zip",
            'SHA256SUMS'
        )
    }
}

function Format-ChecksumLine {
    param([string]$Hash, [string]$Name)
    return ($Hash.ToLower() + '  ' + $Name)
}

function Read-Checksum {
    param([string]$Text, [string]$Name)
    foreach ($raw in ($Text -split '\r?\n')) {
        if ($raw -match '^([0-9A-Fa-f]+)  (.+)$') {
            if ($Matches[2] -eq $Name) { return $Matches[1].ToLower() }
        }
    }
    return ''
}

function Write-Utf8NoBom {
    param([string]$Path, [string]$Text)
    $utf8 = New-Object System.Text.UTF8Encoding $false
    [System.IO.File]::WriteAllText($Path, $Text, $utf8)
}

function New-RootZip {
    param([string]$Stage, [string]$ZipPath, [string[]]$Names)
    Add-Type -AssemblyName System.IO.Compression
    Add-Type -AssemblyName System.IO.Compression.FileSystem
    $zip = [System.IO.Compression.ZipFile]::Open($ZipPath, [System.IO.Compression.ZipArchiveMode]::Create)
    try {
        foreach ($name in $Names) {
            [void][System.IO.Compression.ZipFileExtensions]::CreateEntryFromFile(
                $zip, (Join-Path $Stage $name), $name)
        }
    } finally {
        $zip.Dispose()
    }
}

function Invoke-Release {
    param(
        [string]$Version,
        [string]$Output,
        [switch]$Commit
    )
    $plan = Get-ReleasePlan $Version
    if (-not $Commit) {
        Write-Host "dry-run $($plan.Version)"
        foreach ($name in $plan.Files) { Write-Host $name }
        return
    }

    $root = Split-Path -Parent $PSScriptRoot
    Push-Location $root
    try {
        # The repository check still fails the README logo link. The package gate is the program.
        & go test -count=1 ./cmd/... ./internal/...
        if ($LASTEXITCODE -ne 0) { throw "go test failed: $LASTEXITCODE" }

        $out = $Output
        if (-not [System.IO.Path]::IsPathRooted($out)) {
            $out = Join-Path (Get-Location) $out
        }
        $out = [System.IO.Path]::GetFullPath($out)
        $repo = [System.IO.Path]::GetFullPath($root)
        if ($out.TrimEnd('\') -eq $repo.TrimEnd('\')) { throw 'refusing to replace the repository' }
        $drive = [System.IO.Path]::GetPathRoot($out)
        if ($out.TrimEnd('\') -eq $drive.TrimEnd('\')) { throw 'refusing to replace a drive root' }

        if (Test-Path -LiteralPath $out) { Remove-Item -LiteralPath $out -Recurse -Force }
        New-Item -ItemType Directory -Path $out | Out-Null

        $entries = @('staywindows.exe', 'LICENSE', 'install.ps1', 'uninstall.ps1', 'SHA256SUMS')
        $savedGoos = [Environment]::GetEnvironmentVariable('GOOS')
        $savedArch = [Environment]::GetEnvironmentVariable('GOARCH')
        $savedCgo = [Environment]::GetEnvironmentVariable('CGO_ENABLED')
        $zips = @()
        try {
            foreach ($arch in @('amd64', 'arm64')) {
                $env:GOOS = 'windows'
                $env:GOARCH = $arch
                $env:CGO_ENABLED = '0'
                $stage = Join-Path $out "stage-$arch"
                New-Item -ItemType Directory -Path $stage | Out-Null
                $exe = Join-Path $stage 'staywindows.exe'
                & go build -ldflags=-H=windowsgui -o $exe ./cmd/staywindows
                if ($LASTEXITCODE -ne 0) { throw "go build $arch failed: $LASTEXITCODE" }
                Copy-Item -LiteralPath (Join-Path $root 'LICENSE') -Destination (Join-Path $stage 'LICENSE')
                Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'install.ps1') -Destination (Join-Path $stage 'install.ps1')
                Copy-Item -LiteralPath (Join-Path $PSScriptRoot 'uninstall.ps1') -Destination (Join-Path $stage 'uninstall.ps1')
                $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $exe).Hash
                Write-Utf8NoBom (Join-Path $stage 'SHA256SUMS') ((Format-ChecksumLine $hash 'staywindows.exe') + "`n")
                $zipName = "staywindows-$($plan.Version)-windows-$arch.zip"
                $zipPath = Join-Path $out $zipName
                New-RootZip -Stage $stage -ZipPath $zipPath -Names $entries
                Remove-Item -LiteralPath $stage -Recurse -Force
                $zips += $zipPath
            }
        } finally {
            [Environment]::SetEnvironmentVariable('GOOS', $savedGoos)
            [Environment]::SetEnvironmentVariable('GOARCH', $savedArch)
            [Environment]::SetEnvironmentVariable('CGO_ENABLED', $savedCgo)
        }

        $lines = @()
        foreach ($zipPath in $zips) {
            $hash = (Get-FileHash -Algorithm SHA256 -LiteralPath $zipPath).Hash
            $lines += Format-ChecksumLine $hash (Split-Path -Leaf $zipPath)
        }
        Write-Utf8NoBom (Join-Path $out 'SHA256SUMS') (($lines -join "`n") + "`n")
        $note = @(
            "StayWindows $($plan.Version)",
            '',
            "staywindows-$($plan.Version)-windows-amd64.zip",
            "staywindows-$($plan.Version)-windows-arm64.zip",
            '',
            "License: GPL-3.0-only. Source for this package is git tag v$($plan.Version).",
            '',
            'The per-user installer copies staywindows.exe and LICENSE into %LOCALAPPDATA%\StayWindows and adds a Start menu shortcut. It does not turn on Start on login and it does not open a network connection.'
        ) -join "`n"
        Write-Utf8NoBom (Join-Path $out 'NOTES.txt') ($note + "`n")
        Write-Host "wrote $out"
    } finally {
        Pop-Location
    }
}

$sourced = $MyInvocation.InvocationName -eq '.' -or $MyInvocation.Line -match '^\s*\.\s'
if (-not $sourced) {
    Invoke-Release -Version $Version -Output $Output -Commit:$Commit
}
