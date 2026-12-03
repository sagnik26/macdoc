# Data flow: what macdoc stores

Everything macdoc keeps is in one private folder, `~/Library/Application Support/macdoc/`, created with owner-only permissions. The only file outside it is the optional launchd agent. Nothing is ever sent anywhere.

Code: `internal/store` (SQLite, pure Go), `internal/planner/seal.go`, `internal/executor` (quarantine, audit, the launchd file), `internal/audit`, `internal/quarantine`, `internal/config`.

## The state folder

```mermaid
flowchart TB
    subgraph SF["~/Library/Application Support/macdoc/"]
        DB[("state.db<br/>SQLite")]
        PL["plans/<br/>P-XXXX.json"]
        QU["quarantine/<br/>Q-XXXX/ (manifest + payload)"]
        AU["audit.jsonl"]
        CF["config.json"]
        LK["plans.lock, quarantine.lock"]
    end
    LA["~/Library/LaunchAgents/<br/>com.macdoc.scan.plist"]

    SCAN[engine.Scan] -->|scans, nodes, unmeasured| DB
    OV[engine.Overview, Status] -->|vitals samples| DB
    DET[recipe detectors] -->|cached dry runs| DB
    SW[engine.Software] -->|software tables| DB
    PLN[planner] -->|plan record| DB
    PLN -->|sealed plan| PL
    EXE[executor] -->|mark applied, quarantine record| DB
    EXE --> QU
    EXE -->|append + fsync| AU
    EXE -->|schedule enable / disable| LA
    CFG[macdoc config] --> CF

    DB --> READ["Every read-only command,<br/>ask, MCP"]
    AU --> LOG["macdoc log, MCP get_audit_log"]
    QU --> QL["macdoc quarantine"]
```

## `state.db` tables

```mermaid
erDiagram
    scans ||--o{ nodes : "has"
    scans ||--o{ unmeasured : "has"
    scans ||--o{ software : "has"
    scans ||--o{ software_owner : "has"
    scans ||--o{ software_source : "has"
    scans ||--o{ plans : "made from"
    plans ||--o{ quarantine : "moved by"

    scans {
        text id PK "S-..."
        text status "running, complete, incomplete"
        int total_bytes
        int total_files
        int unmeasured_count
        text macdoc_version
    }
    nodes {
        text scan_id FK
        text path
        text path_fold "case and Unicode folded"
        text kind
        int bytes "allocated"
        int files
        int mtime_max
    }
    unmeasured {
        text scan_id FK
        text path
        text reason
    }
    plans {
        text id PK "P-XXXX"
        text scan_id
        text origin "cli or claude"
        int expires_at
        text sha256
        text status "pending, applied"
    }
    quarantine {
        text id PK "Q-XXXX"
        text plan_id
        text item_id
        text recipe_id
        text original
        int bytes
        text status
    }
    vitals {
        int at
        int swap_used
        int free_percent
        text pressure
        int disk_free
    }
    dryruns {
        text key PK
        text fingerprint
        blob stdout
    }
    software {
        text scan_id FK
        text id
        text name
        text kind
        text source
    }
    software_owner {
        text scan_id FK
        text path
        text software_id
        int bytes
        real confidence
    }
    software_source {
        text scan_id FK
        text source
        text state
    }
```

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
| `ask` answers | the newest scan | never older than 12 hours: `ask` scans again first ([ADR 0023](../../adr/0023-ask-rescans-when-stale.md)) |
| the scan view's "stale" mark | the newest scan | stale after 12 hours (`engine.ScanTTL`) |

## Privacy

- No network calls, no telemetry, no account ([PRIVACY.md](../../../PRIVACY.md)).
- Before it writes, the executor makes the folder private (`0700`) and refuses one that is a symlink or owned by someone else.
- `scripts/shape.sh` prints the shape of a scan (counts and sizes) without any path, for bug reports.
