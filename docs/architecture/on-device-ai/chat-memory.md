# Chat memory: how `/ask` remembers a conversation

> Part of the [on-device AI architecture](on-device-ai.md).

The dashboard's `/ask` chat remembers its last few answered questions, so a follow-up such as "why?", "is it safe?" or "what about the second one?" means something. It is **short-term memory in RAM only**: no file, no database, no embedding model and no vector store. Record: [ADR 0022](../../decisions/0022-ask-memory.md).

Code: `internal/ask/history.go`, `internal/ask/followup.go`, `internal/cli/inquiry.go`.

## Why it is this simple

The on-device model has no memory of its own: every question is a new session. Three short turns fit easily in the context, so there is nothing to search and nothing to store. A retrieval system (embeddings, a vector store) would add a model, a store and a privacy question to solve a problem that a few hundred bytes already solve.

| Decision | Choice |
|---|---|
| Where | the dashboard's `/ask` chat only; the one-shot `macdoc ask` is a new process each time |
| Storage | RAM only, never written to disk |
| How much | the last **3** answered questions kept; the last **2** shown to the model |
| Forgotten when | the dashboard quits, a new scan loads, or a turn is older than 12 hours |
| Visible | not at all: no indicator, no command (owner decision) |

## What one turn holds

| Field | Content | Limit |
|---|---|---|
| `Question` | the person's question, cleaned | 500 characters |
| `IDs` | the suggestion IDs the validated answer pointed to, in order | 5 |
| `Gist` | the start of the validated answer | 200 characters |
| `At` | when it was answered | used for the 12-hour expiry |
| `ScanID` | the scan the answer used | a turn from another scan is dropped |

A turn is made from the **validated** result, so it holds no invented ID and no path. About 1 KB in all.

**Not remembered:** small talk (Dr. Mac's reply to "hi" or "thanks"), a refusal, an off-topic reply, a "there is no third one" reply, an empty answer, or a failed one. None of those can steer the next question.

## Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Empty: /ask opens
    Empty --> Remembering: an answer
    Remembering --> Remembering: next answer (oldest of 3 dropped)
    Remembering --> Empty: new scan loads
    Remembering --> Empty: dashboard quits
```

Before every question, `History.Fresh` also drops any turn older than 12 hours (`engine.ScanTTL`) or from a different scan than the one this answer uses. This covers a scan run in another terminal and the rescan `ask` does after 12 hours ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)): suggestion IDs belong to one scan, so an old ID could point at nothing or at the wrong item.

`History` is an immutable slice: `Add`, `Fresh` and `Remember` return a new value and never change the old one, so copies of the dashboard's model are safe.

## How a follow-up uses it

```mermaid
flowchart LR
    Q[Question] --> R[Resolve]
    H[History] --> R
    R --> C[Classify]
    H --> X[Context:<br/>earlier_in_this_chat]
    C --> X
    X --> M[Model]
```

Memory is used in two places, and only one of them reaches the model:

1. **Routing (plain Go).** `Resolve` reads the earlier questions and IDs to decide what this question is. It never reads the model's earlier answer text.
2. **Context.** The model sees the last 2 turns as background, to understand what "it" refers to.

### Resolving a follow-up

`Resolve` runs before routing, in this order:

| Question | What happens |
|---|---|
| any, with no history | unchanged |
| "delete it", "clean those", "remove the first one" | **refused**. History can never turn a request to act into an answer |
| "the first / second / third / last one" (also "1st", "2nd", "3rd") | replaced by that ID from the last answer's list: "what about the second one?" becomes "what about O-simios?" |
| … when the last answer named fewer | a fixed reply ("My last answer named only 2 suggestion(s)…"); the model isn't asked |
| a short question (8 words or fewer) that starts with *and, also, why, so, then, what, how, more, else* or has *it, that, this, those, them, these*, **and** can't stand alone | routed on the earlier question followed by this one: "why?" after "why is my Mac full" is routed as "why is my Mac full why?" |
| anything else | unchanged; a question with its own topic is never merged |

### What the model sees

```json
"earlier_in_this_chat": [
  {"question": "why is my Mac full", "answer": "Most of it is Xcode DerivedData (O-deriv7)…", "ids": ["O-deriv7", "O-simios"]}
]
```

| Rule | Value |
|---|---|
| Turns | the last 2, newest kept first |
| Size | each turn cut again (question 100, answer 140 characters); the whole block at most 700 bytes |
| Cleaning | escapes and invisible characters removed, paths replaced with `[path]` |
| Absent | when there is no history, so a first question is sent exactly as before |
| Instruction | added only when the block is present: use it only to understand "it" or "that"; take every fact from the rest of the context |

## Safety

| Risk | How it is handled |
|---|---|
| A wrong earlier answer is copied | the model is told to take no facts from it, routing never reads it, and it is cut to 140 characters |
| Prompt injection through a remembered answer | it is model output, cleaned like disk text, labelled as background and short |
| History turns a refusal into an answer | refusals are decided in Go before the model, and refused turns are never stored |
| Stale IDs | turns from another scan, or older than 12 hours, are dropped |
| Privacy | RAM only; gone when the dashboard quits; nothing is written or sent |
| Growth | hard caps: 3 turns, fixed field lengths, 700 bytes in the context |

## Limitations

| Limitation | Why |
|---|---|
| The one-shot `macdoc ask` has no memory | each run is a new process; remembering would need a file |
| Forgets on quit, on a new scan, and after 12 hours | RAM only; IDs belong to one scan; the data has expired |
| No memory across sessions or days | there is no long-term store, by design |
| Only the last 3 turns are kept, 2 shown, and only ~140 characters of each answer | the model's context is small and the suggestion list must not be crowded out |
| Follow-up detection is a word rule | "go on, I'd like the full story" has no marker and is a new question; a follow-up over 8 words is too |
| English markers only | the same as routing |
| "it" means the earlier topic, not one item | to point at one suggestion, say "the second one" or its ID |
| Ordinals refer to the last answer's list only | older lists are not searched |
| Memory doesn't make the model more accurate | it only tells it what "it" refers to |

None of these loosens a safety rule: `ask` still only advises, still checks every ID, still scrubs paths, and still refuses "delete it".

## Tests

`internal/ask/tests/history_test.go` and `followup_test.go` (the 3-turn limit, cut-offs, fixed replies not remembered, every `Resolve` case, the context block's size and absence, expiry by age and by scan), `internal/cli/tests/inquiry_test.go` (the dashboard passes history and forgets it on a new scan), and the 7 `follow-up` eval cases, each with a hand-written history ([ask-evals.md](../../evals/ask-evals.md)).
