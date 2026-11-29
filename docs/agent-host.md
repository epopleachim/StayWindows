# Agent host capability record

This records the setup session on 2026-11-29. The identifiers below describe the host that ran setup, not a requirement. A different working host (for example Claude Code) must re-verify these capabilities and add its own dated record. Host-level gates named here are configured in the host, not in this repository.

- Host/client and version: Grok Build CLI, version not queried from the binary in this session
- Model identifier, OS/shell: Grok 4.7, Windows, PowerShell 7
- Orchestration/execution location: local Windows session in `C:\Users\Michael\Repos\LockWindows`
- Date, revision/patch and policy sources: 2026-11-29, uncommitted branch `harness/staywindows-start`. Project policy is `AGENTS.md` (and `CLAUDE.md`, which points at it). The commit and push approval gate was enforced by this host's own prompt configuration, not a repo file. Instruction loading rules came from this host's own user guide
- Skill installation mode and preserved kit root: Agent804 plugin skills under the user plugin install. This session read `skills/start/SKILL.md` from that install because the user invoked `/agent804:start`

| Capability | Effective configuration/source | Fixture or actual-host command/result | State and gaps |
|---|---|---|---|
| Root/nested/override instructions and loading limits | User guide: root `AGENTS.md` loads at conversation start when the folder is trusted. `CLAUDE.md` is also loaded and this repo's file only says `@AGENTS.md` | `AGENTS.md` was created during this session, after the conversation started | Configured on disk. This session has not shown a fresh load of the new file |
| Skill discovery/invocation and relocated resources | Plugin skill path used by this session | `/agent804:start` led to reading the start skill and its framework files | Invoked for start. Other skills were not invoked |
| Passing/failing checks and discovered test scope | `scripts/check.ps1` | Final run exited 0: 21 tests, 0 skipped, 0 failed. Format, complexity, size, duplication, secret, empty-suite, and undeclared-entry fixtures exited 1 and were removed | Fixture-tested in this session |
| Sandbox, tool permissions and action authorization | Session tool approvals. This host's own prompt configuration asks before `git commit` and `git push`; that gate is host-configured, not a repo file | Not an OS sandbox proof | Configured as a prompt. Live refusal of commit was not exercised |
| Current check/state/results and truthful completion claims (GR-4) | `AGENTS.md` Done section | The setup report names `scripts/check.ps1`, `scripts/bootstrap.ps1`, and `scripts/prove-fixtures.ps1` with the exits above | Exercised for this setup |
| Optional GR-8 | Not opted in | none | disabled/not opted in |
| Worktree paths and private state | Not used. One writer | none | not applicable |
| Independent acceptance/review context | Not used for this harness. The skeleton tests were written in this session | none | missing for product features; not claimed for setup |
| Approval only from the person (GR-7) | Michael asked to start the project and chose a production personal tool | ADR 0001 remains Proposed | invoked as a rule. No Accepted decision was written by the agent |

States later than "configured" are not implied. A new session is what would show `AGENTS.md` being loaded.
