# Architecture overview

How macdoc is put together today: the parts, how they depend on each other, where data lives and which rules the code relies on. The reasons behind each rule are in the [decision records](../adr/README.md); the safety rules in full are in the [safety model](../safety/safety-model.md). Each flow has its own page under [data-flow/](data-flow/).

## What it is

macdoc is a **storage doctor for developer Macs, with an explanation of why the Mac is slow**. It is one Go binary, plus an optional Swift helper for `macdoc ask`. It:

- **diagnoses** the machine (hardware, APFS container, purgeable space, local snapshots, swap, memory pressure);
- **explains where storage went**, including "System Data", by real causes: Xcode, Android, Node, Docker, Python, local AI models, Homebrew, idle projects;
- **suggests what to clean**, each item with an honest size (measured, tool-reported, estimated or unknown), a risk tier (SAFE, CAUTION, RISKY, ADVISE), its idle time and what it costs to get back;
- **cleans only what a person confirms at a real terminal**, through one package, with a re-check of every item just before acting and an audit log;
- **answers questions** in plain English with Apple's on-device model (`macdoc ask`), read-only;
- **talks to Claude** through a local MCP server that can diagnose and suggest, never clean.

It has no daemon (the optional daily scan is a launchd agent that only scans), no network access, no telemetry and no account.

### Why it exists

The target machine is a low-RAM MacBook used for full-stack and mobile development. Such machines fall into a loop:

```mermaid
flowchart LR
    A[Low RAM] --> B[Heavy swap]
    B --> C[Swap files grow on disk]
    C --> D[Free space shrinks]
    D --> E[macOS hangs, builds fail,<br/>updates won't install]
    E --> A
```

Developer tools quietly take tens of gigabytes (Docker images, Xcode DerivedData and simulators, Android system images, AI models, `node_modules`, package caches), and Finder shows most of it as an opaque bucket. Generic cleaners don't understand these tools and delete blindly; cleaning by hand risks something irreplaceable, such as Xcode Archives with their dSYMs or Docker volumes.

## The front doors

Every way in sits on the same engine. Only the CLI and the dashboard can reach the code that removes anything.

```mermaid
flowchart TB
    subgraph People["Who uses it"]
        T["Person at a Terminal"]
        C["Claude Code / Claude Desktop"]
        L["launchd (daily scan)"]
    end

    subgraph Bin["macdoc (one Go binary)"]
        CLI["CLI commands<br/>reclaim · retire · explore · vitals · scan<br/>quarantine · log · config · schedule · ask"]
        TUI["Dashboard (bare macdoc)<br/>/scan /reclaim /retire /explore /vitals /ask"]
        MCP["macdoc mcp<br/>read-only tools + refresh_scan"]
        ASK["internal/ask<br/>routing, context, 4 read-only tools, Validate"]
        ENG["internal/engine<br/>Overview · Doctor · Scan · Opportunities<br/>Projects · Slow · Status · Trend · Software · Plans"]
        EXE["internal/executor<br/>the ONLY package that deletes, moves<br/>or runs mutating commands"]
    end

    H["macdoc-ask (Swift helper)<br/>Apple FoundationModels, on-device"]
    S[("State folder<br/>~/Library/Application Support/macdoc")]

    T --> CLI
    T --> TUI
    L -->|"macdoc scan --quiet"| CLI
    C -->|stdio| MCP
    CLI --> ENG
    TUI --> ENG
    CLI --> ASK
    TUI --> ASK
    ASK --> ENG
    ASK <-->|"NDJSON over stdin/stdout"| H
    MCP --> ENG
    CLI -->|"confirmed at a TTY"| EXE
    TUI -->|"confirmed in the dashboard"| EXE
    ENG --> S
    EXE --> S

    MCP -.-x|"no import path (CI guard)"| EXE
    ASK -.-x|"no import path (CI guard)"| EXE
```

| Door | Who | What it can do | Page |
|---|---|---|---|
| CLI commands | a person, scripts (`--json`) | everything read-only; `reclaim` cleans at a real terminal after an Enter | [reclaim](data-flow/reclaim.md) |
| Dashboard (`macdoc` in a terminal) | a person | the scan view, `/reclaim`, `/retire`, `/explore`, `/vitals`, `/ask` | [dashboard](data-flow/dashboard.md) |
| `macdoc ask` and `/ask` | a person | read-only answers from the on-device model | [ask](data-flow/ask.md) |
| `macdoc mcp` | Claude | read-only tools and a read-only rescan; no plan, no clean | [MCP](mcp.md) |
| `macdoc schedule` | launchd | a read-only `macdoc scan --quiet` every morning | [scan](data-flow/scan.md) |

## Layers

Dependencies point down. The import guard (`scripts/imports.sh`) fails the build if anything other than `internal/cli` and `cmd/macdoc` depends on `internal/executor`.

```mermaid
flowchart TB
    subgraph L1["Entry"]
        main["cmd/macdoc"]
    end
    subgraph L2["Front ends"]
        cli["internal/cli"]
        mcp["internal/mcp"]
        ask["internal/ask"]
    end
    subgraph L3["Core"]
        engine["internal/engine"]
        planner["internal/planner"]
        executor["internal/executor"]
    end
    subgraph L4["Knowledge and measurement"]
        recipes["internal/recipes<br/>+ catalog/*.yaml"]
        scanner["internal/scanner"]
        probe["internal/probe"]
        projects["internal/projects"]
        inventory["internal/inventory"]
        precond["internal/precond"]
    end
    subgraph L5["State"]
        store["internal/store (SQLite)"]
        audit["internal/audit"]
        quarantine["internal/quarantine"]
        config["internal/config"]
    end
    subgraph L6["Foundations"]
        safety["internal/safety"]
        pathfold["internal/pathfold"]
        textsafe["internal/textsafe"]
        fsread["internal/fsread"]
        platform["internal/platform"]
        sandbox["internal/sandbox"]
        model["internal/model"]
    end

    main --> cli
    cli --> mcp & ask & engine & planner & executor
    mcp --> engine
    ask --> engine
    engine --> planner & recipes & scanner & probe & projects & inventory & store & audit & quarantine & config
    executor --> planner & precond & store & audit & quarantine & config & sandbox
    planner --> recipes & safety & store
    recipes --> safety & fsread & platform
    L4 --> L5
    L5 --> L6
```

## Packages

| Package | Job |
|---|---|
| `cmd/macdoc` | entry point |
| `internal/cli` | commands, rendering, the dashboard (Bubble Tea v2) and every confirmation prompt |
| `internal/engine` | UI-agnostic core used by the CLI, the dashboard, `ask` and MCP: Overview, Doctor, Scan, Opportunities (classify, merge, rank), Projects, Slow, Status, Trend, Software, Explore, plans, quarantine and audit views |
| `internal/ask` | `macdoc ask`: routing, the context it builds, the four read-only tools, chat memory, the helper protocol, `Validate` |
| `internal/ask/eval` | the dev-only eval suite for `ask`, run by `tools/askeval` |
| `internal/mcp` | the MCP server (`macdoc mcp`), on the official Go SDK |
| `internal/probe` | read-only readings: hardware, memory, swap, disk and APFS, snapshots, CPU, network, processes |
| `internal/scanner` | the parallel crawl of the Data volume: allocated bytes, hard links counted once, bounded memory, background priority |
| `internal/recipes` | what macdoc may ever act on: the recipe schema, the loader with its safety lint, the detectors, `catalog/*.yaml` |
| `internal/projects` | developer projects in the scan: idle time, build-folder weight, git state |
| `internal/inventory` | installed software and the folders it owns (for `retire`) |
| `internal/planner` | turns suggestion IDs (never paths) into a sealed, expiring plan, and `Verify` |
| `internal/precond` | preconditions checked right before an item runs (app not running, emulator stopped, Docker reachable) |
| `internal/executor` | the **only** package that deletes, moves or runs a mutating command |
| `internal/store` | SQLite state: scans, nodes, unmeasured paths, plans, quarantine, vitals, dry runs, software |
| `internal/audit` | the append-only JSONL audit log |
| `internal/quarantine` | reads quarantine manifests and entry states (read-only) |
| `internal/config` | the settings file: timings and extra protected folders (add-only) |
| `internal/safety` | canonical paths and the protected-path policy |
| `internal/pathfold` | the one definition of "the same name" (case and Unicode folding) |
| `internal/textsafe` | cleans names from the disk before a person, Claude or the model sees them |
| `internal/fsread` | capped, non-blocking regular-file reads for detectors |
| `internal/platform` | the read-only command `Runner` (and its fake), the streaming runner for the helper, the cgo shim for purgeable space |
| `internal/sandbox` | `MACDOC_SANDBOX` for executor tests; fails closed |
| `internal/model` | shared types: `Opportunity`, `Plan`, `Node`, `Bytes`, the JSON envelope |
| `helper/ask` | the Swift helper `macdoc-ask` (FoundationModels) |
| `tools/forbidcheck` | AST guard: no delete, rename, exec or shell call outside the executor |
| `tools/askeval` | runs the `ask` evals |
| `schema/*.json` | the frozen JSON Schema of every `--json` output, contract-tested |

## Where state lives

Everything macdoc keeps is in one private folder, `~/Library/Application Support/macdoc/`. Details: [storage](data-flow/storage.md).

| File | Written by | Holds |
|---|---|---|
| `state.db` | engine, planner, executor | scans and their nodes, unmeasured paths, plan records, quarantine records, vitals samples, cached dry runs, the software inventory |
| `plans/P-XXXX.json` | planner | each sealed plan, hashed; the hash is checked before it runs |
| `quarantine/Q-XXXX/` | executor | the crash-safe staging step of a folder removal, purged right away |
| `audit.jsonl` | executor | every change, one record per line, `fsync` per record |
| `config.json` | `macdoc config` | timings, protected folders, hidden recipes |

`macdoc schedule enable` also writes one file outside it, `~/Library/LaunchAgents/com.macdoc.scan.plist`. The chat memory of `/ask` is never written anywhere.

## The rules the code relies on

| Rule | Enforced by | Record |
|---|---|---|
| Only `internal/executor` changes anything | `scripts/imports.sh`, `tools/forbidcheck` | [0003](../adr/0003-executor-is-the-only-mutator.md) |
| Plans and tools take suggestion IDs, never paths | planner input types, the MCP tool-list test | [0002](../adr/0002-ids-not-paths.md) |
| Only a person at a real terminal approves a removal | the `RealTTY` check, per-item confirmations | [0001](../adr/0001-terminal-only-approval.md), [0013](../adr/0013-reclaim-cleans-on-enter.md), [0018](../adr/0018-reclaim-lists-and-asks.md) |
| Every action comes from a recipe with an exact allow-list | the recipe lint at load | [0007](../adr/0007-discovered-software-is-advisory.md), [recipe catalog](../safety/recipe-catalog.md) |
| Re-check every item right before acting; never fix up a target | `executor` and `precond` | [safety model §4.3](../safety/safety-model.md) |
| Protected paths are never touched | `internal/safety`, at plan time and again before acting | [safety model §3](../safety/safety-model.md) |
| A number is measured, tool-reported, estimated or unknown; unknown is never 0 | `model.Bytes.Source` | [0005](../adr/0005-size-by-allocated-blocks.md) |
| MCP and `ask` only read and suggest | the import guard, tool-list tests | [0015](../adr/0015-no-refresh-plan-apply-mcp-plans.md), [0019](../adr/0019-ask-uses-a-swift-helper.md), [0020](../adr/0020-ask-tools.md) |
| Names from the disk are untrusted | `internal/textsafe` on every output path | [threat model](../safety/threat-model.md) |

## Decisions that shape the whole design

| Topic | Decision |
|---|---|
| Default mode | Read-only. A read-only command never deletes anything |
| Removal | The owning tool's own command first, from an exact allow-list; otherwise a move into macdoc's quarantine, deleted right away ([0004](../adr/0004-delete-right-after-the-quarantine-move.md)) |
| Targets | Never outside `$HOME` by path, except an app bundle directly in `/Applications` ([0011](../adr/0011-app-bundles-and-support-folders.md)) and named system locations removed with an administrator prompt ([0014](../adr/0014-reclaim-system-cleanup.md)) |
| Scanning | A full crawl of the Data volume at background priority, streaming, bounded memory |
| Commands | Bare `macdoc` plus five commands that each answer one question ([0012](../adr/0012-five-commands-and-one-apply.md)) |
| Claude | Diagnoses and suggests over MCP; cannot plan or clean ([0015](../adr/0015-no-refresh-plan-apply-mcp-plans.md)) |
| On-device AI | `ask` uses Apple's on-device model through a Swift helper; nothing leaves the Mac ([0019](../adr/0019-ask-uses-a-swift-helper.md)) |
| Language | Go, one binary; cgo only for the optional purgeable-space shim; Swift only for the helper |
