# 0001. StayWindows is a user-session Go process

- **Status:** Accepted
- **Date:** 2026-11-29
- **Deciders:** Michael
- **Topics:** product, runtime, language
- **Acceptance:** Michael, 2026-11-29, in chat: "Accept ADR 0001, Accept Risk Zones, and merge."

## Context

Switching a KVM source makes Windows pile windows onto the remaining monitor, and switching back does not restore them. A Windows service cannot see those windows because Session 0 is isolated from the interactive desktop. The behavior that matters is a process in the logged-on session. The name StayWindows was chosen after GitHub repository and user searches on 2026-11-29 found no exact match. The folder on disk may still be called LockWindows. On 2026-11-29 Michael set the repository to https://github.com/epopleachim/StayWindows and chose the GPL.

## Decision

1. The program name is StayWindows. The Go module path is `github.com/epopleachim/StayWindows`. The command name remains `staywindows`.
2. The program runs in the interactive user session. It is not a Windows service.
3. The language is Go. The pinned toolchain is `go1.27.4`. Win32 calls, when they are added, go through `golang.org/x/sys/windows` after a dependency review.
4. The skeleton's behavior is local session control: `status`, `pause`, and `resume` for principal `session-user`. Window restore is not part of this decision's implementation.
5. The program does not open a network connection. It has no updater, no telemetry, and no process-command-line scraping.
6. The development target is Level 3 for a personal production tool. Level 2 is the harness this setup installs before the first product feature.
7. The license is GPL-3.0-only. `LICENSE` is the official GNU GPL version 3 text, unchanged. The copyright notice names Michael and year 2026. Recipients are not offered a later GPL version.

## Consequences

A service-shaped design is out. Features that need a settings window, Store-app relaunch, or undocumented virtual-desktop COM can reopen the language choice in a later ADR. The architecture check rejects module import cycles and unlisted third-party imports. Copies of the program stay under GPL-3.0-only. Michael accepted this record on 2026-11-29. The numbered decision is frozen from that acceptance.

## Evidence

[0001 evidence](../evidence/0001-user-session-go-process.md)
