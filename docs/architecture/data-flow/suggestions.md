# Data flow: from a scan to suggestions

A suggestion (an *opportunity*, `O-xxxxxx`) is one thing macdoc could clean, with its size, risk tier, idle time and restore cost. `engine.Opportunities` builds the list from the newest complete scan. It is read-only and never starts a scan; the CLI, the dashboard, `ask` and MCP all call it.

Code: `internal/engine/opportunities.go`, `internal/recipes` (detectors and `catalog/*.yaml`), `internal/safety`, `internal/config`.

## The pipeline

```mermaid
flowchart TB
    A[(Newest complete scan)] --> B[recipes.Env<br/>home, scan nodes, Runner,<br/>cached dry runs, projects]
    C[(catalog/*.yaml<br/>linted at load)] --> D
    B --> D[Run every recipe's detector<br/>4 at a time, 90 s each]
    D --> E{Recipe hidden<br/>in config?}
    E -->|yes| H1[Counted as hidden]
    E -->|no| F[Classify each finding]
    F --> G{Safe to offer?}
    G -->|"tool missing, unsafe identifier,<br/>protected path, used too recently,<br/>idle time unknown"| H2[Dropped, with a warning]
    G -->|yes| I{Under 1 MB?}
    I -->|yes| H3["Hidden unless --small"]
    I -->|no| J[Dedupe, drop equal targets,<br/>merge items inside another item]
    J --> K[Subtract nested sizes]
    K --> L["Assign IDs: hash(scan, recipe, target)"]
    L --> M[Rank: tier, then size<br/>weighted by confidence]
    M --> N[OpportunityResult<br/>items, totals per tier, warnings]
```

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
