# Maintainability

## Navigation and contracts

- Purpose and behavior: [current-behavior.md](current-behavior.md)
- Public interfaces: [contracts/session-control.md](contracts/session-control.md), [architecture.md](architecture.md)
- Permitted dependencies: the imports fence in [architecture.md](architecture.md)
- Tests: `pwsh -File scripts/check.ps1`
- Documentation check: `go run ./tools/check docs` looks for contract headings, sentinel lines shared with `cmd/staywindows/e2e_test.go`, instruction length, and relative links. Wording still needs a person.

## Limits and review triggers

| Signal | Scope | Enforced limit or review threshold | Command or review mechanism |
|---|---|---|---|
| Function complexity | All `.go` files except `testdata` | 12 | `go run ./tools/check limits` |
| File size | Those same files | 400 lines | `go run ./tools/check limits` |
| Duplication | Those same files | 8 consecutive normalized lines | `go run ./tools/check limits` |
| Unused code | All packages | staticcheck unused-code diagnostics fail the check | `go tool staticcheck ./...` |
| Third-party imports | `cmd` and `internal` | None until reviewed | `go run ./tools/check arch` |

## Adoption baseline and exceptions

Baseline revision: none. This is a new repository. No exceptions.

## Change dispositions

Technical-debt authority: [debt.md](debt.md). It is empty.

## Measurements

| Date | Revision or preserved patch | Command and tool version | Scope | Report | Unavailable coverage |
|---|---|---|---|---|---|
| 2026-11-29 | uncommitted working tree on `harness/staywindows-start` | `pwsh -File scripts/check.ps1`, Go 1.27.4, staticcheck v0.8.2 | 19 Go files | max complexity 11, max file 355 lines, 0 duplicate blocks. Check exited 0 | nesting depth is not a separate number; it contributes to complexity |
| 2026-11-29 | uncommitted `internal/place` on `place/in-memory-restore` | `pwsh -File scripts/check.ps1` | 22 Go files | max complexity 11, max file 355 lines, 0 duplicate blocks. Check exited 0, 32 tests | nesting depth is not a separate number; it contributes to complexity |

Two snapshots are not a trend and not an exception.

- Comparison cadence: look again when the first window-restore behavior lands.
- Gardening: Michael, at that same time. No scheduled job is installed.
