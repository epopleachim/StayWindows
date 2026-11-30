# Evidence: ADR 0002 arrangement and window identity

- **ADR:** [0002](../adr/0002-arrangement-and-window-identity.md)

## 2026-11-29: proposed, not exercised

- **Spec and criteria:** [in-memory arrangement restore](../specs/0001-in-memory-arrangement-restore.md), Draft. Michael chose the slice in chat on 2026-11-29. He has not yet agreed the written criteria, and he has not accepted this ADR.
- **Revision:** `main` at `f272529c59c95ee8e0fb32e46a06b86c90ec5882`, which is the pushed harness. This ADR and spec are uncommitted.
- **Tests:** none for placement. Existing session-control tests still describe the skeleton.
- **Command and result:** no new placement command has been run. The last checked session-control run is GitHub Actions run [46267424820](https://github.com/epopleachim/StayWindows/actions/runs/46267424820), conclusion success, job `check`, 1 minute 55 seconds, on that revision.
- **Confirmed:** none of this decision. It is Proposed.
- **Contradicted:** none observed.
- **Learned:** the log text of that Actions run was not readable from this session. The jobs API returned 403, admin rights required, for the log download.
- **Not tested or built:** arrangement identity, window identity, pause, resume-after-return, elevated windows, virtual desktops, and Win32 placement.
- **Owner follow-up:** Michael agrees the spec criteria and accepts or rejects ADR 0002. The agent does not mark either one agreed.

## 2026-11-29: agreed

- **Spec and criteria:** [in-memory arrangement restore](../specs/0001-in-memory-arrangement-restore.md), Agreed. Michael selected "Agree and accept 0002 (Recommended)" in chat.
- **Revision:** uncommitted documents on `main`, whose pushed tip remains `f272529c59c95ee8e0fb32e46a06b86c90ec5882`. No placement code.
- **Tests:** none for placement. Session-control tests were not re-run for this documentation change.
- **Command and result:** no placement command. The spec, ADR, and this entry record the agreement only.
- **Confirmed:** Michael agreed the twelve criteria and accepted ADR 0002. The numbered decision was not rewritten after that acceptance. The status line, the acceptance pointer, and the last consequences sentence record it.
- **Contradicted:** none observed.
- **Learned:** none.
- **Not tested or built:** every placement criterion. The spec is Agreed, not Built.
- **Owner follow-up:** none for this acceptance. The next session writes the failing acceptance tests. A Win32 dependency review is still required before `golang.org/x/sys/windows`.

## 2026-11-29: substitute desktop

- **Spec and criteria:** [in-memory arrangement restore](../specs/0001-in-memory-arrangement-restore.md), Built for criteria 1–12 on the substitute desktop and the existing stdin tests. The Win32 adapter is not built.
- **Revision:** uncommitted `internal/place` on branch `place/in-memory-restore`. Pushed `main` remains `f272529c59c95ee8e0fb32e46a06b86c90ec5882`.
- **Tests:** `TestRememberDoesNotMove`, `TestLeavingKeepsPriorArrangement`, `TestReturnRestoresRememberedWindows`, `TestPausedReturnRestoresOnResume`, `TestLaterObservationUpdatesMemoryWhilePaused`, `TestClosedAndNewWindowsAreNotMoved`, `TestOtherDesktopAndUnknownDesktopStay`, `TestElevatedWindowFollowsProcess`, `TestOneRefusalDoesNotStopTheRest`, `TestUnknownArrangementDoesNotMove`, `TestOtherPrincipalChangesNothing`, plus `TestE2ESessionControl` and `TestE2EOtherPrincipalChangesNothing`.
- **Command and result:** before `place.go` existed, `go test -count=1 ./internal/place` exited 1 with `undefined: Show`. After the implementation, `pwsh -File scripts/check.ps1` exited 0. It reported `tests: found 32 ran 32 skipped 0 failed 0`, `limits: files=22 max_complexity=11 max_lines=355 duplicates=0`, and govulncheck reported `No vulnerabilities found.`
- **Confirmed:** the substitute desktop keeps arrangement memory, restores on return and on resume, and skips the refused windows. `restore` on stdin is still refused. No Win32 import was added.
- **Contradicted:** none observed.
- **Learned:** the separate test sessions stalled, so the red run and the implementation happened in this session, in that order.
- **Not tested or built:** real monitors, `SetWindowPos`, sleep, remote desktop, resolution changes, fullscreen exit, and the tray.
- **Owner follow-up:** Michael reviews `golang.org/x/sys/windows` before any Win32 adapter.
