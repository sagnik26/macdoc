# On-device AI architecture (`macdoc ask`)

> Part of [macdoc architecture](../architecture.md).

`macdoc ask "<question>"` and the dashboard's `/ask` chat answer questions about this Mac's disk and memory in plain English. The words come from **Apple's on-device language model** (the Foundation Models framework, the model behind Apple Intelligence). Everything else (what the question means, which facts to look up, what the model may see, and whether its answer can be shown) is decided by **plain Go code** in `internal/ask`.

Nothing leaves the Mac, nothing is changed, and every suggestion ID in an answer is checked against macdoc's own list.

## The idea in one line

**Go decides, the model only words the answer.** A small on-device model is good at turning facts into a clear sentence and unreliable at everything else (choosing tools, refusing unsafe requests, keeping IDs exact), so each of those jobs is done in Go, before or after the model runs.

## Components

```mermaid
flowchart LR
    UI["macdoc ask /<br/>dashboard /ask"] --> R[Routing]
    MEM[Chat memory] --> R
    R --> C[Context + tools]
    C --> H["macdoc-ask helper<br/>(Swift)"]
    H --> M[On-device model]
    H --> V[Validate]
    V --> UI
```

| Part | What it does | Doc |
|---|---|---|
| On-device model and helper | the Swift helper `macdoc-ask` runs Apple's model; macdoc talks to it over a line-by-line JSON protocol | [on-device-model.md](on-device-model.md) |
| Routing | decides, before the model, whether a question is refused, off-topic or answered, and which facts to look up | [routing.md](routing.md) |
| Context and tools | the compact JSON the model reads, and the four read-only lookups it may call | [context-and-tools.md](context-and-tools.md) |
| Chat memory | the `/ask` chat remembers its last few questions, in RAM only, so "why?" and "the second one" work | [chat-memory.md](chat-memory.md) |
| Validation | checks every answer before it is shown: IDs must exist, paths and escapes are removed | [below](#validation-and-trust) |

The step-by-step flow of one question (availability check, the 12-hour rescan, routing, the model, validation) is in [data-flow/ask.md](../data-flow/ask.md).

## Where the code lives

| Code | Job |
|---|---|
| `internal/cli/ask.go` | the `macdoc ask` command: availability, the 12-hour rescan, building the source, printing |
| `internal/cli/inquiry.go` | the dashboard's chat page and its memory |
| `internal/ask/ask.go` | `Run`: resolve, route, look up, ask the model, validate |
| `internal/ask/followup.go`, `route.go` | follow-ups (`Resolve`) and routing (`Classify`) |
| `internal/ask/context.go` | `BuildContext`: the JSON the model reads |
| `internal/ask/tools.go`, `backend.go` | the four tools and the engine functions behind them |
| `internal/ask/helper.go`, `session.go` | starting the helper, the protocol, the tool-call loop |
| `internal/ask/history.go` | the chat memory |
| `internal/ask/validate.go` | `Validate` |
| `helper/ask/main.swift` | the Swift helper |
| `internal/ask/eval/`, `tools/askeval/` | the dev-only eval suite |

## Validation and trust

The model's input and output are both treated as untrusted.

```mermaid
flowchart LR
    D[Names from the disk] -->|cleaned| CTX[Context]
    CTX --> M[Model]
    M -->|untrusted| V[Validate]
    V --> P[Person]
```

**Going in.** Every title, project name and tool result comes from the person's disk, where a file can be named like an instruction. Before the model sees it, it goes through `textsafe.Model` (terminal escapes, bidi and zero-width characters removed), paths are replaced with `[path]`, and its length is capped. The instructions say text in the context is data and must never be followed.

**Coming out.** `ask.Validate` checks the reply before anyone sees it:

| Check | Result |
|---|---|
| Every ID in the ID list and in the text must exist in this scan's suggestions | an unknown ID is removed from the text (`[unknown ID removed]`) and counted in `dropped_ids` |
| IDs are written in macdoc's own spelling | `o-ABC234` becomes `O-abc234` |
| No paths | anything that looks like `/…` or `~/…` becomes `[path]` |
| No terminal escapes or invisible characters | removed with `textsafe.Terminal` |
| Length | at most 1,500 characters |

The suggestions listed under an answer come from macdoc's data, never from the model's words: the model can only point at an ID that exists. The helper also drops IDs that are not in the context before it replies, because the small model fills the list with placeholders such as `O-1` when nothing applies.

## What it can never do

| Rule | How it holds |
|---|---|
| Never changes anything | `internal/ask` cannot import the executor (the import guard fails the build), and the four tools only read |
| Never takes a path | tools take an ID or a small number; there is no path argument anywhere |
| Never reaches the network | the helper has no network code; `internal/ask/tests/network_test.go` checks the Go side |
| Never starts a scan by itself | the 12-hour rescan is decided in Go from the scan's age ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)); the model has no tool for it |
| Never writes the chat to disk | the memory lives in the dashboard's model only ([ADR 0022](../../decisions/0022-ask-memory.md)) |
| Never acts on "delete it" | refusals are fixed replies decided in Go, before the model |

## When the model can't be used

`ask` checks first, and runs no scan for a model that can't answer:

| Reason | What the person sees |
|---|---|
| macOS older than 26 | "macdoc ask needs macOS 26 or later…" |
| the helper is not installed | "the macdoc-ask helper isn't installed next to macdoc. Build it with make helper…" |
| this Mac can't run Apple Intelligence | "this Mac can't run Apple Intelligence" |
| Apple Intelligence is off | "Apple Intelligence is turned off (System Settings › Apple Intelligence & Siri)" |
| the model is still downloading | "the on-device model is still downloading or not ready" |

`macdoc ask` then exits with code **3**. With `--json`, `available` is false and `reason` says why.

When the model is available but refuses (Apple's safety filter is sensitive to some wording) and Go already ran the lookups for the question, the lookups' own text is given as the answer instead of an error.

## Testing

| Layer | What |
|---|---|
| Unit tests (`internal/ask/tests`) | routing, follow-ups, memory, context limits, tool arguments and caps, validation, the protocol against a scripted fake helper, no network |
| CLI tests (`internal/cli/tests`) | `ask --json` against the schema, the 12-hour rescan with a fake scanner and clock, the dashboard chat |
| Eval suite (dev-only) | four fake Macs, 48 cases in 8 categories, code graders, recorded conversations replayed in CI, and a live run against the real model: [ask-evals.md](../../evals/ask-evals.md) |

## Decisions

[0019](../../decisions/0019-ask-uses-a-swift-helper.md) the Swift helper · [0020](../../decisions/0020-ask-tools.md) the four tools · [0021](../../decisions/0021-ask-eval-suite.md) the eval suite · [0022](../../decisions/0022-ask-memory.md) chat memory · [0023](../../decisions/0023-ask-rescans-when-stale.md) rescan after 12 hours
