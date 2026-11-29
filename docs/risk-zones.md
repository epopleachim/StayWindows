# Risk zones

Proposed during harness setup on 2026-11-29. Michael has not confirmed this map. Until then, agents treat the red rows as red.

A person draws this map. Agents follow it. Zones follow how much damage a change could do and how hard it is to undo.

| Zone | What an agent may do | Review |
|---|---|---|
| Green | Change freely within the plan | Normal review |
| Yellow | Change behaviour only with acceptance criteria agreed first | Review against the criteria, line by line |
| Red | Propose; stop and ask before changing behaviour | Named reviewer, every line; tests for the refusal paths |

## Map

| Path or area | Zone | Why |
|---|---|---|
| `internal/access`, session-control refusal tests, `docs/contracts/session-control.md` | Red | A mistake lets the wrong principal change session state, or hides a refusal |
| `scripts/check.ps1`, `scripts/fix.ps1`, `tools/check`, `.github/workflows/check.yml`, `.githooks`, `docs/security.md`, `AGENTS.md` | Red | These files can weaken a gate |
| Future window placement (`SetWindowPos` and display topology) | Red | It moves other programs' windows, including elevated ones if the process is elevated |
| `internal/app` pause flag | Yellow | Reversible session behavior; criteria come first |
| `README.md`, `CHANGELOG.md`, `docs/adr`, `docs/plans`, `docs/agents` | Green | Words and records. An ADR does not become Accepted from a green edit |

The named reviewer for red rows is Michael.
