# Data flow: the dashboard

Bare `macdoc` in an interactive terminal opens the dashboard, a full-screen Bubble Tea v2 program. Piped, with `--json` or `--quiet`, or with `TERM=dumb`, it prints the overview summary instead. The dashboard only calls the engine, `ask` and (for a confirmed removal) the executor; it holds no data of its own beyond the current screen.

Code: `internal/cli/dashboard.go` (the model, keys, pages), `intro.go` (welcome), `inquiry.go` (`/ask`), `reclaimpick.go`, `removal.go`, `planning.go`, `software.go` and `retire.go`, `status.go` and `live.go` (`/vitals`), `explore.go` and `tree.go`. Look and feel: [design system](../../product/design-system.md), [CLI UX](../../product/cli-ux.md).

## Pages

```mermaid
stateDiagram-v2
    [*] --> Welcome: macdoc (terminal)
    Welcome --> Loading: pick an action or type /command
    Loading --> ScanView: LoadedMsg (overview + suggestions)

    state ScanView {
        [*] --> Overview
        Overview --> Suggestions: tab
        Suggestions --> Projects: tab
        Projects --> Space: tab
        Space --> Overview: tab
    }

    ScanView --> Reclaim: /reclaim (fresh scan first)
    ScanView --> Retire: /retire
    ScanView --> Explore: /explore
    ScanView --> Vitals: /vitals
    ScanView --> Ask: /ask [question]
    Welcome --> Ask: /ask [question]

    Suggestions --> Confirm: enter on ticked items
    Reclaim --> Confirm: enter on ticked items
    Retire --> Confirm: enter on a program
    Confirm --> Removing: enter (+ typed ID for RISKY)
    Confirm --> ScanView: esc
    Removing --> ScanView: removedMsg (esc stops between items)

    Reclaim --> ScanView: esc
    Retire --> ScanView: esc
    Explore --> ScanView: esc
    Vitals --> ScanView: esc
    Ask --> ScanView: esc
```

The welcome screen runs nothing until the person picks an action; it only reads the newest scan's date from the store.

## How work runs without blocking the keys

Every slow step runs as a `tea.Cmd` in the background and comes back as a message. The model updates only when a message arrives, so the keys never wait.

```mermaid
sequenceDiagram
    autonumber
    actor P as Person
    participant M as TuiModel (Update / View)
    participant C as tea.Cmd (goroutine)
    participant E as engine / ask / executor

    P->>M: key or /command
    M->>C: start work (with a context to cancel)
    C->>E: Overview / Scan / Software / Status / ask / Apply
    E-->>C: progress callbacks
    C-->>M: progress messages (scan files, probes, items)
    M-->>P: redraw
    E-->>C: result
    C-->>M: LoadedMsg / SoftwareMsg / StatusMsg / AskMsg / removedMsg
    M-->>P: redraw with the result
    P->>M: esc
    M->>C: cancel (a scan, an ask rescan, a removal between items)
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

The confirmation box is the person's approval. It seals a plan from the ticked suggestion IDs and hands it to the executor only after Enter (and, for each RISKY item, its ID typed). The dashboard never removes anything without that box ([ADR 0018](../../adr/0018-reclaim-lists-and-asks.md)). The full path is in [reclaim](reclaim.md); Retire's variant is in [retire](retire.md).

## What the dashboard keeps

| State | Where | Lifetime |
|---|---|---|
| current page, cursor, ticks | the model | until the page changes |
| scan view data | the model, from `LoadedMsg` | until a rescan |
| `/ask` chat and its 3-turn memory | the model (`askState`) | until a new scan loads or the dashboard quits; never on disk |
| everything else | `state.db` and the state folder | see [storage](storage.md) |
