$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
$Root = Split-Path -Parent $PSScriptRoot
Set-Location $Root

if (Test-Path (Join-Path $Root '.git')) {
    & git config core.hooksPath .githooks
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    Write-Host 'git hooks path set to .githooks for this clone'
}

& go test -count=1 ./...
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$bin = Join-Path ([System.IO.Path]::GetTempPath()) ("staywindows-bootstrap-" + [guid]::NewGuid().ToString() + ".exe")
try {
    & go build -ldflags=-H=windowsgui -o $bin ./cmd/staywindows
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    $env:STAYWINDOWS_TRAY = 'off'
    $output = "status`npause`nstatus" | & $bin
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
    $text = ($output | Out-String)
    if ($text -notmatch 'ok status paused=false' -or $text -notmatch 'ok pause paused=true') {
        Write-Host $text
        throw 'bootstrap: session control did not answer status and pause'
    }
    Write-Host $text
    Write-Host 'staywindows skeleton is running'
}
finally {
    if (Test-Path $bin) { Remove-Item $bin -Force }
}
