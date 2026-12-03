# Data flow: what macdoc stores

> Part of [macdoc architecture](../architecture.md).

Everything macdoc keeps is in one private folder, `~/Library/Application Support/macdoc/`, created with owner-only permissions. The only file outside it is the optional launchd agent. Nothing is ever sent anywhere.

Code: `internal/store` (SQLite, pure Go), `internal/planner/seal.go`, `internal/executor` (quarantine, audit, the launchd file), `internal/audit`, `internal/quarantine`, `internal/config`.

## The state folder

```mermaid
flowchart LR
    ENG[Engine] --> DB[(state.db)]
    PL[Planner] --> P[(plans/)]
    EX[Executor] --> Q[(quarantine/)]
    EX --> A[(audit.jsonl)]
    CFG[macdoc config] --> C[(config.json)]
```

## `state.db` tables

| Table | Holds |
|---|---|
| `scans` | one row per scan: ID, status (running, complete, incomplete), totals, macdoc version |
| `nodes` | folder sizes of a scan: path, folded path, allocated bytes, files, newest change |
| `unmeasured` | places a scan couldn't read, with the reason |
| `plans` | sealed plans: ID, scan, origin, expiry, hash, status (pending, applied) |
| `quarantine` | removals staged in quarantine: plan, item, recipe, original path, bytes, status |
| `vitals` | memory, swap and free-space samples for the swap history |
| `dryruns` | cached output of tools' own dry runs |
| `software`, `software_owner`, `software_source` | the installed-software inventory and which folders belong to what |

Rows of `nodes`, `unmeasured` and the software tables belong to a scan and go when it is pruned.

`schema_migrations` records which migrations ran; the store migrates forward on open.

## Lifetimes

| Data | Kept | Removed by |
|---|---|---|
| scans and their rows | the newest 10 complete scans, plus one per week for 13 weeks | `engine.Scan` after a complete scan (`PruneScansWeekly`) |
| plans | until they expire (30 minutes) or are applied; the record stays for the log | never deleted; an applied plan can't run again |
| quarantine entries | only while a removal runs; purged at once | the executor; a refused purge stays, listed by `macdoc quarantine` |
| audit log | forever, append-only | nobody |
| vitals samples | for `vitals` and `ask`'s 7-day swap history | best effort, pruned by age |
| `/ask` chat memory | RAM only | quitting the dashboard or loading a new scan |

## How fresh the data is

| Answer | Comes from | Freshness |
|---|---|---|
| free space, memory, swap, CPU | probes run at that moment | live |
| suggestions, projects, growth, explore | the newest complete scan | as old as that scan; commands warn after 6 hours |
| `ask` answers | the newest scan | never older than 12 hours: `ask` scans again first ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)) |
| the scan view's "stale" mark | the newest scan | stale after 12 hours (`engine.ScanTTL`) |

## Privacy

- No network calls, no telemetry, no account ([PRIVACY.md](../../../PRIVACY.md)).
- Before it writes, the executor makes the folder private (`0700`) and refuses one that is a symlink or owned by someone else.
- `scripts/shape.sh` prints the shape of a scan (counts and sizes) without any path, for bug reports.
