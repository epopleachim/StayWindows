$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
Set-Location (Split-Path -Parent $PSScriptRoot)
& gofmt -w .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Write-Host 'gofmt applied. Run this command again; a second run changes nothing.'
