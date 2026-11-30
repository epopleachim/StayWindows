# Profile: Go

- **Status:** Draft
- **Applies to:** StayWindows, Go toolchain go1.27.4, standard library only in product code. staticcheck v0.8.2. govulncheck v1.10.0.

The installed `go` launcher on the setup machine was go1.24.5. `go.mod` asks for toolchain go1.27.4, which that launcher downloads. There is no Go profile in the Agent804 kit, so this file is the project profile.

## Baseline

| Concern | Tool | Why |
|---|---|---|
| Package manager and lock file | `go` modules, `go.sum` | The toolchain locks module checksums through the checksum database |
| Formatter | `gofmt` | Go's standard formatter, versioned with the toolchain |
| Linter | `go tool staticcheck` | The usual Go linter, pinned because `go vet` does not cover its checks |
| Type checker | `go test -run '^$'` | The compiler is the type checker |
| Test runner | `go test -count=1 -json` | One process, machine-readable counts |
| End-to-end tests | `cmd/staywindows/e2e_test.go` | Builds the binary and speaks the stdin protocol |
| Architecture / boundary checker | `go run ./tools/check arch` | Entry comments, import edges, cycles, `access.Decide` |
| Complexity limits | `go run ./tools/check limits` | Complexity 12, 400 lines, 8-line duplicates |
| Public-contract presence | `go run ./tools/check docs` | Contract headings and sentinel lines shared with the end-to-end test |
| Secret, static, and dependency checks | secrets scanner, `go vet`, staticcheck, govulncheck | See `docs/security.md` |
| Deployment configuration | none | No deploy step. The gap is recorded below |
| Task runner | `scripts/check.ps1`, `scripts/fix.ps1`, `scripts/bootstrap.ps1` | PowerShell 7, which is the machine shell |
| Changelog | `CHANGELOG.md` must contain `## Unreleased` | A diff against `main` waits until `main` has a commit |

## The check command

```powershell
pwsh -File scripts/check.ps1
```

Runs, in order: `gofmt -l`, `go vet`, staticcheck, compile via `go test -run '^$'`, limits, architecture, docs, secrets, govulncheck, then `go test -json` through the test report. The test report prints found, ran, skipped, and failed counts and fails on an empty suite. govulncheck output includes the vulnerability database it used. A database error fails the check.

`scripts/fix.ps1` runs `gofmt -w .` and is not part of the check.

## Style

| Language | Formatter and linter | Pinned version | Check command (reports only) | Fix command |
|---|---|---|---|---|
| Go | gofmt, staticcheck, go vet | toolchain go1.27.4, staticcheck v0.8.2 | `gofmt -l .` and `go tool staticcheck ./...` and `go vet ./...` | `pwsh -File scripts/fix.ps1` |

gofmt is the standard Go style. No project style file replaces it.

## Rule mapping

| Rule | Mechanism |
|---|---|
| IN-3, IN-5 | `tools/check` docs counts `AGENTS.md` and `CLAUDE.md` and requires `docs/current-behavior.md` |
| IN-4 | `AGENTS.md` points at current behavior, the architecture file, the contract, and the check |
| MT-1 | `docs/contracts/session-control.md` headings, plus sentinel lines that the end-to-end test contains |
| MT-2 | limits above; a planted violation fails `scripts/check.ps1` |
| MT-3 | staticcheck unused-code failures; no generated code yet |
| SE-2 | secrets, vet, staticcheck, govulncheck inside the check. See `docs/security.md` |
| SE-3 | `go.sum`, checksum database, architecture rejection of an unlisted third-party import |
| CK-1 | `scripts/check.ps1` |
| CK-6 | `.githooks/pre-commit` runs `gofmt -l` after bootstrap sets `core.hooksPath`. CI runs the full check |
| ST-1 | Style table. The check does not rewrite files |
| RV-1 | `AGENTS.md` requires a person's review before merge. No merge has happened, so this is not yet demonstrated |
| GR-1, GR-2, GR-4 | No production service and no secrets in the tree. The agent host must require human approval before `git commit` and `git push` (configured in the host, not a repo file). Completion claims have to name the command that was run |
| SK-1 | `scripts/bootstrap.ps1` |
| SK-2 | `TestE2ESessionControl` is part of `go test ./...` |
| TS-10 to TS-12 | Tests use temp binaries and do not share session state. The report fails when zero tests run |
| AR-1 | `access: session-user` on `cmd` mains, `access.Decide` before `App.Apply`, other principals refused |
| AR-3 | imports fence in `docs/architecture.md`, cycle check |
| AR-4 | `App.Apply` is the only pause-flag write, and it requires an allowed decision |
| AR-6 | stdin tokens are `^[a-z]{1,32}$`. A rejected line is not echoed |
| WK-4 | `CHANGELOG.md` must contain `## Unreleased`. The check does not diff changelog entries against `main` |
| OP-1 to OP-5 | Not applicable. The program is not an agent tool or a model feature |

## Gaps

| Rule | Why it cannot be enforced here | Instead |
|---|---|---|
| CK-8 | Local `origin` is https://github.com/epopleachim/StayWindows. Nothing is pushed, and branch protection is not set | `.github/workflows/check.yml` is the intended gate. Treat it as unverified until it has run and a red result blocks merge |
| WK-4 diff | `changelogFindings` only checks that `## Unreleased` exists. While `main` has no commits it prints a gap line. After `main` exists it still does not compare changelog text | Comparison stays a recorded gap in `tools/check/docs.go` |
| SE-3 action SHAs | Action tags float | Recorded in `docs/security.md`. Pin SHAs before the first public remote |
| GR-2 host enforcement | The commit and push approval gate is a host prompt, not an OS boundary, and not a file in this repo | A person still has to approve commit and push in chat |
| Deployment | `scripts/release.ps1 --commit` writes versioned zips and checksums. `scripts/install.ps1 --commit` copies into `%LOCALAPPDATA%\StayWindows` and adds a Start menu shortcut | Do not describe `go run` or a dry-run as installed. The check workflow does not publish a tag. `.github/workflows/release.yml` publishes only after a person pushes a matching tag, and that workflow has not run |

## Maintainability adoption

Thresholds are in `docs/maintainability.md`. New repository, no legacy exceptions.

## Skeleton

`cmd/staywindows` reads stdin and writes the session-control protocol. `TestE2ESessionControl` is the end-to-end test. `scripts/bootstrap.ps1` is the fresh-clone command.

## Security

Core scanners are in the check. The Security module is not triggered. Details are in `docs/security.md`.

## Gotchas

- `go test -json` piped in PowerShell must keep stderr off the pipe. `scripts/check.ps1` does that so the report parser sees JSON only.
- `go build ./...` would drop a `staywindows.exe` in the working tree. The check uses `go test -run '^$'` instead.
- govulncheck needs a network reach to the vulnerability database. Offline success is not implemented, and an offline run should fail.
- The pre-commit hook is a `sh` script. Git for Windows provides `sh`. A Git install without `sh` will fail the hook until bootstrap's assumption is revisited.
