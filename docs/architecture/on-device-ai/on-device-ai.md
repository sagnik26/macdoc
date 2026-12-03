# On-device AI architecture (`macdoc ask`)

> Part of [macdoc architecture](../architecture.md).

`macdoc ask "<question>"` and the dashboard's `/ask` chat answer questions about this Mac's disk and memory in plain English. The words come from **Apple's on-device language model** (the Foundation Models framework, the model behind Apple Intelligence). Everything else (what the question means, which facts to look up, what the model may see, and whether its answer can be shown) is decided by **plain Go code** in `internal/ask`.

Nothing leaves the Mac, nothing is changed, and every suggestion ID in an answer is checked against macdoc's own list.

## The idea in one line

**Go decides, the model only words the answer.** A small on-device model is good at turning facts into a clear sentence and unreliable at everything else (choosing tools, refusing unsafe requests, keeping IDs exact), so each of those jobs is done in Go, before or after the model runs. Go also decides **first**, before reading anything, whether a message needs macdoc's data at all: small talk and off-topic messages never wait for a scan.

## Components

```mermaid
flowchart LR
    UI["macdoc ask /<br/>dashboard /ask"] --> T[Triage]
    T -->|small talk| CH[Chat mode]
    T -->|disk question| R[Routing]
    MEM[Chat memory] --> R
    R --> C[Context + tools]
    C --> H["macdoc-ask helper<br/>(Swift)"]
    CH --> H
    H --> M[On-device model]
    H --> V[Validate]
    V --> UI
```

| Part | What it does | Doc |
|---|---|---|
| On-device model and helper | the Swift helper `macdoc-ask` runs Apple's model in two modes, `answer` (disk questions) and `chat` (small talk); macdoc talks to it over a line-by-line JSON protocol | [on-device-model.md](on-device-model.md) |
| Triage and routing | decides first, from the words alone, whether a message is small talk, a fixed reply or a disk question; then, for a disk question, whether it is refused, off-topic or answered, and which facts to look up | [routing.md](routing.md) |
| Context and tools | the compact JSON the model reads, and the four read-only lookups it may call | [context-and-tools.md](context-and-tools.md) |
| Chat memory | the `/ask` chat remembers its last few questions, in RAM only, so "why?" and "the second one" work | [chat-memory.md](chat-memory.md) |
| Validation | checks every answer before it is shown: IDs must exist, paths and escapes are removed | [below](#validation-and-trust) |
| Live steps and the chat page | each step of an answer shows as it happens (`ask.Step`); the dashboard chat shows your question in a bubble on the right and Dr. Mac's answer in one on the left | [data-flow/ask.md](../data-flow/ask.md#what-the-person-sees), [design-system.md](../../product/design-system.md) |

The step-by-step flow of one question (triage, availability check, the 12-hour rescan, routing, the model, validation) is in [data-flow/ask.md](../data-flow/ask.md).

## Where the code lives

| Code | Job |
|---|---|
| `internal/cli/ask.go` | the `macdoc ask` command: triage first, then availability, the 12-hour rescan, building the source, printing |
| `internal/cli/inquiry.go`, `mascot.go` | the dashboard's chat page, its bubbles and memory; Dr. Mac's faces |
| `internal/ask/chat.go` | `Triage`, `Quick`, small talk and `Helper.Chat` |
| `internal/ask/steps.go` | `ask.Step`: the live steps of an answer |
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
| Never starts a scan by itself | the 12-hour rescan is decided in Go from the scan's age, and only for a disk question ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md), [ADR 0024](../../decisions/0024-ask-routes-first-and-small-talk.md)); the model has no tool for it |
| Never tells small talk anything about the Mac | the chat mode gets the message only: no context, no tools; its reply is validated like any answer |
| Never writes the chat to disk | the memory lives in the dashboard's model only ([ADR 0022](../../decisions/0022-ask-memory.md)) |
| Never acts on "delete it" | refusals are fixed replies decided in Go, before the model |

## When the model can't be used

For a disk question `ask` checks first, and runs no scan for a model that can't answer. (Small talk then gets the fixed Dr. Mac greeting, and an off-topic message its fixed reply, since neither needs the model to be answered.)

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
| Unit tests (`internal/ask/tests`) | triage and small talk, routing, follow-ups, memory, context limits, tool arguments and caps, validation, live steps, the protocol and the chat mode against a scripted fake helper, no network |
| CLI tests (`internal/cli/tests`) | `ask --json` against the schema, the 12-hour rescan with a fake scanner and clock, small talk and off-topic skipping the scan, the dashboard chat (steps, bubbles, Dr. Mac's moods) |
| Eval suite (dev-only) | four fake Macs, 56 cases in 9 categories (small talk included), code graders, recorded conversations replayed in CI, and a live run against the real model: [ask-evals.md](../../evals/ask-evals.md) |

## Limitations

What `ask` can't do today, and why:

| Limitation | What it means | Why |
|---|---|---|
| **Keyword routing** | `Triage` and `Classify` match words, not meaning. A message with no listed word ("my laptop feels heavy") or one mixing topics can take the wrong path; a misrouted disk question gets the off-topic reply | rules are instant, predictable and fully testable; a meaning-based router needs the model or an embedding, and its own evals |
| **English only** | another language, or an unusual typo, is usually called off-topic | the word lists are English |
| **Small talk is narrow** | only short greetings, thanks, acknowledgements, goodbyes and "who are you"; any other general question gets the fixed off-topic reply, not a chat | the small model answers general questions confidently and sometimes wrongly; macdoc keeps it to what it can do well |
| **A small model** | answers are short (about four sentences), can be clumsy, vary between runs, and Apple's safety filter sometimes refuses harmless wording | it is the model on the Mac; Go supplies the facts and checks every ID |
| **No streamed text** | the steps show live, but the answer appears whole | streaming text would need a new helper protocol, and an ID could show before `Validate` drops it |
| **Four lookups only** | the model sees the summary and the results of memory, projects, growth and one suggestion; nothing else on the disk | read-only, no paths, by design ([ADR 0020](../../decisions/0020-ask-tools.md)) |
| **Short memory** | the dashboard chat remembers its last three answered questions, in RAM; it forgets on quit, on a new scan and after 12 hours; `macdoc ask` and small talk are not remembered | [ADR 0022](../../decisions/0022-ask-memory.md) |
| **A rescan can take a minute** | the first disk question after 12 hours waits for a scan (esc skips it in the chat) | stale data gave wrong answers ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)) |
| **Needs Apple Intelligence** | macOS 26 or later, a supported Mac, Apple Intelligence on, the model downloaded, and the `macdoc-ask` helper installed | the only model it uses runs on the Mac |
| **Advice only** | `ask` can never clean; the person runs `macdoc reclaim` or uses the dashboard | [ADR 0019](../../decisions/0019-ask-uses-a-swift-helper.md), [ADR 0003](../../decisions/0003-executor-is-the-only-mutator.md) |

## Future improvements

In order. Each needs its own evals before it changes what a person sees.

1. **A hybrid router.** Rules keep deciding the clear cases instantly; a message the rules can't place is classified by the on-device model into a fixed set of labels (small talk, off-topic, disk question) with Apple's structured output, so it can only answer with a label. When it is unsure, the message is a disk question. *Fixes:* keyword misroutes, mixed messages, some non-English questions. *Cost:* about a second, only for those messages. *Check:* a router-accuracy score per category and a growing set of borderline messages in the evals.
2. **Questions about macdoc itself.** "What does reclaim do?" or "is quarantine safe?" answered in the chat mode from a short built-in help text, still with no data about the Mac.
3. **Streamed answer text.** A protocol 4 where the helper sends partial text; suggestion IDs stay hidden until `Validate` has checked them.
4. **Router accuracy in the eval report.** A route-accuracy line next to the pass rates, so a router change shows its effect on every category.
5. **Better follow-ups.** Resolve "it" and "that" against the last answer's suggestions for more phrasings, not only "the second one" and short "why?" questions.
6. **A rule-based answer for Macs without Apple Intelligence.** The `Answerer` seam already allows it: a plain summary built from the same facts.
7. **A reduce-motion setting** for Dr. Mac's animation.

## Decisions

[0019](../../decisions/0019-ask-uses-a-swift-helper.md) the Swift helper · [0020](../../decisions/0020-ask-tools.md) the four tools · [0021](../../decisions/0021-ask-eval-suite.md) the eval suite · [0022](../../decisions/0022-ask-memory.md) chat memory · [0023](../../decisions/0023-ask-rescans-when-stale.md) rescan after 12 hours · [0024](../../decisions/0024-ask-routes-first-and-small-talk.md) route first, small talk
