# StayWindows

StayWindows puts windows back after a KVM switch, sleep, remote desktop, a resolution change, or a fullscreen game. It runs in the interactive user session.

The repository folder may still be named LockWindows. The Go module path is `github.com/epopleachim/StayWindows`. The program command is `staywindows`. The source repository is <https://github.com/epopleachim/StayWindows>.

This tree is a walking skeleton. It accepts `status`, `pause`, and `resume` on stdin for the session user and refuses anything else. It does not move windows yet.

## Commands

```powershell
pwsh -File scripts/bootstrap.ps1
pwsh -File scripts/check.ps1
pwsh -File scripts/fix.ps1
go run ./cmd/staywindows
```

Bootstrap builds the program, sends `status` and `pause`, and points Git at `.githooks` for this clone. The check is what CI runs. It reports formatting problems and does not rewrite files.

## Read next

- Current behavior: [docs/current-behavior.md](docs/current-behavior.md)
- Session contract: [docs/contracts/session-control.md](docs/contracts/session-control.md)
- Agent instructions: [AGENTS.md](AGENTS.md)
- Stack profile (Draft): [docs/stack-profile.md](docs/stack-profile.md)

## License

Copyright (C) 2026 Michael.

StayWindows is free software under the GNU General Public License, version 3 only. You may redistribute it and modify it under the terms published by the Free Software Foundation, version 3. This grant does not include any later version. The license text is [LICENSE](LICENSE). There is no warranty. See that file for the full terms.

## CI

GitHub Actions is set up to run `scripts/check.ps1` on Windows. The local remote `origin` is <https://github.com/epopleachim/StayWindows>. Nothing has been pushed, branch protection is not configured, and Actions has not run. A local green check does not prove that gate.
