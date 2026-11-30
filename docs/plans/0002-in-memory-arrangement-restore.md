# Plan: in-memory arrangement restore

- **Spec:** `docs/specs/0001-in-memory-arrangement-restore.md`
- **Branch and checkout:** `main` at pushed `f272529c59c95ee8e0fb32e46a06b86c90ec5882`. The spec, ADR 0002, and this plan are uncommitted. No worktree.
- **State:** active for I3 only. I1 and I2 are verified.
- **Agreed:** Michael, 2026-11-29, in chat, selected "Agree and accept 0002 (Recommended)".

The next session resumes from this file and the git log, not from chat.

## Steps

- [x] 1. Acceptance tests for criteria 1–11 written against a substitute desktop. They failed to compile before `internal/place` existed. Criterion 12 stayed green.
- [x] 2. Placement behavior that makes those tests pass, with no Win32 import and no real window moves.
- [x] 3. After green: none needed. The check reports max complexity 11.
- [x] 4. Full check green: `pwsh -File scripts/check.ps1`.
- [x] 5. `docs/current-behavior.md` reconciled with the verified scope. Real monitors stay named as not moved until the adapter increment is verified.

## Increments and integration

| ID | Outcome / criteria | Depends on | Responsible session/person | Verification / evidence | Status |
|---|---|---|---|---|---|
| I1 | Failing acceptance tests for criteria 1–11. Criterion 12 still passes. | none | this session, after two stalled separate sessions | `go test -count=1 ./internal/place` failed to compile: undefined `Show`, `Bounds`, `Window`, and the rest of the API. | verified |
| I2 | Substitute desktop shows criteria 1–11. Stdin contract unchanged. No file and no network client. | I1 | this session | `go test -count=1 ./internal/place` passed, then `pwsh -File scripts/check.ps1` exited 0 with 32 tests. | verified |
| I3 | Win32 adapter behind the same decisions, still not moving real windows in CI or on a developer machine during tests. | I2, and Michael's dependency review of `golang.org/x/sys/windows` | unassigned | Review recorded before the import. Adapter tests use a fake Windows boundary. | blocked |

I1 is the next session. It does not add production code. I2 is the first behavior change and is red: stop before editing placement behavior unless Michael has asked for that increment. I3 does not start from this plan alone. The import stays blocked until Michael reviews `golang.org/x/sys/windows`.

Safe intermediate state after I2: the running program still moves no real windows, and `restore` on stdin is still refused. No migration and no deploy.

## Resume here

Next action: I3 stays blocked until Michael reviews the `golang.org/x/sys/windows` dependency. Do not commit or push unless Michael asks.

Handed over: uncommitted `internal/place` and the doc updates on branch `place/in-memory-restore`. Pushed `main` is still `f272529`.

## Evidence

- Red: `go test -count=1 ./internal/place` exited 1 before `place.go` existed. The compiler reported `undefined: Show` and `too many errors`.
- Green: `go test -count=1 ./internal/place ./internal/app ./internal/access ./cmd/staywindows` exited 0.
- Full check: `pwsh -File scripts/check.ps1` exited 0. `tests: found 32 ran 32 skipped 0 failed 0`. `limits: files=22 max_complexity=11 max_lines=355 duplicates=0`. govulncheck reported `No vulnerabilities found.`

## Decisions made while building

None. Identity is ADR 0002.

## Progress notes

- 2026-11-29: Plan written after Michael agreed the spec and accepted ADR 0002. No code.
- 2026-11-29: Two separate test-writing sessions stalled without creating files. The tests were then written in this session and run red, and `internal/place` was added after that. No refactor. I3 was not started.
