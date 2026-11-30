# 0003. Win32 calls use golang.org/x/sys/windows

- **Status:** Accepted
- **Date:** 2026-11-29
- **Deciders:** Michael
- **Topics:** dependency, runtime, security
- **Acceptance:** Michael, 2026-11-29, in chat, selected "Accept it" for this ADR. ADR 0001 clause 3 and ADR 0002 clause 9 required this review before the import is added.

## Context

ADR 0001 clause 3 fixes Go as the language and says that Win32 calls, when added, go through `golang.org/x/sys/windows` after a dependency review. ADR 0002 clause 9 repeats that the Win32 adapter calls Windows only through that module and only after the review. Increment I3 in [the plan](../plans/0002-in-memory-arrangement-restore.md) is blocked until that review is recorded. This ADR is the review.

The placement logic in `internal/place` is built and tested on a substitute `Desktop` (see [ADR 0002](0002-arrangement-and-window-identity.md) and [the spec](../specs/0001-in-memory-arrangement-restore.md)). It calls no Windows API. To put real windows back, an adapter has to implement the `Desktop` interface (`Windows`, `Current`, `Move`) against the live session. That needs Win32 surface the Go standard library does not wrap:

- Enumerate top-level windows and read their titles: `EnumWindows`, `IsWindowVisible`, `GetWindowTextW`.
- Read and set placement, including the minimized restore rectangle and the maximized state: `GetWindowPlacement`, `SetWindowPlacement`, `SetWindowPos`.
- Map a window to its monitor and read each monitor's device name, origin, and size: `MonitorFromWindow`, `EnumDisplayMonitors`, `GetMonitorInfoW`.
- Tell whether a window's process is elevated relative to this process: `GetWindowThreadProcessId`, `OpenProcess`, and token elevation queries.
- Tell whether a window is on the current virtual desktop: the documented `IVirtualDesktopManager::IsWindowOnCurrentVirtualDesktop`.

ADR 0001 names `go.mod` and `go.sum` as the lock and says the architecture check rejects an unlisted third-party import. [security.md](../security.md) clause SE-3 says a new module import is reviewed against that file before it is added, including the packages it pulls in. No third-party module is in the product code today.

### Review of golang.org/x/sys/windows

- **Provenance and maintenance:** it is an official Go subrepository, maintained by the Go team, released from `golang.org/x/sys`. It is the standard way Go programs call Windows syscalls.
- **License:** BSD-3-Clause, the Go project license. It is permissive and may be included in a GPL-3.0-only work; the BSD copyright notice is retained in the source tree. This is consistent with ADR 0001 clause 7.
- **Build shape:** pure Go. It calls system DLLs through `syscall` and needs no cgo and no C toolchain. It adds no binary blob.
- **Transitive dependencies:** the standard library and other packages inside the same `golang.org/x/sys` module only. It pulls in no further third-party module.
- **Vulnerability coverage:** the module is in scope of the Go vulnerability database, so the existing `govulncheck` check (SE-3) reports advisories against it. `go.sum` with `GOSUMDB=sum.golang.org` locks the exact bytes.
- **Undocumented COM:** the adapter does not depend on undocumented virtual-desktop COM for correctness. Where it cannot tell a window's desktop, it reports `DesktopID.Known = false`, which the placement rules already treat as "stay." ADR 0001's reason to reopen the language choice for undocumented virtual-desktop COM is unchanged; this ADR does not reach for it.

## Decision

1. `golang.org/x/sys/windows` is approved as the one third-party module for Win32 calls. It is pinned in `go.mod` and `go.sum` at the release current when the import lands, and that release is recorded in the evidence file.
2. Only the Win32 adapter package imports it. `internal/place` stays on the standard library and `internal/access`. The adapter implements `place.Desktop` and is the single source of the new import edge. The architecture import list in [architecture.md](../architecture.md) gains exactly one line, from the adapter package to `golang.org/x/sys/windows`, and no other package may import it.
3. No cgo, and no other new third-party module. A later need that would pull in another dependency, or that would reach for undocumented COM or `unsafe` beyond what this module provides, needs its own ADR.
4. The combined binary ships under GPL-3.0-only, as ADR 0001 clause 7 fixes. The BSD-3-Clause notice for this module is retained in the dependency's source.
5. [security.md](../security.md) clause SE-3 gains `golang.org/x/sys/windows` as a reviewed module import. The `govulncheck`, `go vet`, and `staticcheck` checks cover it with no suppression.
6. The import does not change the network posture. The adapter opens no network connection, adds no updater, and scrapes no command line. ADR 0001 clause 5 stays intact.
7. The testing boundary is unchanged. The adapter is tested against a fake Windows boundary. GitHub Actions and a developer machine move no real windows during tests, as [the spec](../specs/0001-in-memory-arrangement-restore.md) and ADR 0002 clause 9 require.
8. Uncertainty fails safe. Where the adapter cannot determine a window's monitor, virtual desktop, or elevation, it reports the window as unknown or not movable so that no window moves on a guess.

## Consequences

On acceptance, two check-governed files change and need Michael's review as part of that acceptance: [architecture.md](../architecture.md) gains the single adapter-to-module import edge, and [security.md](../security.md) clause SE-3 gains the module in its dependency list. Increment I3 is then unblocked: the adapter and the monitor-change watcher may be built behind the decisions already accepted. The running process still moves no real windows until that adapter is built and verified, and `restore` on stdin stays a refused action. `go.sum` remains the lock, and `govulncheck` remains the gate. If a future feature needs another dependency, undocumented virtual-desktop COM, or a network client, that reopens here or in ADR 0001, not in product code. Michael accepted this record on 2026-11-29. The numbered decision is frozen from that acceptance.

## Evidence

[0003 evidence](../evidence/0003-win32-dependency-x-sys-windows.md)
