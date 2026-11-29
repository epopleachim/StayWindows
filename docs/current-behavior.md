# StayWindows: current behavior

- **Scope:** repository skeleton on the working tree. No release and no installed tray exist.
- **Verification basis:** acceptance of ADR 0001 and the risk-zone map, on `harness/staywindows-start`, merged to `main`. Detail and the check result are in [0001](evidence/0001-user-session-go-process.md).
- **Coverage and gaps:** session control is exercised in process and through the built binary. Window restore, sleep, remote desktop, resolution changes, fullscreen games, virtual desktops, and the tray are not built.

## Purpose and boundaries

StayWindows is a user-session program for one Windows desktop. This skeleton starts, reads actions from stdin, and exits at end of input. It does not move windows. The logged-on user is the only principal that can change the pause flag.

## Behavior

| Behavior | Outcome and limits | Implementation and tests |
|---|---|---|
| Status, pause, resume | Session user gets `ok` and the flag. Pause and resume change only the in-memory flag. | `internal/app/app.go`, `internal/access/access.go`, `cmd/staywindows/e2e_test.go` |
| Unknown action | `refused`, flag unchanged. | `TestRefusedActionDoesNotPause`, `TestE2ESessionControl` |
| Malformed line | `rejected parse`, flag unchanged. The raw line is not echoed. | `TestUnsafeLineIsRejected`, `TestE2ESessionControl` |
| Other principal | `refused`, flag unchanged. | `TestE2EOtherPrincipalChangesNothing` |

## Configuration and dependencies

`STAYWINDOWS_PRINCIPAL` overrides the principal. Unset means `session-user`. There is no config file, host, or network address. The Go module path is `github.com/epopleachim/StayWindows`. The toolchain is pinned in `go.mod`. The license is GPL-3.0-only.

## Governing decisions

[0001](adr/0001-user-session-go-process.md) is Accepted. Michael accepted it on 2026-11-29 in chat. The risk-zone map in [risk-zones.md](risk-zones.md) is accepted. Window restore is still not built.
