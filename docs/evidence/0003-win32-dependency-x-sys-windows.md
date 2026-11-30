# Evidence: ADR 0003 Win32 dependency golang.org/x/sys/windows

- **ADR:** [0003](../adr/0003-win32-dependency-x-sys-windows.md)

## 2026-11-29: proposed, desk review only

- **Revision:** branch `place/in-memory-restore`. Pushed `main` remains `f272529c59c95ee8e0fb32e46a06b86c90ec5882`. The ADR, this evidence, and `internal/place` are uncommitted. No adapter and no import exist yet.
- **Trigger:** ADR 0001 clause 3 and ADR 0002 clause 9 require a dependency review before `golang.org/x/sys/windows` is imported. Increment I3 in [the plan](../plans/0002-in-memory-arrangement-restore.md) is blocked on it.
- **Review basis:** desk review of the module's provenance, license, build shape, and dependency graph against [security.md](../security.md) clause SE-3. No import has been added, so no build, `go list`, or `govulncheck` run has exercised it in this repository.
- **Findings recorded in the ADR:** official Go subrepository maintained by the Go team; BSD-3-Clause, compatible with GPL-3.0-only; pure Go, no cgo; transitive dependencies limited to the standard library and its own `golang.org/x/sys` module; in scope of the Go vulnerability database and so covered by the existing `govulncheck` check.
- **Confirmed:** none of the decision. It is Proposed. No version is pinned yet; the exact release and `go.sum` checksum are recorded here when the import lands.
- **Contradicted:** none observed.
- **Learned:** the placement rules do not need undocumented virtual-desktop COM. An unknown desktop is reported `DesktopID.Known = false` and the window stays, so the adapter can be correct without it.
- **Not tested or built:** the Win32 adapter, real window enumeration and movement, monitor enumeration, elevation checks, the monitor-change watcher, and `go.sum` / `govulncheck` against the real import. GitHub Actions and developer machines move no real windows.
- **Owner follow-up:** Michael accepts or rejects ADR 0003. On acceptance, [architecture.md](../architecture.md) gains the adapter-to-module import edge and [security.md](../security.md) clause SE-3 gains the module, both as part of that acceptance, before any adapter code imports it. The agent does not mark the ADR accepted.

## 2026-11-29: accepted

- **Revision:** branch `place/in-memory-restore`. Pushed `main` remains `f272529c59c95ee8e0fb32e46a06b86c90ec5882`. The ADR, this evidence, and the authorized doc edits are uncommitted. Still no adapter and no import.
- **Confirmed:** Michael accepted ADR 0003 in chat on 2026-11-29 ("Accept it"). The numbered decision was not rewritten after acceptance; the status line, the acceptance pointer, and the last consequences sentence record it.
- **Authorized edits applied:** [architecture.md](../architecture.md) gained one allowed import edge, `internal/windesktop` to `golang.org/x/sys/windows`. `internal/windesktop` is the chosen name for the Win32 adapter package; it does not exist yet, so the edge is an allowance only. [security.md](../security.md) clause SE-3 records the module as reviewed and approved, pinned in `go.sum` when the adapter first imports it.
- **Command and result:** `pwsh -File scripts/check.ps1` exited 0 after the edits. The allowed-import edge for a package that does not yet exist is an allowance and does not fail the architecture check.
- **Contradicted:** none observed.
- **Learned:** none.
- **Not tested or built:** the Win32 adapter, the real import, `go.sum` and `govulncheck` against it, monitor enumeration, elevation checks, and the monitor-change watcher. GitHub Actions and developer machines move no real windows.
- **Owner follow-up:** none for the acceptance. Increment I3 is unblocked. Building the adapter adds the remaining `internal/windesktop` to `internal/place` and `cmd/staywindows` to `internal/windesktop` edges, which Michael reviews with that increment.

## 2026-11-29: adapter behind a fake boundary

- **Revision:** uncommitted `internal/windesktop` on branch `place/in-memory-restore`. Pushed `main` remains `f272529c59c95ee8e0fb32e46a06b86c90ec5882`.
- **Pinned release:** `golang.org/x/sys v0.50.0`, the version already locked in this module, now a direct requirement in `go.mod` and `go.sum`.
- **Built:** `internal/windesktop` maps seam data to `place` types. `windesktop_windows.go` and `windesktop_move_windows.go` call Win32 through `golang.org/x/sys/windows`. Tests use a fake boundary and do not call those files' entry point.
- **Not built:** wiring into `cmd/staywindows`, and a monitor watcher. The running process still moves no real windows, and `restore` on stdin stays refused.
- **Command and result:** `go test -count=1 ./internal/windesktop` exited 0. `go test -count=1 ./...` exited 0. `pwsh -File scripts/check.ps1` exited 0 with `limits: files=26 max_complexity=11 max_lines=358 duplicates=0`, `No vulnerabilities found.`, `tests: found 39 ran 39 skipped 0 failed 0`, and `check ok`.
