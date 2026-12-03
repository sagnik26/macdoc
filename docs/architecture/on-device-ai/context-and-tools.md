# Context and tools: what the model can see and ask for

> Part of the [on-device AI architecture](on-device-ai.md).

The model knows nothing about the Mac except what macdoc gives it: one compact JSON **context**, and, on some questions, up to four **read-only tools** it may call. Both are built from macdoc's own data, and both hold no paths.

Code: `internal/ask/context.go` (`BuildContext`), `internal/ask/tools.go`, `internal/ask/backend.go`. Record: [ADR 0020](../../decisions/0020-ask-tools.md).

## The context

```mermaid
flowchart LR
    O[Suggestions] --> B[BuildContext]
    D[Free space] --> B
    L[Lookups Go ran] --> B
    H[Chat memory] --> B
    B --> J[Context JSON]
```

| Key | Holds | When |
|---|---|---|
| `scan_age` | how old the scan is ("3h ago") | always |
| `disk` | total, free and purgeable space | when the disk was read |
| `largest_suggestion` | title, ID and size of the biggest suggestion | space and cleanup questions only |
| `reclaimable_by_risk` | known bytes per tier (SAFE, CAUTION, RISKY, ADVISE) | always |
| `reclaimable_by_category` | known bytes per category | always |
| `lookups` | the cleaned results of lookups Go ran, by tool name | prelookup questions |
| `suggestions` | up to 25, largest known size first: ID, title, size and its source, risk, idle days, what removing costs, toolchain | always, except when lookups answer a non-space question |
| `earlier_in_this_chat` | the last 2 chat turns ([chat-memory.md](chat-memory.md)) | only when the chat has history |
| `note` | "Sizes are decimal. 'unknown' means macdoc could not measure it, not zero. Only the listed IDs exist." | always |

Rules that keep it small and safe:

- **No paths.** A suggestion is named by its title and ID, never its folder.
- **Unknown is "unknown", never 0.**
- **Titles are cleaned** with `textsafe.Model`, paths in them become `[path]`, and each is capped at 80 characters.
- **Only what `macdoc reclaim` shows.** Installed apps (left to `retire`) are not in the list.

A short example:

```json
{
  "scan_age": "2h ago",
  "disk": {"total": "494.4 GB", "free": "75.5 GB"},
  "largest_suggestion": "Xcode DerivedData (O-deriv7), 14.2 GB",
  "reclaimable_by_risk": {"SAFE": "21.0 GB", "CAUTION": "6.1 GB"},
  "suggestions": [
    {"id": "O-deriv7", "title": "Xcode DerivedData", "size": "14.2 GB (measured)", "risk": "SAFE", "idle_days": 64, "if_removed": "rebuild"}
  ],
  "note": "Sizes are decimal. 'unknown' means macdoc could not measure it, not zero. Only the listed IDs exist."
}
```

## The four tools

| Tool | Argument | Returns | Backed by |
|---|---|---|---|
| `explain_opportunity` | `id` (a suggestion ID) | what it is, why it was raised (and why its tier was raised), size and source, idle days, how to get it back | `engine.Opportunities`, `engine.RaisedFrom` |
| `list_projects` | `idle_days` (0–365, optional) | project names, idle days, build-folder size, git state | `engine.Projects` |
| `vitals_memory` | none | a verdict, the biggest memory users, swap now and over 7 days | `engine.Slow` |
| `growth_history` | `days` (1–365, default 30) | what grew between scans, by area and folder | `engine.Trend` |

This is the whole list. A tool that changes anything, takes a path or runs a command must never be added (ADR 0020, `AGENTS.md`). There is no tool to scan.

## How a tool call is handled

```mermaid
sequenceDiagram
    participant M as Model (in the helper)
    participant G as Go (internal/ask)
    participant E as Engine
    M->>G: tool_call: name, args
    G->>G: known tool? args valid? under 4 calls?
    G->>E: read-only lookup (20 s max)
    E-->>G: plain text
    G->>G: clean, cap at 2,000 chars
    G-->>M: tool_result
```

| Check | What happens |
|---|---|
| unknown tool name | an error result: "there is no tool named …"; the model carries on |
| an argument that isn't an ID | an error result; nothing runs |
| an ID not in this scan | "there is no suggestion with that ID in the latest scan" |
| numbers out of range | clamped (`idle_days` 0–365, `days` 1–365) |
| more than 4 calls | "no more lookups are available"; the model must answer |
| a lookup that finds nothing | a normal result starting "Nothing to report:" (no scan, no projects, not enough history) |
| the result | cleaned like any disk text, paths replaced, capped at 2,000 characters |

The same tools serve two callers: Go runs them itself on the prelookup path ([routing.md](routing.md)), and the model calls them on the model-tools path. Either way the result goes through the same cleaning.

## Why tools are offered so rarely

The small model calls tools when it shouldn't and skips them when it should. So:

- on **prelookup** questions Go has already run the lookups, and the model gets **no** tools;
- on **cleanup** questions the context already holds what's needed, and the model gets **no** tools;
- only on the remaining **model-tools** questions are tools offered, and `explain_opportunity` only when the question asks to explain something.
