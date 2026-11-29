# Security

- **Owner:** Michael. Report a suspected problem in the working session.
- **Module:** Security is not triggered. The program is one person's local desktop tool. It does not take accounts, hold other people's data, handle money, write to another system, or listen on a network. Revisit this if a network client, an updater, or a shared machine install is proposed.
- **Last reviewed:** 2026-11-29, initial skeleton.

## Checks (SE-2)

| Check | Command | How we know it fails | Advisory freshness |
|---|---|---|---|
| Secrets | `go run ./tools/check secrets`, inside `scripts/check.ps1` | A planted `AKIA` key in the worktree is a finding. Unreadable files are findings, not skips. | Patterns ship in `tools/check/secrets.go`. There is no external feed. |
| Static analysis | `go vet ./...` and `go tool staticcheck ./...` | A vet or staticcheck diagnostic fails the check. There is no suppression file. | `staticcheck` v0.8.2, locked in `go.mod`. |
| Dependencies | `go tool govulncheck ./...` | A vulnerability, a tool error, or a database failure fails the check. There is no `-scan` skip. | govulncheck v1.10.0 downloads the Go vulnerability database when the check runs. A failed download is a failure. |

## Dependencies (SE-3)

The skeleton's own code imports the standard library only. Tool binaries are Go toolchain tools, pinned with `go get -tool` and `go.sum`:

- Go toolchain `go1.27.4` from the Go team (`go.mod` toolchain line). The launcher on this machine may be older. The go command downloads the pinned toolchain from the official proxy.
- `honnef.co/go/tools/cmd/staticcheck` v0.8.2, Dominik Honnef, module proxy and checksum database.
- `golang.org/x/vuln/cmd/govulncheck` v1.10.0, the Go team, module proxy and checksum database.

A new module import is reviewed against this file before it is added, including the packages it pulls in. The architecture check rejects an unlisted third-party import. `go.sum` is the lock. The build uses `GOSUMDB=sum.golang.org` and does not need a production credential.

GitHub Actions use `actions/checkout@v4` and `actions/setup-go@v5` by tag, not by commit SHA. That pin is still open. Local `origin` is https://github.com/epopleachim/StayWindows. Nothing has been pushed, so those actions have not run here.
