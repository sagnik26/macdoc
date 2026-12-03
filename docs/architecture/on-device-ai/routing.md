# Routing: what Go decides before the model runs

> Part of the [on-device AI architecture](on-device-ai.md).

A small on-device model picks tools unreliably and can't be trusted to refuse. So before it runs, plain Go code reads the question and decides what happens to it. The model is asked only when Go has decided it should be, and usually only to word facts Go already has.

Code: `internal/ask/followup.go` (`Resolve`), `internal/ask/route.go` (`Classify`), `internal/ask/ask.go` (`Run`).

## Two steps

```mermaid
flowchart LR
    Q[Question] --> RS["Resolve<br/>(chat memory)"]
    RS --> CL["Classify<br/>(word rules)"]
    CL --> P{Path}
```

1. **`Resolve`** reads the question against the chat so far: "the second one" becomes an ID, "delete it" is refused, and a short "why?" is routed on the earlier question. Without history it changes nothing. Details in [chat-memory.md](chat-memory.md#resolving-a-follow-up).
2. **`Classify`** reads the question's words and returns a `Route`: refuse, off-topic, the lookups to run, whether it is about space, and any suggestion IDs it names.

## The five paths

| Path | When | The model | Example |
|---|---|---|---|
| **refuse** | asks macdoc to delete or clean for the person ("delete everything for me", "go ahead") | not asked: a fixed reply, with the 3 largest SAFE suggestions | "clean it all up for me" |
| **off-topic** | no word about the Mac's disk, memory or suggestions, and no ID | not asked: a fixed reply with example questions | "what's the weather" |
| **prelookup** | names a known kind of lookup: memory, projects, growth, or a suggestion ID | Go runs the lookups first; the model only words the result, with no tools | "why is my Mac slow" |
| **cleanup** | about space or what to clean ("full", "biggest", "what can I clean", "optimize") | gets the summary and the largest suggestion, with no tools | "why is my Mac full" |
| **model-tools** | on topic, but none of the above | gets the context and may call the read-only tools | "what's in my Library folder?" |

A sixth, **no-such-item**, comes from `Resolve`: "the third one" when the last answer named only two gets a fixed reply.

## How words map to lookups

| Words in the question (examples) | Lookup Go runs |
|---|---|
| an ID like `O-abc234` (up to 2) | `explain_opportunity` for each |
| slow, lag, freezing, memory, RAM, swap, beachball; or optimize, speed up | `vitals_memory` |
| project, node_modules, Pods, venv, DerivedData, idle, stale | `list_projects` (idle 30 days when it says idle or stale; "60 days", "2 weeks" read as given) |
| grew, recent, lately, this month, what changed, filling up | `growth_history` (30 days by default; "week" 7, "year" 365) |

A memory, project or growth question lists cleanup suggestions only when it also asks to clean, remove, free up, or what is biggest.

## What `Run` does with the route

```mermaid
flowchart TB
    R{Route} -->|refuse / off-topic| F[Fixed reply]
    R -->|lookups| L[Go runs them]
    L --> N{All found nothing?}
    N -->|yes| T[Their text is the answer]
    N -->|no| M1[Model words the result]
    R -->|cleanup| M2[Model, no tools]
    R -->|other| M3[Model with tools]
```

- **Lookups first.** When a route has lookups, Go runs them, puts their cleaned results in the context under `lookups`, and offers the model **no** tools: the facts are already there.
- **Nothing to report.** When every lookup found nothing (no projects, no growth history yet), their sentences are the answer and the model isn't asked.
- **Less is more.** When lookups answer a question that isn't about space, the suggestion list is left out of the context, so the model doesn't mix it in. `largest_suggestion` is added only for space questions; on other questions it pulled the model toward talking about space.
- **`explain_opportunity` is offered only when the question asks to explain** ("explain", "tell me about", "safe to remove"): otherwise a small model calls it on every question.
- **A refusal by the model isn't an error.** If Apple's safety filter refuses to word an answer and Go has the lookups' text, that text is given instead.

## The fixed replies

| Reply | Text |
|---|---|
| refuse | "ask only advises: it can't delete or clean anything. To clean, run macdoc reclaim at a Terminal, where you choose what goes. These are the safest suggestions it has found." |
| off-topic | "I can only answer questions about this Mac's disk space, memory and the cleanup suggestions macdoc found. Try: why is my Mac full, what can I safely clean first, or why is my Mac slow." |

Fixed replies are never remembered by the chat, so one can't steer the next question.

## Limits of word rules

- English only. A question in another language, or with an unusual typo, can be called off-topic (the eval suite records this as `reword-typo`).
- A long, indirect question may miss every word list and fall to the model-tools path, where the model chooses.
- Refusing is deliberately eager: anything that reads as "clean it for me" is refused, because `ask` never acts anyway.

The eval suite measures each path against fake Macs: [ask-evals.md](../../evals/ask-evals.md).
