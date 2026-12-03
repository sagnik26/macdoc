# Data flow: the dashboard

> Part of [macdoc architecture](../architecture.md).

Bare `macdoc` in an interactive terminal opens the dashboard, a full-screen Bubble Tea v2 program. Piped, with `--json` or `--quiet`, or with `TERM=dumb`, it prints the overview summary instead. The dashboard only calls the engine, `ask` and (for a confirmed removal) the executor; it holds no data of its own beyond the current screen.

Code: `internal/cli/dashboard.go` (the model, keys, pages), `intro.go` (welcome), `inquiry.go` (`/ask`), `reclaimpick.go`, `removal.go`, `planning.go`, `software.go` and `retire.go`, `status.go` and `live.go` (`/vitals`), `explore.go` and `tree.go`. Look and feel: [design system](../../product/design-system.md), [CLI UX](../../product/cli-ux.md).

## Pages

```mermaid
stateDiagram-v2
    [*] --> Welcome
    Welcome --> ScanView: pick an action
    ScanView --> Page: /reclaim /retire /explore /vitals /ask
    Page --> ScanView: esc
    ScanView --> Confirm: enter on ticked items
    Page --> Confirm: enter
    Confirm --> Removing: enter
    Removing --> ScanView: done
```

The welcome screen runs nothing until the person picks an action; it only reads the newest scan's date from the store.

## How work runs without blocking the keys

Every slow step runs as a `tea.Cmd` in the background and comes back as a message. The model updates only when a message arrives, so the keys never wait.

```mermaid
sequenceDiagram
    actor P as Person
    participant M as Dashboard
    participant W as Background work
    P->>M: key or /command
    M->>W: start (can be canceled)
    W-->>M: progress messages
    W-->>M: result message
    M-->>P: redraw
```

| Message | From | Carries |
|---|---|---|
| `LoadedMsg` | `engine.Overview` + `engine.Opportunities` | the scan view's data |
| `SoftwareProgressMsg`, `SoftwareMsg` | `engine.Software` | the Retire list |
| `StatusProgressMsg`, `StatusMsg` | `engine.Status` (all probes in parallel) | the Vitals reading, refreshed on a tick |
| `SpanMsg` | `engine.Measure` | the "frees at least X, at most Y" range for one suggestion |
| `AskScanMsg`, `AskMsg` | `answerQuestion` | rescan progress, then the answer |
| `removeReadyMsg` | `planner` via `enginePlan` | the sealed plan for the confirmation box |
| `removedMsg` | `executor.Apply` | what each item did |

## Removing from the dashboard

The confirmation box is the person's approval. It seals a plan from the ticked suggestion IDs and hands it to the executor only after Enter (and, for each RISKY item, its ID typed). The dashboard never removes anything without that box ([ADR 0018](../../decisions/0018-reclaim-lists-and-asks.md)). The full path is in [reclaim](reclaim.md); Retire's variant is in [retire](retire.md).

## What the dashboard keeps

| State | Where | Lifetime |
|---|---|---|
| current page, cursor, ticks | the model | until the page changes |
| scan view data | the model, from `LoadedMsg` | until a rescan |
| `/ask` chat and its 3-turn memory | the model (`askState`) | until a new scan loads or the dashboard quits; never on disk |
| everything else | `state.db` and the state folder | see [storage](storage.md) |
