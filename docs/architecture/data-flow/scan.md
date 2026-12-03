# Data flow: scanning

> Part of [macdoc architecture](../architecture.md).

A scan is a full crawl of the APFS Data volume. Its result, a tree of folder sizes, is stored in `state.db` and read by everything else: suggestions, projects, growth, explore and `ask`. A scan only reads the disk; the only thing it writes is macdoc's own store.

Code: `internal/engine/scan.go` (`engine.Scan`), `internal/scanner`, `internal/store`.

## Who starts a scan

| Trigger | When |
|---|---|
| `macdoc scan`, `/scan` in the dashboard | always, on request |
| bare `macdoc` | when there is no complete scan yet |
| `macdoc reclaim` cleaning at a terminal, `reclaim --yes`, dashboard `/reclaim` | always: cleaning never works from a stored scan |
| `macdoc ask`, `/ask` | when the newest scan is missing or older than 12 hours ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)) |
| MCP `refresh_scan` | when Claude asks; runs in the background |
| launchd, after `macdoc schedule enable` | every morning, `macdoc scan --quiet` |

Every other command reads the newest complete scan and warns when it is more than 6 hours old.

## The flow

```mermaid
sequenceDiagram
    participant C as Caller
    participant E as engine.Scan
    participant S as scanner
    participant DB as state.db
    C->>E: Scan
    E->>DB: begin
    E->>S: crawl the Data volume
    S-->>C: progress
    S-->>E: folder sizes
    E->>DB: save, finish, prune old scans
```

## What the crawl measures

```mermaid
flowchart LR
    E[Entry] --> K{Skipped?}
    K -->|yes| X[Not counted]
    K -->|no| A[Allocated bytes,<br/>hard links once]
    A --> N[(Folder sizes)]
    E -.->|unreadable| U[(Unmeasured:<br/>unknown, not 0)]
```

- **Sizes are allocated bytes**, not logical size, so sparse and compressed files count what they really take ([ADR 0005](../../decisions/0005-size-by-allocated-blocks.md)). Space shared with APFS clones is measured on demand for a single suggestion, as a range.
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
