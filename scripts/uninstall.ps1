# Per-user uninstall. Writes nothing unless -Commit.
param(
    [switch]$Commit,
    [switch]$SkipRun,
    [string]$Destination = '',
    [string]$ShortcutDirectory = ''
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

function Test-RunValueMatches {
    param([string]$Stored, [string]$Installed)
    $value = $Stored.Trim()
    if ($value.Length -ge 2 -and $value.StartsWith('"') -and $value.EndsWith('"')) {
        $value = $value.Substring(1, $value.Length - 2)
    }
    return $value -eq $Installed
}

function Remove-MatchingRunValue {
    param([string]$InstalledExe, [switch]$Commit)
    $key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
    if (-not (Test-Path -LiteralPath $key)) { return }
    $item = Get-ItemProperty -LiteralPath $key -Name 'StayWindows' -ErrorAction SilentlyContinue
    if ($null -eq $item) { return }
    $stored = [string]$item.StayWindows
    if (-not (Test-RunValueMatches $stored $InstalledExe)) { return }
    if (-not $Commit) {
        Write-Host 'would remove Run value StayWindows'
        return
    }
    Remove-ItemProperty -LiteralPath $key -Name 'StayWindows'
}

function Get-ManifestNames {
    param([string]$Destination)
    $path = Join-Path $Destination 'installed-files.txt'
    if (-not (Test-Path -LiteralPath $path)) {
        throw "installed-files.txt is missing in $Destination"
    }
    $names = @()
    foreach ($raw in [System.IO.File]::ReadAllLines($path)) {
        $name = $raw.Trim()
        if ($name -eq '') { continue }
        if ($name.Contains('\') -or $name.Contains('/') -or $name -eq '.' -or $name -eq '..') {
            throw "refusing manifest path $name"
        }
        $names += $name
    }
    return $names
}

function Remove-InstalledTree {
    param([string]$Destination, [switch]$Commit)
    if (-not (Test-Path -LiteralPath $Destination)) { return }
    $root = [System.IO.Path]::GetFullPath($Destination)
    $prefix = $root.TrimEnd('\') + '\'
    foreach ($name in @(Get-ManifestNames $root)) {
        $full = [System.IO.Path]::GetFullPath((Join-Path $root $name))
        if (-not $full.StartsWith($prefix, [System.StringComparison]::OrdinalIgnoreCase)) {
            throw "refusing manifest path $name"
        }
        if (-not $Commit) {
            Write-Host "would remove $full"
            continue
        }
        if (Test-Path -LiteralPath $full) { Remove-Item -LiteralPath $full -Force }
    }
    if (-not $Commit) { return }
    $left = @(Get-ChildItem -LiteralPath $root -Force -ErrorAction SilentlyContinue)
    if ($left.Count -eq 0) { Remove-Item -LiteralPath $root -Force }
}

function Uninstall-StayWindows {
    param(
        [switch]$Commit,
        [switch]$SkipRun,
        [string]$Destination,
        [string]$ShortcutDirectory
    )
    if ([string]::IsNullOrWhiteSpace($Destination)) {
        $Destination = Join-Path $env:LOCALAPPDATA 'StayWindows'
    }
    if ([string]::IsNullOrWhiteSpace($ShortcutDirectory)) {
        $ShortcutDirectory = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
    }
    if (-not $SkipRun) {
        Remove-MatchingRunValue -InstalledExe (Join-Path $Destination 'staywindows.exe') -Commit:$Commit
    }
    $link = Join-Path $ShortcutDirectory 'StayWindows.lnk'
    if (-not $Commit) {
        Remove-InstalledTree -Destination $Destination
        Write-Host "would remove $link"
        return
    }
    Remove-InstalledTree -Destination $Destination -Commit
    if (Test-Path -LiteralPath $link) { Remove-Item -LiteralPath $link -Force }
}

$sourced = $MyInvocation.InvocationName -eq '.' -or $MyInvocation.Line -match '^\s*\.\s'
if (-not $sourced) {
    Uninstall-StayWindows -Commit:$Commit -SkipRun:$SkipRun -Destination $Destination -ShortcutDirectory $ShortcutDirectory
}
