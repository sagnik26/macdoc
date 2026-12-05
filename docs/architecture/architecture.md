# macdoc architecture

The architecture of the whole project in one place: what macdoc is, its parts and how they depend on each other, how data moves through it, where it is stored, and the rules the code relies on. Each flow has its own doc in [data-flow/](data-flow/), the on-device AI has its own folder, [on-device-ai/](on-device-ai/on-device-ai.md), and the MCP server has [mcp.md](mcp.md); each is linked from the section that introduces it. The reasons behind each rule are in the [decision records](../decisions/README.md); the safety rules in full are in the [safety model](../safety/safety-model.md).

## Contents

| Section | Detailed docs |
|---|---|
| [What it is](#what-it-is) | |
| [The front doors](#the-front-doors) | [mcp.md](mcp.md) |
| [Layers](#layers) and [packages](#packages) | |
| [How data moves](#how-data-moves) | [scan.md](data-flow/scan.md) · [suggestions.md](data-flow/suggestions.md) · [reclaim.md](data-flow/reclaim.md) · [retire.md](data-flow/retire.md) · [diagnosis.md](data-flow/diagnosis.md) · [ask.md](data-flow/ask.md) · [dashboard.md](data-flow/dashboard.md) |
| [On-device AI](#on-device-ai) | [on-device-ai/on-device-ai.md](on-device-ai/on-device-ai.md) · [on-device-model.md](on-device-ai/on-device-model.md) · [routing.md](on-device-ai/routing.md) · [context-and-tools.md](on-device-ai/context-and-tools.md) · [chat-memory.md](on-device-ai/chat-memory.md) · [improvement-plan.md](on-device-ai/improvement-plan.md) · [hybrid-router.md](on-device-ai/hybrid-router.md) |
| [Where state lives](#where-state-lives) | [storage.md](data-flow/storage.md) |
| [The rules the code relies on](#the-rules-the-code-relies-on) | [safety model](../safety/safety-model.md) · [threat model](../safety/threat-model.md) |
| [Decisions that shape the whole design](#decisions-that-shape-the-whole-design) | [ADR index](../decisions/README.md) |

## What it is

macdoc is a **storage doctor for developer Macs, with an explanation of why the Mac is slow**. It is one Go binary, plus an optional Swift helper for `macdoc ask`. It:

- **diagnoses** the machine (hardware, APFS container, purgeable space, local snapshots, swap, memory pressure);
- **explains where storage went**, including "System Data", by real causes: Xcode, Android, Node, Docker, Python, local AI models, Homebrew, idle projects;
- **suggests what to clean**, each item with an honest size (measured, tool-reported, estimated or unknown), a risk tier (SAFE, CAUTION, RISKY, ADVISE), its idle time and what it costs to get back;
- **cleans only what a person confirms at a real terminal**, through one package, with a re-check of every item just before acting and an audit log;
- **answers questions** in plain English with Apple's on-device model (`macdoc ask`), read-only;
- **talks to Claude** through a local MCP server that diagnoses and suggests; it cleans SAFE and CAUTION items only when the person turns MCP cleanup on and approves each cleanup in a dialog ([0025](../decisions/0025-mcp-cleans-after-the-person-approves.md)).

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

Every way in sits on the same engine. Only the CLI and the dashboard can reach the executor, the code that removes anything; the import guard fails the build if MCP or `ask` ever could.

```mermaid
flowchart LR
    P[Person] --> CLI[CLI and dashboard]
    C[Claude] --> MCP[macdoc mcp]
    CLI --> ASK[ask]
    CLI --> ENG[Engine]
    ASK --> ENG
    MCP --> ENG
    CLI -->|confirmed| EXE[Executor]
```

| Door | Who | What it can do | Page |
|---|---|---|---|
| CLI commands | a person, scripts (`--json`) | everything read-only; `reclaim` cleans at a real terminal after an Enter | [reclaim](data-flow/reclaim.md) |
| Dashboard (`macdoc` in a terminal) | a person | the scan view, `/reclaim`, `/retire`, `/explore`, `/vitals`, `/ask` | [dashboard](data-flow/dashboard.md) |
| `macdoc ask` and `/ask` | a person | read-only answers from the on-device model | [on-device AI](on-device-ai/on-device-ai.md) |
| `macdoc mcp` | Claude | read-only tools and a read-only rescan; with MCP cleanup on, `clean_opportunities` for SAFE and CAUTION items after the person approves a dialog | [MCP](mcp.md) |
| `macdoc schedule` | launchd | a read-only `macdoc scan --quiet` every morning | [scan](data-flow/scan.md) |

## Layers

Dependencies point down. The import guard (`scripts/imports.sh`) fails the build if anything other than `internal/cli` and `cmd/macdoc` depends on `internal/executor`.

```mermaid
flowchart TB
    F["Front ends: cli, mcp, ask"] --> C["Core: engine, planner, executor"]
    C --> K["Knowledge: recipes, scanner, probe, projects, inventory"]
    K --> S["State: store, audit, quarantine, config"]
    S --> B["Foundations: safety, textsafe, platform, model"]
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

## How data moves

One scan feeds almost everything. Live readings come straight from the probes. Only a confirmed plan reaches the executor.

```mermaid
flowchart LR
    D[(Disk)] --> S[Scan] --> DB[(state.db)]
    DB --> SUG[Suggestions]
    PR[Probes] --> DG[Diagnosis]
    SUG --> UI[CLI, dashboard,<br/>ask, MCP]
    DG --> UI
    UI -->|person confirms| EX[Executor]
    EX --> D
```

| Flow | What happens | Detailed doc |
|---|---|---|
| Scanning | a background-priority crawl of the Data volume, stored as folder sizes; started on request, by `reclaim`, by `ask` after 12 hours, by MCP or by the daily agent | [scan.md](data-flow/scan.md) |
| Suggestions | every recipe's detector runs over the scan; findings are classified, safety-checked, merged and ranked into `O-` IDs | [suggestions.md](data-flow/suggestions.md) |
| Cleaning | a fresh scan, the person's choice, a sealed plan of IDs, a confirmation at a real terminal, then the executor re-checks and acts on each item | [reclaim.md](data-flow/reclaim.md) |
| Retiring software | discovery and attribution of installed programs; in the dashboard, a program's app and data folders deleted through the same executor | [retire.md](data-flow/retire.md) |
| Diagnosis | read-only probes behind the overview, `vitals` and the slowness verdict | [diagnosis.md](data-flow/diagnosis.md) |
| `macdoc ask` | Go routes the question, builds a context, lets the on-device model call four read-only tools, and validates the answer | [ask.md](data-flow/ask.md) |
| Dashboard | pages, keys and background work reaching the screen as messages | [dashboard.md](data-flow/dashboard.md) |
| MCP | Claude reads and suggests through read-only tools; with MCP cleanup on (`mcp_write` in `config.json`, read every 2 s), it can clean SAFE and CAUTION items after a dialog | [mcp.md](mcp.md) |

## On-device AI

`macdoc ask` and the dashboard's `/ask` chat use Apple's on-device model, through a small Swift helper. The design rule is **Go decides, the model only words the answer**: routing, lookups, what the model may see, and checking its answer are all plain Go.

```mermaid
flowchart LR
    Q[Question] --> R[Routing]
    R --> C[Context + tools]
    C --> M[On-device model]
    M --> V[Validate]
    V --> A[Answer]
```

| Doc | Covers |
|---|---|
| [on-device-ai/on-device-ai.md](on-device-ai/on-device-ai.md) | the AI architecture as a whole: components, code map, validation and trust, what it can never do, testing |
| [on-device-ai/on-device-model.md](on-device-ai/on-device-model.md) | Apple's Foundation Models, the `macdoc-ask` helper, its protocol, instructions and limits |
| [on-device-ai/routing.md](on-device-ai/routing.md) | triage first, then the paths a question can take, all decided in Go before the model runs |
| [on-device-ai/context-and-tools.md](on-device-ai/context-and-tools.md) | the JSON context the model reads and the four read-only tools |
| [on-device-ai/chat-memory.md](on-device-ai/chat-memory.md) | the `/ask` chat's short-term memory: what is kept, for how long, and its limits |
| [on-device-ai/improvement-plan.md](on-device-ai/improvement-plan.md) | where the design stands against common practice, and the improvement plan in three phases |
| [on-device-ai/hybrid-router.md](on-device-ai/hybrid-router.md) | proposed: the three-tier router (rules, on-device sentence embeddings, a model label), why, what it improves and its shortcomings |

## Where state lives

Everything macdoc keeps is in one private folder, `~/Library/Application Support/macdoc/`. Tables, lifetimes and how fresh each answer is: [storage.md](data-flow/storage.md).

| File | Written by | Holds |
|---|---|---|
| `state.db` | engine, planner, executor | scans and their nodes, unmeasured paths, plan records, quarantine records, vitals samples, cached dry runs, the software inventory |
| `plans/P-XXXX.json` | planner | each sealed plan, hashed; the hash is checked before it runs |
| `quarantine/Q-XXXX/` | executor | the crash-safe staging step of a folder removal, purged right away |
| `audit.jsonl` | executor | every change, one record per line, `fsync` per record |
| `config.json` | `macdoc config`, the dashboard's `/mcp` | timings, protected folders, hidden recipes, MCP cleanup (`mcp_write`) |

`macdoc schedule enable` also writes one file outside it, `~/Library/LaunchAgents/com.macdoc.scan.plist`. The chat memory of `/ask` is never written anywhere.

## The rules the code relies on

| Rule | Enforced by | Record |
|---|---|---|
| Only `internal/executor` changes anything | `scripts/imports.sh`, `tools/forbidcheck` | [0003](../decisions/0003-executor-is-the-only-mutator.md) |
| Plans and tools take suggestion IDs, never paths | planner input types, the MCP tool-list test | [0002](../decisions/0002-ids-not-paths.md) |
| Only a person at a real terminal approves a removal | the `RealTTY` check, per-item confirmations | [0001](../decisions/0001-terminal-only-approval.md), [0013](../decisions/0013-reclaim-cleans-on-enter.md), [0018](../decisions/0018-reclaim-lists-and-asks.md) |
| Every action comes from a recipe with an exact allow-list | the recipe lint at load | [0007](../decisions/0007-discovered-software-is-advisory.md), [recipe catalog](../safety/recipe-catalog.md) |
| Re-check every item right before acting; never fix up a target | `executor` and `precond` | [safety model §4.3](../safety/safety-model.md) |
| Protected paths are never touched | `internal/safety`, at plan time and again before acting | [safety model §3](../safety/safety-model.md) |
| A number is measured, tool-reported, estimated or unknown; unknown is never 0 | `model.Bytes.Source` | [0005](../decisions/0005-size-by-allocated-blocks.md) |
| `ask` only reads and suggests; MCP does too unless the person turns MCP cleanup on, and then cleans only after the dialog | the import guard, tool-list tests, the executor's `mcp` origin check | [0015](../decisions/0015-no-refresh-plan-apply-mcp-plans.md), [0019](../decisions/0019-ask-uses-a-swift-helper.md), [0020](../decisions/0020-ask-tools.md), [0025](../decisions/0025-mcp-cleans-after-the-person-approves.md) |
| Names from the disk are untrusted | `internal/textsafe` on every output path | [threat model](../safety/threat-model.md) |

## Decisions that shape the whole design

| Topic | Decision |
|---|---|
| Default mode | Read-only. A read-only command never deletes anything |
| Removal | The owning tool's own command first, from an exact allow-list; otherwise a move into macdoc's quarantine, deleted right away ([0004](../decisions/0004-delete-right-after-the-quarantine-move.md)) |
| Targets | Never outside `$HOME` by path, except an app bundle directly in `/Applications` ([0011](../decisions/0011-app-bundles-and-support-folders.md)) and named system locations removed with an administrator prompt ([0014](../decisions/0014-reclaim-system-cleanup.md)) |
| Scanning | A full crawl of the Data volume at background priority, streaming, bounded memory |
| Commands | Bare `macdoc` plus five commands that each answer one question ([0012](../decisions/0012-five-commands.md)) |
| Claude | Diagnoses and suggests over MCP ([0015](../decisions/0015-no-refresh-plan-apply-mcp-plans.md)); cleans SAFE and CAUTION items only with MCP cleanup on and the person's approval in a dialog ([0025](../decisions/0025-mcp-cleans-after-the-person-approves.md)) |
| On-device AI | `ask` uses Apple's on-device model through a Swift helper; nothing leaves the Mac ([0019](../decisions/0019-ask-uses-a-swift-helper.md)) |
| Language | Go, one binary; cgo only for the optional purgeable-space shim; Swift only for the helper |
