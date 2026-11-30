# Per-user install. Writes nothing unless -Commit. Does not change Start on login.
param(
    [switch]$Commit,
    [string]$Source = '',
    [string]$Destination = '',
    [string]$ShortcutDirectory = ''
)

$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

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

function Install-StayWindows {
    param(
        [switch]$Commit,
        [string]$Source,
        [string]$Destination,
        [string]$ShortcutDirectory
    )
    if ([string]::IsNullOrWhiteSpace($Source)) { $Source = $PSScriptRoot }
    if ([string]::IsNullOrWhiteSpace($Destination)) {
        $Destination = Join-Path $env:LOCALAPPDATA 'StayWindows'
    }
    if ([string]::IsNullOrWhiteSpace($ShortcutDirectory)) {
        $ShortcutDirectory = Join-Path $env:APPDATA 'Microsoft\Windows\Start Menu\Programs'
    }

    $exe = Join-Path $Source 'staywindows.exe'
    $license = Join-Path $Source 'LICENSE'
    $sums = Join-Path $Source 'SHA256SUMS'
    foreach ($required in @($exe, $license, $sums)) {
        if (-not (Test-Path -LiteralPath $required)) {
            throw "missing $(Split-Path -Leaf $required) in $Source"
        }
    }
    $expected = Read-Checksum ([System.IO.File]::ReadAllText($sums)) 'staywindows.exe'
    $actual = (Get-FileHash -Algorithm SHA256 -LiteralPath $exe).Hash.ToLower()
    if ([string]::IsNullOrWhiteSpace($expected) -or $expected -ne $actual) {
        throw 'staywindows.exe does not match SHA256SUMS'
    }

    $manifest = 'installed-files.txt'
    $link = Join-Path $ShortcutDirectory 'StayWindows.lnk'
    if (-not $Commit) {
        Write-Host "would copy staywindows.exe and LICENSE to $Destination"
        Write-Host "would write $manifest"
        Write-Host "would create shortcut $link"
        return
    }

    New-Item -ItemType Directory -Path $Destination -Force | Out-Null
    Copy-Item -LiteralPath $exe -Destination (Join-Path $Destination 'staywindows.exe') -Force
    Copy-Item -LiteralPath $license -Destination (Join-Path $Destination 'LICENSE') -Force
    $listed = "staywindows.exe`nLICENSE`n$manifest`n"
    $utf8 = New-Object System.Text.UTF8Encoding $false
    [System.IO.File]::WriteAllText((Join-Path $Destination $manifest), $listed, $utf8)
    if (-not (Test-Path -LiteralPath $ShortcutDirectory)) {
        New-Item -ItemType Directory -Path $ShortcutDirectory -Force | Out-Null
    }
    $shell = New-Object -ComObject WScript.Shell
    $shortcut = $shell.CreateShortcut($link)
    $shortcut.TargetPath = (Join-Path $Destination 'staywindows.exe')
    $shortcut.WorkingDirectory = $Destination
    $shortcut.Description = 'StayWindows'
    $shortcut.Save()
}

$sourced = $MyInvocation.InvocationName -eq '.' -or $MyInvocation.Line -match '^\s*\.\s'
if (-not $sourced) {
    Install-StayWindows -Commit:$Commit -Source $Source -Destination $Destination -ShortcutDirectory $ShortcutDirectory
}
