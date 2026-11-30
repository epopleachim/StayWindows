# Tests for the release package. They do not build a release or write the Run key.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest

$ScriptDir = $PSScriptRoot
$failed = 0

function Assert-True {
    param([bool]$Condition, [string]$Message)
    if (-not $Condition) {
        Write-Host "FAIL $Message"
        $script:failed++
    }
}

. (Join-Path $ScriptDir 'release.ps1')
. (Join-Path $ScriptDir 'install.ps1')
. (Join-Path $ScriptDir 'uninstall.ps1')

$plan = Get-ReleasePlan 'v0.1.0'
Assert-True ($plan.Version -eq '0.1.0') "version $($plan.Version)"
Assert-True ($plan.Files -contains 'staywindows-0.1.0-windows-amd64.zip') 'amd64 zip name'
Assert-True ($plan.Files -contains 'staywindows-0.1.0-windows-arm64.zip') 'arm64 zip name'
Assert-True ($plan.Files -contains 'SHA256SUMS') 'checksum file'
$bad = $false
try { ConvertTo-ReleaseVersion 'v0.1' } catch { $bad = $true }
Assert-True $bad 'short version accepted'

$dry = Join-Path ([System.IO.Path]::GetTempPath()) ("staywindows-release-dry-" + [guid]::NewGuid().ToString())
& pwsh -NoProfile -File (Join-Path $ScriptDir 'release.ps1') -Version '0.1.0' -Output $dry
Assert-True ($LASTEXITCODE -eq 0) "dry-run exit $LASTEXITCODE"
Assert-True (-not (Test-Path $dry)) 'dry-run wrote output'

$line = Format-ChecksumLine 'ABCD' 'staywindows.exe'
Assert-True ($line -eq 'abcd  staywindows.exe') "checksum line $line"
Assert-True ((Read-Checksum $line 'staywindows.exe') -eq 'abcd') 'checksum read'
Assert-True ((Read-Checksum $line 'other.exe') -eq '') 'checksum other name'

Assert-True (Test-RunValueMatches '"C:\Stay\staywindows.exe"' 'C:\Stay\staywindows.exe') 'quoted run value'
Assert-True (-not (Test-RunValueMatches '"C:\Other\staywindows.exe"' 'C:\Stay\staywindows.exe')) 'different run value'

$installText = Get-Content -Raw (Join-Path $ScriptDir 'install.ps1')
Assert-True ($installText -notmatch 'CurrentVersion\\Run') 'install script writes the Run key'

$source = Join-Path ([System.IO.Path]::GetTempPath()) ("staywindows-pkg-" + [guid]::NewGuid().ToString())
$dest = Join-Path ([System.IO.Path]::GetTempPath()) ("staywindows-dest-" + [guid]::NewGuid().ToString())
$menu = Join-Path ([System.IO.Path]::GetTempPath()) ("staywindows-menu-" + [guid]::NewGuid().ToString())
New-Item -ItemType Directory -Path $source | Out-Null
Set-Content -Path (Join-Path $source 'staywindows.exe') -Value 'not a real executable' -Encoding ascii
Set-Content -Path (Join-Path $source 'LICENSE') -Value 'GPL-3.0-only' -Encoding ascii
$hash = (Get-FileHash -Algorithm SHA256 (Join-Path $source 'staywindows.exe')).Hash.ToLower()
Set-Content -Path (Join-Path $source 'SHA256SUMS') -Value (Format-ChecksumLine $hash 'staywindows.exe') -Encoding ascii
Copy-Item (Join-Path $ScriptDir 'install.ps1') (Join-Path $source 'install.ps1')
Copy-Item (Join-Path $ScriptDir 'uninstall.ps1') (Join-Path $source 'uninstall.ps1')

& pwsh -NoProfile -File (Join-Path $source 'install.ps1') -Source $source -Destination $dest -ShortcutDirectory $menu
Assert-True (-not (Test-Path $dest)) 'install dry-run wrote files'

& pwsh -NoProfile -File (Join-Path $source 'install.ps1') --commit -Source $source -Destination $dest -ShortcutDirectory $menu
Assert-True (Test-Path (Join-Path $dest 'staywindows.exe')) 'installed exe'
Assert-True (Test-Path (Join-Path $dest 'LICENSE')) 'installed license'
Assert-True (Test-Path (Join-Path $menu 'StayWindows.lnk')) 'start menu shortcut'

& pwsh -NoProfile -File (Join-Path $source 'uninstall.ps1') --commit -SkipRun -Destination $dest -ShortcutDirectory $menu
Assert-True (-not (Test-Path $dest)) 'uninstall left the folder'
Assert-True (-not (Test-Path (Join-Path $menu 'StayWindows.lnk'))) 'uninstall left the shortcut'

Remove-Item $source -Recurse -Force
if (Test-Path $menu) { Remove-Item $menu -Recurse -Force }

if ($failed -gt 0) {
    Write-Host "$failed failed"
    exit 1
}
Write-Host 'release tests passed'
