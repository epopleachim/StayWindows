$ErrorActionPreference = 'Stop'
Set-StrictMode -Version Latest
Set-Location (Split-Path -Parent $PSScriptRoot)

function Step-Failed([string]$Message) {
    Write-Host $Message
    exit 1
}

Write-Host '== format'
$unformatted = @( & gofmt -l . )
if ($LASTEXITCODE -ne 0) {
    Step-Failed 'gofmt failed to run. Install the toolchain named in go.mod and rerun pwsh -File scripts/check.ps1.'
}
if ($unformatted.Count -gt 0) {
    Write-Host 'gofmt would change these files, and the check did not rewrite them:'
    $unformatted | ForEach-Object { Write-Host $_ }
    Step-Failed 'Fix: pwsh -File scripts/fix.ps1'
}

Write-Host '== vet'
& go vet ./...
if ($LASTEXITCODE -ne 0) {
    Step-Failed 'go vet failed. Fix the reported code. Do not hide it with a suppression.'
}

Write-Host '== staticcheck'
& go tool staticcheck ./...
if ($LASTEXITCODE -ne 0) {
    Step-Failed 'staticcheck failed. Fix the reported code. Do not silence a check to get green.'
}

Write-Host '== build'
& go test -run '^$' ./...
if ($LASTEXITCODE -ne 0) {
    Step-Failed 'packages do not compile. Fix the compiler errors before trusting the later checks.'
}

Write-Host '== repo'
& go run ./tools/check all
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host '== dependencies'
& go tool govulncheck ./...
if ($LASTEXITCODE -ne 0) {
    Step-Failed 'govulncheck failed or found a vulnerability. Upgrade the module or the Go toolchain. A skipped database is not a pass.'
}

Write-Host '== tests'
& go test -count=1 -json ./... | & go run ./tools/check testreport
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

Write-Host 'check ok'
