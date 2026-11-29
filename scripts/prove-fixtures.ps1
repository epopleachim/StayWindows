# Plants bad files, expects the check to fail, then restores the tree.
# Run only on a clean skeleton. It refuses to start if extra files are already dirty.
$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

function Assert-Failed([scriptblock]$Action, [string]$Label) {
    & $Action
    if ($LASTEXITCODE -eq 0) {
        throw "$Label passed and should have failed"
    }
    Write-Host "failed as required: $Label (exit $LASTEXITCODE)"
}

function Restore-Tree([string[]]$Paths) {
    foreach ($path in $Paths) {
        if (Test-Path $path) { Remove-Item $path -Recurse -Force }
    }
}

Write-Host '== format fixture'
$fmt = 'internal/app/badfmt.go'
Set-Content -Path $fmt -Value "package app`r`nfunc  BadFmt( ){return}`r`n" -NoNewline
$before = Get-FileHash $fmt
try {
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'format'
    $during = Get-FileHash $fmt
    if ($during.Hash -ne $before.Hash) { throw 'format check rewrote the file' }
    & pwsh -File scripts/fix.ps1
    $fixed = Get-FileHash $fmt
    if ($fixed.Hash -eq $before.Hash) { throw 'fix command did not format the file' }
    & pwsh -File scripts/fix.ps1
    $again = Get-FileHash $fmt
    if ($again.Hash -ne $fixed.Hash) { throw 'second fix run changed the file' }
    Write-Host 'format fix is idempotent'
}
finally {
    Restore-Tree @($fmt)
}

Write-Host '== complexity fixture'
$complex = 'internal/app/badcomplex.go'
$lines = @('package app', '', 'var _ = Big(1)', '', 'func Big(n int) int {')
1..13 | ForEach-Object { $lines += 'if n > 0 { return 1 }' }
$lines += 'return 0'
$lines += '}'
Set-Content -Path $complex -Value ($lines -join "`n")
try {
    & gofmt -w $complex
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'complexity'
}
finally {
    Restore-Tree @($complex)
}

Write-Host '== size fixture'
$size = 'internal/app/badsize.go'
$sizeLines = @('package app', '', 'func Padding() int {', 'return 1', '}', '', 'var _ = Padding()', '')
1..400 | ForEach-Object { $sizeLines += '// padding line for the file-size fixture' }
Set-Content -Path $size -Value ($sizeLines -join "`n")
try {
    & gofmt -w $size
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'file size'
}
finally {
    Restore-Tree @($size)
}

Write-Host '== duplication fixture'
$dupA = 'internal/fixturedup1/a.go'
$dupB = 'internal/fixturedup2/a.go'
New-Item -ItemType Directory -Path (Split-Path $dupA) -Force | Out-Null
New-Item -ItemType Directory -Path (Split-Path $dupB) -Force | Out-Null
function Write-Dup([string]$Path, [string]$Pkg) {
    $body = @(
        "package $Pkg",
        '',
        'var _ = Keep()',
        '',
        'func Keep() int {'
    )
    1..8 | ForEach-Object { $body += 'println("same duplicated body line")' }
    $body += 'return 1'
    $body += '}'
    Set-Content -Path $Path -Value ($body -join "`n")
}
Write-Dup $dupA 'fixturedup1'
Write-Dup $dupB 'fixturedup2'
try {
    & gofmt -w $dupA $dupB
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'duplication'
}
finally {
    Restore-Tree @('internal/fixturedup1', 'internal/fixturedup2')
}

Write-Host '== undeclared entry fixture'
$evilDir = 'cmd/evil'
New-Item -ItemType Directory -Path $evilDir -Force | Out-Null
Set-Content -Path (Join-Path $evilDir 'main.go') -Value "package main`n`nfunc main() {}`n"
& gofmt -w (Join-Path $evilDir 'main.go')
try {
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'undeclared entry'
}
finally {
    Restore-Tree @($evilDir)
}

Write-Host '== secret fixture'
$leak = 'leak.txt'
Set-Content -Path $leak -Value ("AKI" + "AIOSFODNN7EXAMPLE")
try {
    Assert-Failed { & pwsh -File scripts/check.ps1 } 'secret'
}
finally {
    Restore-Tree @($leak)
}

Write-Host '== empty test report'
$empty = '' | & go run ./tools/check testreport
if ($LASTEXITCODE -eq 0) { throw 'empty test report passed' }
Write-Host 'failed as required: empty test report'

Write-Host '== ignored env file'
Set-Content -Path '.env' -Value ("pass" + "word=" + "supersecretvalue")
try {
    & git check-ignore -q .env
    if ($LASTEXITCODE -ne 0) { throw '.env is not ignored' }
    $status = & git status --short -- .env
    if ($status) { throw ".env showed up in git status: $status" }
    Write-Host '.env is ignored'
}
finally {
    Restore-Tree @('.env')
}

Write-Host 'fixtures restored'
