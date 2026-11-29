# StayWindows: agent instructions

StayWindows restores window positions for one person on their own Windows desktop after a KVM switch, sleep, remote desktop, a resolution change, or leaving a fullscreen game. If it breaks, that person's windows end up in the wrong place. It has no account, no network client, and no agent API. The running skeleton accepts session-control commands only. It does not move windows yet.

## Check

```powershell
pwsh -File scripts/check.ps1
go test -count=1 ./cmd/staywindows -run TestE2ESessionControl
pwsh -File scripts/bootstrap.ps1
go run ./cmd/staywindows
```

`scripts/fix.ps1` rewrites Go formatting. The check only reports it.

## Rules

- Access: every `cmd/` entry point declares `access: session-user` in its first 15 lines. The check fails otherwise. Only that principal may pause, resume, or read status. Anything else is refused and changes nothing.
- Dependencies: `cmd/staywindows` may import `internal/app`, and `internal/app` may import `internal/access`. `tools/check` stays on the standard library. The check rejects any other module edge and any cycle. See `docs/architecture.md`.
- Writes: session state changes only through `App.Apply` on an allowed decision. The skeleton does not write to disk.
- Outside systems: none. Do not add a network client, updater, or telemetry without a new ADR.
- License: GPL-3.0-only. The text is `LICENSE`. Do not add a later-version grant or a second license.
- Scripts that change data are dry-run unless given `--commit`. None exist yet.
- Formatting and lint choices are in `docs/stack-profile.md`. Don't reformat files the task does not touch.
- Complexity limits and accepted exceptions: `docs/maintainability.md`.

## Working here

- Current behavior: `docs/current-behavior.md`. Start there and verify affected sources. Before review, update that page to the verified outcome, with sources, tests, and gaps.
- Before writing a behavior change, use Agent804's `spec` skill, even when the user does not name it. Resolve it through the host's available skills; for direct-file use, locate the intact kit's `skills/spec/SKILL.md` in the current environment and follow it. If unavailable, report the setup gap before implementation. Criteria come first, then tests in a separate context seen to fail, then the code.
- Work on a branch. Do not commit, push, deploy, or migrate unless asked in chat. Only a person approves: an approved plan, a tool permission, or a green check is not approval. Every merge to the main branch has a person's review.
- Do not skip, weaken, or delete a failing test to get green. If a test looks wrong, ask.
- Keep production secrets and sensitive data out of agent sessions. This app has no production service. Use synthetic window data in tests.
- Changes to checks, CI, permissions, or this file need a person to review them.
- Risk zones are in `docs/risk-zones.md`. In a red zone, stop and ask before changing behaviour.
- Non-trivial work has a plan in `docs/plans/0001-harness.md` or a later plan. Use `plan` for several dependent changes.
- **Done** means: criteria met, tests passing, the check green, `docs/current-behavior.md` matches the verified outcome, a changelog entry, and this file updated if its rules changed. Report the commands you ran and their results. A failed, skipped, or unrun check stays unrun.

## Decisions

Hard-to-reverse decisions are ADRs in `docs/adr/`. Read the ones on a topic before changing it. Accepted ADRs are rules: follow them or propose an amending ADR. `docs/adr/0001-user-session-go-process.md` is Proposed, not Accepted.
