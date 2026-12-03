# Data flow: from a scan to suggestions

> Part of [macdoc architecture](../architecture.md).

A suggestion (an *opportunity*, `O-xxxxxx`) is one thing macdoc could clean, with its size, risk tier, idle time and restore cost. `engine.Opportunities` builds the list from the newest complete scan. It is read-only and never starts a scan; the CLI, the dashboard, `ask` and MCP all call it.

Code: `internal/engine/opportunities.go`, `internal/recipes` (detectors and `catalog/*.yaml`), `internal/safety`, `internal/config`.

## The pipeline

```mermaid
flowchart LR
    S[(Scan)] --> D[Recipe detectors]
    D --> C[Classify +<br/>safety checks]
    C --> M[Merge, dedupe]
    M --> R[Rank, assign<br/>O- IDs]
```

- **Detectors** run 4 at a time, at most 90 s each. A recipe hidden with `macdoc config hide` is skipped.
- **Classify** drops a finding when its tool is missing, its identifier is unsafe, its path is protected, it was used too recently, or its idle time is unknown where a minimum applies. Each drop adds a warning.
- **Small items** (under 1 MB) are hidden unless `--small` is given.
- **Merge** removes duplicates and folds an item that sits inside another listed item into it.
- **Rank** orders by tier, then by size weighted by confidence. IDs are a hash of the scan, recipe and target.

## What a detector reads

Detectors only read. They look at the scan's nodes, read small files through `internal/fsread` (regular files only, non-blocking, size-capped) and run read-only commands through `platform.Runner` (for example `docker system df` or `xcrun simctl list`). A tool's own dry run is cached in `state.db` (`dryruns`), so listing again doesn't run it again. Detectors never run a package manager to discover things.

## How the tier is set

```mermaid
flowchart LR
    R[Recipe's tier<br/>SAFE / CAUTION / RISKY / ADVISE] --> C{SAFE, changed in<br/>the last 7 days?}
    C -->|"yes, and the recipe<br/>is not regenerable"| U[Raised to CAUTION]
    C -->|no| K[Kept]
    U --> O[Opportunity.Risk]
    K --> O
    O -.->|"shown with why"| E[engine.RaisedFrom<br/>explains a raised tier]
```

- **SAFE**: regenerable and cheap to get back (caches, DerivedData).
- **CAUTION**: regenerable, but costs a rebuild or a download.
- **RISKY**: may hold something you want; each item is confirmed on its own.
- **ADVISE**: macdoc has no action for it; it shows the steps to do it yourself.

The rules for each tier are in the [safety model](../../safety/safety-model.md) §2 and each recipe in the [recipe catalog](../../safety/recipe-catalog.md).

## Sizes

Every size carries its source, `model.Bytes{Value, Source}`:

| Source | Meaning |
|---|---|
| `measured` | from the scan's allocated bytes |
| `tool` | from the owning tool (for example Docker) |
| `estimated` | from a rule, shown as an estimate |
| `unknown` | not known; shown as unknown and never as 0 |

## Who uses the list

```mermaid
flowchart LR
    O[engine.Opportunities] --> R["macdoc reclaim<br/>(minus installed apps)"]
    O --> D["Dashboard: Suggestions tab, /reclaim"]
    O --> A["ask: context + explain_opportunity,<br/>and Validate checks every ID"]
    O --> M["MCP: list_opportunities,<br/>explain_opportunity"]
    O --> P["planner.Build:<br/>IDs → sealed plan"]
```

IDs change with every scan. A plan, an `ask` answer and an MCP result only ever name IDs from the current list.
