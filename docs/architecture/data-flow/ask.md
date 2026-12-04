# Data flow: `macdoc ask`

> Part of [macdoc architecture](../architecture.md).

`macdoc ask "<question>"` and the dashboard's `/ask` chat answer questions about this Mac's disk and memory in plain English. The answer comes from Apple's on-device model (FoundationModels) through a small Swift helper, `macdoc-ask`. Nothing leaves the Mac, nothing is changed, and every suggestion ID in an answer is checked against macdoc's own list.

The design of each part is in the [on-device AI architecture](../on-device-ai/on-device-ai.md); this page follows one message from start to finish.

Code: `internal/cli/ask.go`, `refresh.go`, `inquiry.go` and `mascot.go` (the dashboard page); `internal/ask`; `helper/ask/main.swift`.

## End to end

Routing comes first ([ADR 0024](../../decisions/0024-ask-routes-first-and-small-talk.md)): only a disk question reads macdoc's data.

```mermaid
sequenceDiagram
    actor P as Person
    participant CLI as macdoc
    participant Ask as internal/ask
    participant H as Helper + model
    P->>CLI: message
    CLI->>Ask: Triage (words only)
    alt small talk
        Ask->>H: chat: the message only
        H-->>P: Dr. Mac's reply
    else disk question
        CLI->>CLI: model available? scan under 12 h?
        CLI->>Ask: question + suggestions + disk
        Ask->>H: question + context
        H->>Ask: read-only tool calls
        H-->>Ask: answer + IDs
        Ask-->>P: checked answer
    end
```

An off-topic message, or "the third one" when there were two, gets its fixed reply straight from `Triage`, with no model and nothing read.

## What the person sees

Each step shows as it happens (`ask.Step`), in the chat and, at a terminal, on stderr for `macdoc ask`:

| Message | Steps |
|---|---|
| small talk | "Scrubbing in…" while Dr. Mac replies; the line disappears when the reply comes (a transient step) |
| disk question | the scan, when the stored one is over 12 hours old (esc skips it in the chat), "Finding cleanup suggestions", "Checking the disk", each lookup macdoc or the model makes ("Checking memory use", "Reading about O-abc234"…), "Asking the on-device model" |
| fixed reply | none: it is instant |

A step names what is done, never a path. In the dashboard chat, your question sits on the right in a white-bordered bubble under `ʕ•ᴥ•ʔ you`; the steps and then Dr. Mac's answer in a violet bubble are on the left, under `◎(•‿•) Dr. Mac  on-device`, whose face follows the steps; the suggestions it points to are listed below the bubble.

## The design behind each step

| Step | Doc |
|---|---|
| triage, follow-ups and routing (small talk, refuse, off-topic, prelookup, cleanup, model-tools) | [routing.md](../on-device-ai/routing.md) |
| availability, the helper, its two modes and its protocol | [on-device-model.md](../on-device-ai/on-device-model.md) |
| the context and the four read-only tools | [context-and-tools.md](../on-device-ai/context-and-tools.md) |
| the chat's memory | [chat-memory.md](../on-device-ai/chat-memory.md) |
| validation and trust | [on-device-ai.md](../on-device-ai/on-device-ai.md#validation-and-trust) |
| what it can't do yet | [on-device-ai.md](../on-device-ai/on-device-ai.md#limitations) |

## Exit codes and outputs

| Code | Meaning |
|---|---|
| 0 | answered (possibly with a scan warning), including small talk and fixed replies |
| 3 | the on-device model is unavailable for a disk question (Apple Intelligence off, unsupported Mac, helper missing) |
| other | an error, for example no scan at all and the scan failed |

`--json` returns the `ask` envelope (`schema/ask.json`): `question`, `answer`, `available`, `reason`, `suggestions`, `dropped_ids` (IDs the model named that don't exist), `tools_used`, `scan_age`, `rescanned` and `scan_warning`. For small talk, `suggestions` and `tools_used` are empty and `scan_age` is blank.
