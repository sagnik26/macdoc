# Data flow: `macdoc ask`

> Part of [macdoc architecture](../architecture.md).

`macdoc ask "<question>"` and the dashboard's `/ask` chat answer questions about this Mac's disk and memory in plain English. The answer comes from Apple's on-device model (FoundationModels) through a small Swift helper, `macdoc-ask`. Nothing leaves the Mac, nothing is changed, and every suggestion ID in an answer is checked against macdoc's own list.

The design of each part is in the [on-device AI architecture](../on-device-ai/on-device-ai.md); this page follows one question from start to finish.

Code: `internal/cli/ask.go`, `refresh.go`, `inquiry.go` (the dashboard page); `internal/ask`; `helper/ask/main.swift`.

## End to end

```mermaid
sequenceDiagram
    actor P as Person
    participant CLI as macdoc
    participant Ask as internal/ask
    participant H as Helper + model
    P->>CLI: question
    CLI->>CLI: model available? scan under 12 h?
    CLI->>Ask: question + suggestions
    Ask->>H: question + context
    H->>Ask: read-only tool calls
    H-->>Ask: answer + IDs
    Ask-->>P: checked answer
```

## The design behind each step

| Step | Doc |
|---|---|
| availability, the helper and its protocol | [on-device-model.md](../on-device-ai/on-device-model.md) |
| follow-ups and routing (refuse, off-topic, prelookup, cleanup, model-tools) | [routing.md](../on-device-ai/routing.md) |
| the context and the four read-only tools | [context-and-tools.md](../on-device-ai/context-and-tools.md) |
| the chat's memory | [chat-memory.md](../on-device-ai/chat-memory.md) |
| validation and trust | [ai.md](../on-device-ai/on-device-ai.md#validation-and-trust) |

## Exit codes and outputs

| Code | Meaning |
|---|---|
| 0 | answered (possibly with a scan warning) |
| 3 | the on-device model is unavailable (Apple Intelligence off, unsupported Mac, helper missing) |
| other | an error, for example no scan at all and the scan failed |

`--json` returns the `ask` envelope (`schema/ask.json`): `question`, `answer`, `available`, `reason`, `suggestions`, `dropped_ids` (IDs the model named that don't exist), `tools_used`, `scan_age`, `rescanned` and `scan_warning`.
