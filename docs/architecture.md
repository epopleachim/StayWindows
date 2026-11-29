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
github.com/epopleachim/StayWindows/internal/app github.com/epopleachim/StayWindows/internal/access
```

A module package that is not the source of one of those edges may import the standard library only. Product code takes paths and hosts from the environment. This skeleton has no network client.

`access.Decide` is the only authorization decision. `App.Apply` is the only write of the pause flag, and it ignores a decision that is not allowed.
