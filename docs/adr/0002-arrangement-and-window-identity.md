# 0002. Restore memory is keyed by monitor name, bounds, and the live window

- **Status:** Accepted
- **Date:** 2026-11-29
- **Deciders:** Michael
- **Topics:** product, placement
- **Acceptance:** Michael, 2026-11-29, in chat, selected "Agree and accept 0002 (Recommended)" for [the spec](../specs/0001-in-memory-arrangement-restore.md) and this ADR.

## Context

ADR 0001 fixes the process as a user-session Go program and leaves window restore out of that decision. Michael chose the first slice in chat on 2026-11-29: while the process is running, remember positions in memory and put them back when the same monitor arrangement returns. There is no tray, no file, and no new stdin command. `pause` still means placement must not run. Remembering continues while paused. A return that happens while paused is applied when the session resumes, if that arrangement is still current.

The identity of an arrangement and of a window decides which layout comes back. Changing either identity later would make remembered layouts miss.

## Decision

1. An arrangement is the unordered set of monitors then attached. Each monitor is its Windows device name, origin, and size in virtual-screen pixels. Two sets are the same arrangement only when those three values match for every monitor. A different resolution, origin, or membership is a different arrangement and does not receive the other arrangement's coordinates.
2. Positions are stored in the process only. The process writes no file and opens no network connection for this memory. The memory ends when the process exits.
3. A remembered window is that live window. The memory for it is dropped when the window closes. A new window does not inherit it, including when the title is the same.
4. The memory for an arrangement is the last positions observed while that arrangement was already current. The positions found at the instant an arrangement becomes current do not replace memory already stored for it.
5. Placement runs only for principal `session-user`. It runs when a remembered arrangement becomes current and the session is not paused, and when the session resumes while an arrangement that returned during pause is still current. Any other principal neither updates this memory nor moves windows.
6. A minimized window stays minimized. Its remembered restore rectangle is the one it had on that arrangement. A maximized window is maximized again on the monitor where it was maximized. A normal window returns to its remembered bounds. Windows that were not remembered, windows on another virtual desktop, and windows whose desktop is unknown stay put. The process does not switch virtual desktops.
7. One window that cannot be moved stays where it is, and the others still move. Its remembered position is kept. An elevated window is moved only when this process is elevated.
8. Tray icon, disk persistence, virtual-desktop switching, and a new stdin command are not part of this decision. `restore` stays a refused stdin action.
9. A Win32 adapter, when one is added, calls Windows only through `golang.org/x/sys/windows`, and only after the dependency review required by ADR 0001. The placement rules above are tested without moving real windows.

## Consequences

Session control from ADR 0001 stays. The stdin contract's `refused restore` line stays. The architecture import list has to name `golang.org/x/sys/windows` before product code imports it. Placement, including this identity, is red: Michael reviews it before behavior changes. A later persistence design needs its own ADR if a window or a monitor has to be recognized after this process exits. Undocumented virtual-desktop COM remains a reason to reopen the language choice, as ADR 0001 already says. Michael accepted this record on 2026-11-29. The numbered decision is frozen from that acceptance.

## Evidence

[0002 evidence](../evidence/0002-arrangement-and-window-identity.md)
