# Session control

## Purpose

The session process accepts one action per line on stdin from the logged-on user and writes one result per line on stdout. Pause remembers that placement must not run. The skeleton stores that flag in memory only.

## Inputs

Each line is one action name: `status`, `pause`, or `resume`. The name matches `^[a-z]{1,32}$`. The principal comes from `STAYWINDOWS_PRINCIPAL` and defaults to `session-user`.

## Outputs

An allowed action prints `ok`, the action, and the pause flag. The end-to-end test requires these lines:

```
ok status paused=false
ok pause paused=true
refused restore paused=true
rejected parse
refused pause paused=false
```

## Failures

`restore` is a known shape and an unknown action, so the process prints `refused restore paused=true` after a pause and leaves the flag set. A line that is not a single lowercase token, including `pause && calc`, prints `rejected parse` and is not applied. A principal other than `session-user` is refused, which the test records as `refused pause paused=false`.

## Side effects

`pause` sets the in-memory flag. `resume` clears it. `status` does not change it. A refused or rejected line does not change it. Nothing is written to disk and nothing is sent on the network.
