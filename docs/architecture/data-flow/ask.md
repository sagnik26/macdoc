# Data flow: `macdoc ask`

`macdoc ask "<question>"` and the dashboard's `/ask` chat answer questions about this Mac's disk and memory in plain English. The answer comes from Apple's on-device model (FoundationModels) through a small Swift helper, `macdoc-ask`. Nothing leaves the Mac, nothing is changed, and every suggestion ID in an answer is checked against macdoc's own list.

Records: [0019](../../adr/0019-ask-uses-a-swift-helper.md) (the helper), [0020](../../adr/0020-ask-tools.md) (the four tools), [0021](../../adr/0021-ask-eval-suite.md) (evals), [0022](../../adr/0022-ask-memory.md) (chat memory), [0023](../../adr/0023-ask-rescans-when-stale.md) (12-hour rescan). Chat memory in detail: [ask-memory](../ask-memory.md). Testing: [ask evals](../../development/ask-evals.md).

Code: `internal/cli/ask.go`, `refresh.go`, `inquiry.go` (the dashboard page); `internal/ask`; `helper/ask/main.swift`.

## End to end

```mermaid
sequenceDiagram
    autonumber
    actor P as Person
    participant CLI as cli (ask / chat page)
    participant Eng as engine
    participant Ask as ask.Run
    participant H as macdoc-ask (Swift)
    participant M as On-device model

    P->>CLI: question
    CLI->>H: check (available? protocol?)
    alt model unavailable
        CLI-->>P: reason, exit code 3 (no scan is run)
    end
    CLI->>Eng: LastScanAge
    opt no scan, or older than 12 h
        CLI-->>P: "scanning your Mac first…" + progress
        CLI->>Eng: Scan
        Note over CLI,Eng: on failure: answer from the old scan,<br/>with a visible warning
    end
    CLI->>Eng: Opportunities, Doctor (free space)
    CLI->>Ask: Run(question, source, history)
    Ask->>Ask: Fresh(history): drop turns > 12 h or from another scan
    Ask->>Ask: Resolve follow-up, then Classify (route)
    alt refuse / off-topic / no such item
        Ask-->>CLI: fixed reply, model never asked
    else prelookup / cleanup / model-tools
        Ask->>Ask: BuildContext (+ lookups Go ran itself)
        Ask->>H: {"type":"ask", question, context, tools}
        H->>M: LanguageModelSession.respond
        loop at most 4 tool calls
            M->>H: tool call
            H->>Ask: {"type":"tool_call", name, args}
            Ask->>Eng: read-only lookup (args checked)
            Ask->>H: {"type":"tool_result", cleaned text}
            H->>M: result
        end
        M-->>H: answer + suggestion IDs
        H-->>Ask: {"type":"answer", ...}
        Ask->>Ask: Validate: drop IDs not in the list,<br/>scrub paths and escapes
    end
    Ask-->>CLI: Result (answer, suggestions, tools used,<br/>rescanned, scan warning)
    CLI-->>P: answer + "Nothing has been changed"
```

## Routing: five paths

Go decides the path from the question before the model sees it. The model never chooses whether a question is answered.

```mermaid
flowchart TB
    Q[Question + chat history] --> R[Resolve<br/>'the second one' → an ID,<br/>'why?' → the earlier question]
    R --> X{Asks to delete,<br/>clean or change?}
    X -->|yes| REF[refuse: fixed reply]
    X -->|no| T{About this Mac's<br/>disk, memory or suggestions?}
    T -->|no| OFF[off-topic: fixed reply]
    T -->|yes| K{Kind of question}
    K -->|"a known lookup<br/>(memory, projects, one ID)"| PRE["prelookup: Go runs the lookup,<br/>model only words the answer"]
    K -->|"why is it full,<br/>what can I clean, optimize"| CLN["cleanup: summary + largest item,<br/>no tools"]
    K -->|anything else on topic| TOOLS["model-tools: the model may<br/>call the 4 read-only tools"]
```

## What the model can see and call

| Input | Content |
|---|---|
| Context (JSON) | free space, totals per tier, the suggestions (ID, title, size, tier), the largest suggestion for space questions, the last 2 chat turns (`earlier_in_this_chat`, capped at 700 bytes) |
| `explain_opportunity(id)` | one suggestion: why it was raised, size and source, idle days, how to get it back |
| `list_projects(idle_days)` | project names, idle days, build-folder size, git state |
| `vitals_memory()` | memory verdict, top groups by size, swap now and over 7 days |
| `growth_history(days)` | the areas and folder names that grew |

Every tool is read-only, takes no path and runs no command. Arguments are checked in Go (an ID must exist in this scan; numbers are clamped), results are cleaned (`textsafe.Model`, paths scrubbed, length-capped), and calls are capped in Go and in the helper. The model has no tool that scans or changes anything.

## Trust boundaries

```mermaid
flowchart LR
    subgraph Untrusted
        N[Names from the disk]
        MO[Model output]
    end
    subgraph Go["internal/ask (trusted)"]
        C[BuildContext + tool results<br/>textsafe.Model, scrubPaths]
        V[Validate<br/>IDs must exist, paths scrubbed]
    end
    N --> C --> H[helper / model]
    H --> MO --> V --> Out[Shown to the person]
```

- A file named like an instruction is data: the context marks it so, and the eval suite plants such names in every fixture.
- The model's reply is untrusted too: an ID it invented is dropped, a path is replaced, terminal escapes are removed.
- The chat memory is RAM only and is cleared when the dashboard quits or a new scan loads.

## Exit codes and outputs

| Code | Meaning |
|---|---|
| 0 | answered (possibly with a scan warning) |
| 3 | the on-device model is unavailable (Apple Intelligence off, unsupported Mac, helper missing) |
| other | an error, for example no scan at all and the scan failed |

`--json` returns the `ask` envelope (`schema/ask.json`): `question`, `answer`, `available`, `reason`, `suggestions`, `dropped_ids` (IDs the model named that don't exist), `tools_used`, `scan_age`, `rescanned` and `scan_warning`.
