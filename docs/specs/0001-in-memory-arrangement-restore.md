# In-memory arrangement restore

- **Size:** large. Placement is red, and the slice adds arrangement memory and window placement.
- **Zone:** red. Future window placement in [risk-zones.md](../risk-zones.md). The stdin contract is also red and this slice does not change its lines.
- **ADRs:** [0001](../adr/0001-user-session-go-process.md) Accepted. [0002](../adr/0002-arrangement-and-window-identity.md) Accepted.
- **Security requirements:** no numbered catalog in [security.md](../security.md). The placement threat is recorded there and below.
- **Status:** Built on the substitute desktop. The Win32 adapter is not built.
- **Agreed by:** Michael, 2026-11-29, in chat, selected "Agree and accept 0002 (Recommended)" for this draft and ADR 0002.

## Why

Michael uses one Windows desktop and loses window positions when a KVM switch, sleep, remote desktop, a resolution change, or a fullscreen exit makes Windows pile windows onto the monitors that remain. StayWindows today can pause, resume, and report that flag. It does not remember or move windows. This slice puts remembered windows back when the same monitors come back, without a file and without a new command.

## Discovery and experience

Agreed in chat on 2026-11-29, from the current skeleton in [current-behavior.md](../current-behavior.md) and [session-control.md](../contracts/session-control.md):

- The first slice is automatic and in memory. No tray, no file, no virtual-desktop switch, and no new stdin command.
- Leaving an arrangement keeps the positions last observed while it was current. Positions seen after the change belong to the new arrangement only.
- An arrangement matches only when the Windows device name, origin, and size match for every monitor.
- Only windows remembered for that arrangement move. A window opened later stays. A minimized window stays minimized. A maximized window is maximized again on the monitor where it was maximized. Other virtual desktops are left alone. One window that cannot be moved does not stop the others.
- Pause blocks the move and does not block remembering. If the arrangement returns while paused, resume moves the remembered windows back when that arrangement is still current. The piled positions do not replace the kept memory.

There is no separate quality-scenario document. The harm to avoid is the same one the product names: windows ending in the wrong place, or a window moving when the session user did not allow placement.

Accepted in [ADR 0002](../adr/0002-arrangement-and-window-identity.md): the live window is the memory key. A new window with the same title does not inherit a closed window's place.

## Out of scope

Tray icon. Writing positions to disk. Matching a window or a monitor after this process exits. Switching virtual desktops, or moving a window onto another desktop. Z-order. A settings window. A new stdin verb. Changing `status`, `pause`, `resume`, `refused restore`, `rejected parse`, or the other-principal refusal. Moving real windows on a developer machine or in GitHub Actions.

## Change from current behavior

Baseline: [current-behavior.md](../current-behavior.md). The process reads `status`, `pause`, and `resume` from stdin. `restore` is refused. The pause flag is in memory. Nothing is written to disk and no window moves.

Added, once this spec is built:

- Remember top-level windows per monitor arrangement while that arrangement is current.
- Move remembered windows back when that arrangement becomes current, or on resume after a paused return.
- Skip windows the process must not move.

Preserved: the stdin lines in the session-control contract, including `refused restore paused=true`. Pause still means placement does not run. No network client.

Removed: none.

## Threat

The process can move other programs' windows. A wrong match, a paused session that still moves, or a non-session principal that still moves is the abuse. This slice forbids those results in the criteria below. It does not add an account, a file of window titles, a network client, or a listener. Elevated windows move only when this process is elevated. The same threat is recorded in [security.md](../security.md).

## Acceptance criteria

1. **Given** a session user, an unpaused session, and monitors that form arrangement A, **when** top-level windows on the current desktop are observed on A, **then** those positions are remembered for A and no window has been moved to reach that memory.
2. **Given** positions remembered for A, **when** the monitors change to a different arrangement B and the windows are observed there, **then** A's memory is unchanged and the new positions are remembered for B only.
3. **Given** memory for A, an unpaused session, and windows now sitting elsewhere, **when** A becomes current, **then** each remembered window that is still open, on the current desktop, and movable is back: a normal window at its remembered bounds, a maximized window maximized on its remembered monitor, a minimized window still minimized with its remembered restore rectangle. The positions found at the instant A became current do not replace that memory.
4. **Given** memory for A, **when** A becomes current while the session is paused, **then** no window moves and A's memory is not replaced by the piled positions. **When** the session then resumes while A is still current, **then** the move in criterion 3 happens.
5. **Given** A is current, including while paused, **when** a remembered window is observed at a new position after A was already current, **then** A's memory for that window becomes the new position. That later observation is not the arrival snapshot from criterion 3.
6. **Given** a window that was not remembered for A, or a window that closed, or a new window with the same title as a closed one, **when** A becomes current, **then** that window is not created or moved, and the closed window's memory is gone.
7. **Given** a remembered window on another virtual desktop, or a window whose desktop is unknown, **when** A becomes current, **then** that window stays and the current desktop does not change.
8. **Given** this process is not elevated, **when** A becomes current, **then** an elevated window stays and the other remembered windows still move. **Given** this process is elevated, **then** the elevated window moves too.
9. **Given** one remembered window cannot be moved, **when** A becomes current, **then** that window stays, its memory is kept, and the other remembered windows move.
10. **Given** an arrangement never observed before, **when** it becomes current, **then** no window moves because of it.
11. **Given** the principal is not `session-user`, **when** arrangements change or the session would resume, **then** no window moves and remembered positions do not change.
12. **Given** the stdin lines from [session-control.md](../contracts/session-control.md), **when** the session user sends them, **then** the process still prints `ok status paused=false`, `ok pause paused=true`, `refused restore paused=true`, `rejected parse`, and `refused pause paused=false` for the other principal. No placement path writes a file or opens a network connection.

## Verification boundaries

Criteria 1 to 11 are tested against a substitute desktop and a substitute monitor list. The substitute records moves and refusals. Those tests do not call `SetWindowPos` and do not touch the machine running them. Expected positions come from the criteria, not from production placement code.

Criterion 12 stays on the existing stdin end-to-end test. It must stay green while placement tests are red.

A Win32 adapter is out of these tests until ADR 0001's dependency review allows `golang.org/x/sys/windows`. GitHub Actions does not move real windows. There is no installed-tray check.

## Requirement trace

| Requirement | Criterion | Tests | Implementation revision | Verification evidence |
|---|---|---|---|---|
| Remember on the current arrangement | 1, 5 | `TestRememberDoesNotMove`, `TestLaterObservationUpdatesMemoryWhilePaused` | uncommitted `internal/place` | `go test -count=1 ./internal/place` passed |
| Keep the arrangement that was left | 2, 3 | `TestLeavingKeepsPriorArrangement`, `TestReturnRestoresRememberedWindows` | uncommitted `internal/place` | same command passed |
| Restore on return and on resume | 3, 4 | `TestReturnRestoresRememberedWindows`, `TestPausedReturnRestoresOnResume` | uncommitted `internal/place` | same command passed |
| Skip unknown, closed, new, and other-desktop windows | 6, 7, 10 | `TestClosedAndNewWindowsAreNotMoved`, `TestOtherDesktopAndUnknownDesktopStay`, `TestUnknownArrangementDoesNotMove` | uncommitted `internal/place` | same command passed |
| Elevated and failed moves | 8, 9 | `TestElevatedWindowFollowsProcess`, `TestOneRefusalDoesNotStopTheRest` | uncommitted `internal/place` | same command passed |
| Other principal and stdin contract | 11, 12 | `TestOtherPrincipalChangesNothing`, `TestE2ESessionControl`, `TestE2EOtherPrincipalChangesNothing` | uncommitted `internal/place` plus the skeleton | `pwsh -File scripts/check.ps1` exited 0, 32 tests |

## Open questions

None.

## Decisions this touches

[0001](../adr/0001-user-session-go-process.md) stays Accepted and still forbids a network client, a service, and an unreviewed Win32 import. [0002](../adr/0002-arrangement-and-window-identity.md) is Accepted and is the identity for this slice.
