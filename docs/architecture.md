# Architecture

The session process is the only product entry point. Developer tools check the repo and do not change session state.

## Principals

```principals
session-user
developer
```

## Command principals

```command-principals
github.com/epopleachim/StayWindows/cmd session-user
github.com/epopleachim/StayWindows/tools developer
```

## Allowed imports

```imports
github.com/epopleachim/StayWindows/cmd/staywindows github.com/epopleachim/StayWindows/internal/app
github.com/epopleachim/StayWindows/cmd/staywindows github.com/epopleachim/StayWindows/internal/access
github.com/epopleachim/StayWindows/cmd/staywindows github.com/epopleachim/StayWindows/internal/place
github.com/epopleachim/StayWindows/cmd/staywindows github.com/epopleachim/StayWindows/internal/windesktop
github.com/epopleachim/StayWindows/internal/app github.com/epopleachim/StayWindows/internal/access
github.com/epopleachim/StayWindows/internal/place github.com/epopleachim/StayWindows/internal/access
github.com/epopleachim/StayWindows/internal/windesktop github.com/epopleachim/StayWindows/internal/place
github.com/epopleachim/StayWindows/internal/windesktop golang.org/x/sys/windows
```

A module package that is not the source of one of those edges may import the standard library only. `golang.org/x/sys/windows` is the one approved third-party import, for the Win32 adapter only, under [ADR 0003](adr/0003-win32-dependency-x-sys-windows.md). `cmd/staywindows` drives the adapter for the lifetime of the tray, which is the Windows default, and when `STAYWINDOWS_PLACEMENT=on`. `STAYWINDOWS_TRAY=off` leaves placement off unless that variable is `on`. The tray, login registration, and the event log add no import edge. Product code takes paths and hosts from the environment. This skeleton has no network client.

`access.Decide` is the only authorization decision. `App.Apply` is the only write of the pause flag, and it ignores a decision that is not allowed.
