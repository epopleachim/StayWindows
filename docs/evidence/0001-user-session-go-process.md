# Evidence: ADR 0001 user-session Go process

- **ADR:** [0001](../adr/0001-user-session-go-process.md)

## 2026-11-29: harness skeleton

- **Spec and criteria:** no product spec yet. The skeleton criteria are the session-control contract.
- **Revision:** uncommitted working tree on `harness/staywindows-start`. No commits exist.
- **Tests:** `cmd/staywindows/e2e_test.go` `TestE2ESessionControl`, `TestE2EOtherPrincipalChangesNothing`.
- **Command and result:** `pwsh -File scripts/check.ps1` exited 0. It reported `tests: found 21 ran 21 skipped 0 failed 0`, `limits: files=19 max_complexity=11 max_lines=355 duplicates=0`, and govulncheck reported `No vulnerabilities found.` `pwsh -File scripts/bootstrap.ps1` on this tree and on a clean directory copy printed `ok status paused=false` and `ok pause paused=true`, then `staywindows skeleton is running`.
- **Confirmed:** the skeleton process runs in the user session and answers only the session user. A clean directory copy can bootstrap without a Git checkout.
- **Contradicted:** none observed.
- **Learned:** `main` has no commit, so the changelog diff and a real `git clone` are still open. govulncheck's default output does not print the database time.
- **Not tested or built:** window restore, tray, sleep, remote desktop, resolution, fullscreen exit, virtual desktops. CI has not run on a GitHub remote. Branch protection is not set.
- **Owner follow-up:** Michael accepts or rejects ADR 0001. The agent does not mark it Accepted.

## 2026-11-29: module path and license

- **Spec and criteria:** Michael set the repository to https://github.com/epopleachim/StayWindows and the license to the GPL. Applied as module path `github.com/epopleachim/StayWindows` and GPL-3.0-only.
- **Revision:** uncommitted working tree on `harness/staywindows-start`. Local `origin` is `https://github.com/epopleachim/StayWindows.git`. No commit and no push.
- **Command and result:** `pwsh -File scripts/check.ps1` exited 0. It reported `tests: found 21 ran 21 skipped 0 failed 0`, `limits: files=19 max_complexity=11 max_lines=355 duplicates=0`, and govulncheck reported `No vulnerabilities found.` The compile lines named `github.com/epopleachim/StayWindows`. `git ls-remote --heads origin` printed no branches.
- **Confirmed:** product imports match the architecture fences for the new module path. `LICENSE` is the official GNU GPL version 3 text, 35149 bytes, unchanged.
- **Contradicted:** none observed.
- **Learned:** the GitHub repository responds and has no branches yet.
- **Not tested or built:** window restore, tray, sleep, remote desktop, resolution, fullscreen exit, virtual desktops. Nothing was pushed. GitHub Actions has not run. Branch protection is not set.
- **Owner follow-up:** Michael accepts or rejects ADR 0001. The copyright line says Michael, 2026. Say if that should be a full legal name. Say if the grant should be "or any later version" instead of GPL-3.0-only.
