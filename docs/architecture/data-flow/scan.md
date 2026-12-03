# Data flow: scanning

A scan is a full crawl of the APFS Data volume. Its result, a tree of folder sizes, is stored in `state.db` and read by everything else: suggestions, projects, growth, explore and `ask`. A scan only reads the disk; the only thing it writes is macdoc's own store.

Code: `internal/engine/scan.go` (`engine.Scan`), `internal/scanner`, `internal/store`.

## Who starts a scan

| Trigger | When |
|---|---|
| `macdoc scan`, `/scan` in the dashboard | always, on request |
| bare `macdoc` | when there is no complete scan yet |
| `macdoc reclaim` cleaning at a terminal, `reclaim --yes`, dashboard `/reclaim` | always: cleaning never works from a stored scan |
| `macdoc ask`, `/ask` | when the newest scan is missing or older than 12 hours ([ADR 0023](../../adr/0023-ask-rescans-when-stale.md)) |
| MCP `refresh_scan` | when Claude asks; runs in the background |
| launchd, after `macdoc schedule enable` | every morning, `macdoc scan --quiet` |

Every other command reads the newest complete scan and warns when it is more than 6 hours old.

## The flow

```mermaid
sequenceDiagram
    autonumber
    participant Caller as CLI / dashboard / ask / MCP
    participant Eng as engine.Scan
    participant Rec as recipes + projects
    participant Scn as scanner.Scan
    participant St as store (state.db)
    participant Dsk as Data volume

    Caller->>Eng: Scan(home, workers, progress)
    Eng->>Rec: load catalog, build Keep / KeepFile rules
    Note right of Rec: which folders must keep their own<br/>row (recipe targets, project roots)
    Eng->>St: BeginScan(root, version, now) → S-id
    Eng->>Scn: crawl(root, skip, opaque, keep)
    loop parallel workers, background QoS
        Scn->>Dsk: readdir + lstat
        Dsk-->>Scn: entries, st_blocks, inode
        Scn-->>Caller: Progress(files, bytes, current dir)
    end
    Scn-->>Eng: nodes, unmeasured paths, totals
    Eng->>St: AddNodes (batches), AddUnmeasured
    Eng->>St: FinishScan(complete | incomplete, totals)
    alt complete
        Eng->>St: PruneScansWeekly(keep 10, + 1 per week for 13 weeks)
    end
    Eng-->>Caller: ScanSummary (top level, largest, unmeasured, Data volume used)
```

## What the crawl measures

```mermaid
flowchart LR
    E[Directory entry] --> Q{Skip list?}
    Q -->|".Spotlight-V100, .fseventsd,<br/>private/var/vm, macdoc quarantine"| X[Not counted]
    Q -->|no| O{Opaque area?}
    O -->|"private/var/folders, private/var/db"| B[Measured as one bucket,<br/>never offered for action]
    O -->|no| H{Hard link seen before?}
    H -->|yes| Z[Counted once only]
    H -->|no| A["Allocated bytes = st_blocks × 512"]
    A --> K{Keep a row for it?}
    K -->|"top-level folder, recipe target,<br/>project root, big enough"| N[(node row)]
    K -->|no| P[Added to its parent's total]
    E -.->|"unreadable (no Full Disk Access)"| U[(unmeasured row:<br/>unknown, never 0)]
```

- **Sizes are allocated bytes**, not logical size, so sparse and compressed files count what they really take ([ADR 0005](../../adr/0005-size-by-allocated-blocks.md)). Space shared with APFS clones is measured on demand for a single suggestion, as a range.
- **Memory is bounded**: only folders that a later step needs are stored as rows; the rest fold into their parent.
- **Background priority**: the process lowers itself to the macOS background band, so a scan doesn't slow the Mac down. A scan takes about a minute on a typical Mac.
- **Unreadable places are recorded**, not hidden. Commands show the count, and the MCP server tells Claude when Full Disk Access is missing.

## What reads a scan

```mermaid
flowchart LR
    S[(scans + nodes<br/>in state.db)] --> O[engine.Opportunities<br/>suggestions]
    S --> P[engine.Projects<br/>idle projects]
    S --> T[engine.Trend<br/>growth between scans]
    S --> X[engine.Explore<br/>folder tree]
    S --> V[engine.Overview<br/>top-level folders]
    S --> W[engine.Software<br/>retire's sizes]
    O --> A[ask, MCP, reclaim, dashboard]
```

How a scan becomes suggestions is in [suggestions](suggestions.md).
