# StayWindows

![StayWindows](assets/StayWindows%20Restore%20Orbit%20Logo.png)


StayWindows v0.1 remembers window positions in memory and puts them back when the same monitor arrangement returns while this process is still running. An arrangement is each attached monitor's device name, origin, and size. A KVM switch that changes that set and then brings it back is the case this version covers. It runs in the interactive user session. Sleep, remote desktop, resolution changes, and fullscreen games are not in this version.

It accepts `status`, `pause`, and `resume` on stdin for the session user and refuses anything else. On Windows it shows a tray icon and restores windows until Exit. The built executable carries that same mark. `STAYWINDOWS_TRAY=off` leaves session control only: the process exits at end of input and moves no windows unless `STAYWINDOWS_PLACEMENT=on`.

## Run it

Download `staywindows.exe` from the [GitHub releases](https://github.com/epopleachim/StayWindows/releases). Put it in the folder where you want it to stay. Open that file, or start it from PowerShell:

```powershell
.\staywindows.exe
```

The tray icon stays until you choose Exit. Opening the file does not open a console window. While it is running, positions are remembered for the current monitors and put back when that arrangement returns. From an existing terminal, `STAYWINDOWS_TRAY=off` still reads and writes in that window.

Click the tray icon and choose Start on login. Windows then starts this copy of the executable when you sign in. A check mark on that item means it is on. Choose the item again to turn it off. Your user account is enough. The startup entry is named StayWindows and stores the quoted path of the file that is running. After you move the file, turn Start on login off, start the executable from the new folder, and choose Start on login again.

## Commands

```powershell
pwsh -File scripts/bootstrap.ps1
pwsh -File scripts/check.ps1
pwsh -File scripts/fix.ps1
pwsh -File scripts/release.ps1 -Version v0.1.0
go build -ldflags=-H=windowsgui -o staywindows.exe ./cmd/staywindows
.\staywindows.exe
$env:STAYWINDOWS_TRAY = "off"
go run ./cmd/staywindows
```

Bootstrap builds the program, sends `status` and `pause`, and points Git at `.githooks` for this clone. The check is what CI runs. It reports formatting problems and does not rewrite files. The release command without `--commit` prints the package names and writes nothing.

## Read next

- Current behavior: [docs/current-behavior.md](docs/current-behavior.md)
- Session contract: [docs/contracts/session-control.md](docs/contracts/session-control.md)
- Agent instructions: [AGENTS.md](AGENTS.md)
- Stack profile (Draft): [docs/stack-profile.md](docs/stack-profile.md)

## License

Copyright (C) 2026 Michael.

StayWindows is free software under the GNU General Public License, version 3 only. You may redistribute it and modify it under the terms published by the Free Software Foundation, version 3. This grant does not include any later version. The license text is [LICENSE](LICENSE). There is no warranty. See that file for the full terms.

## Release

A version `v1.2.3` or `1.2.3` builds `windows/amd64` and `windows/arm64`. Each zip is named `staywindows-<version>-windows-<arch>.zip`. Inside it, at the root, are `staywindows.exe`, the GPL-3.0-only `LICENSE`, `install.ps1`, `uninstall.ps1`, and a SHA-256 checksum of the executable. `SHA256SUMS` next to the zips covers those archives. The copy that gets installed is still named `staywindows.exe`.

The installer is per user. With `--commit` it checks that checksum, copies the executable and license to `%LOCALAPPDATA%\StayWindows`, and adds a Start menu shortcut. It does not turn on Start on login, does not ask for an administrator, and does not open a network connection. Without `--commit` it prints the actions and writes nothing. Uninstall works the same way. It removes the Run value `StayWindows` only when that value is the installed executable.

```powershell
pwsh -File scripts/release.ps1 -Version v0.1.0
pwsh -File scripts/release.ps1 --commit -Version v0.1.0 -Output dist
```

The second command runs the program tests, then writes the zips, `SHA256SUMS`, and `NOTES.txt` under `dist/`. Pushing a tag such as `v1.2.3` is what publishes a GitHub release. This repository has not published one.

From an unpacked zip:

```powershell
pwsh -File .\install.ps1 --commit
pwsh -File .\uninstall.ps1 --commit
```

## CI

GitHub Actions is set up to run `scripts/check.ps1` on Windows. The local remote `origin` is <https://github.com/epopleachim/StayWindows>. Nothing has been pushed, branch protection is not configured, and Actions has not run. A local green check does not prove that gate.
