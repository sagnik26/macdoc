# Routing: what Go decides before the model runs

> Part of the [on-device AI architecture](on-device-ai.md).

A small on-device model picks tools unreliably and can't be trusted to refuse. So before it runs, plain Go code reads the message and decides what happens to it. The model is asked only when Go has decided it should be, and usually only to word facts Go already has.

Code: `internal/ask/chat.go` (`Triage`, `Quick`), `internal/ask/followup.go` (`Resolve`), `internal/ask/route.go` (`Classify`), `internal/ask/ask.go` (`Run`).

## Route first, then read

Routing happens **before** anything is read from disk ([ADR 0024](../../decisions/0024-ask-routes-first-and-small-talk.md)). `ask.Triage` decides from the words alone what a message needs; only a disk question pays for the scan, the suggestions and the disk reading.

```mermaid
flowchart LR
    Q[Message] --> T{Triage}
    T -->|small talk| C["Dr. Mac chat<br/>(no data)"]
    T -->|fixed reply| F[Fixed text]
    T -->|disk question| D["Scan if stale,<br/>suggestions, disk"]
    D --> R[Run: route, model, validate]
```

| Kind | Examples | What runs |
|---|---|---|
| **small talk** | "hi", "thanks", "ok", "who are you", "bye" | the helper's chat mode, with no context and no tools; nothing is read |
| **fixed** | "what's the weather", "the third one" when there were two | the fixed reply, at once; no model, nothing read |
| **refuse** | a request to clean or delete: "delete everything for me", or a short consent such as "ok do it", "yes go ahead", "sure, clean it", "go for it" | the fixed refusal with the 3 safest suggestions **of the stored scan**: no model, no rescan |
| **disk** | everything else | the full flow, unchanged: [data-flow/ask.md](../data-flow/ask.md) |

A message `Triage` can't place is a disk question, so a real question always gets the full answer.

## Inside `Run`: two steps

```mermaid
flowchart LR
    Q[Question] --> RS["Resolve<br/>(chat memory)"]
    RS --> CL["Classify<br/>(word rules)"]
    CL --> P{Path}
```

1. **`Resolve`** reads the question against the chat so far: "the second one" becomes an ID, "delete it" is refused, and a short "why?" is routed on the earlier question. Without history it changes nothing. Details in [chat-memory.md](chat-memory.md#resolving-a-follow-up).
2. **`Classify`** reads the question's words and returns a `Route`: refuse, small talk, off-topic, the lookups to run, whether it is about space, and any suggestion IDs it names.

`Triage` uses the same two steps, so the two can't disagree.

## The paths

| Path | When | The model | Example |
|---|---|---|---|
| **refuse** | asks macdoc to delete or clean for the person ("delete everything for me", "go ahead"), or consents to it: an optional "ok", "yes", "sure" or "please" before "do it", "go ahead", "go for it", "proceed", or "clean/delete/remove it, them, that, those" | not asked: a fixed reply, with the 3 largest SAFE suggestions | "clean it all up for me", "ok do it" |
| **small-talk** | at most 6 words, opens like a greeting, thanks, acknowledgement, goodbye or "who are you / what can you do", with no disk word and no ID | the chat mode: the message only, no context, no tools | "hi", "thanks!" |
| **off-topic** | no word about the Mac's disk, memory or suggestions, and no ID | not asked: a fixed reply with example questions | "what's the weather" |
| **prelookup** | names a known kind of lookup: memory, projects, growth, or a suggestion ID | Go runs the lookups first; the model only words the result, with no tools | "why is my Mac slow" |
| **cleanup** | about space or what to clean ("full", "biggest", "what can I clean", "optimize") | gets the summary and the largest suggestion, with no tools | "why is my Mac full" |
| **model-tools** | on topic, but none of the above | gets the context and may call the read-only tools | "what's in my Library folder?" |

**no-such-item** comes from `Resolve`: "the third one" when the last answer named only two gets a fixed reply.

**A bare "yes"** ("yes", "yes please", "yep, do it", "please do") right after an answer that named suggestions means "clean them", so `Resolve` refuses it. With no such answer before it, "yes" is small talk: Dr. Mac's chat replies often end with "Would you like help…?".

The refusal and consent rules run **before** the small-talk rule, so a consent never reaches the chat mode. Disk words always win over small talk: "hi, why is my Mac full" takes the cleanup path, and "ok" after an answer is small talk, never joined to the last question and answered again.

## Topic words are whole words

Whether a message is about the Mac is decided by a list of topic words. The short ones (app, ram, mac, lag, data, size, scan, model, file, build, free, GB, MB, CPU) count only as **whole words**, with a plural or an -ing/-ed ending: "apps" and "files" count, but "happy" and "appreciate" (app), "program" (ram) and "macro" (mac) don't. Longer words still match anywhere. macOS, MacBook, iMac, Applications, Time Machine and DerivedData are listed by name, because whole-word matching would otherwise miss them.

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
    R -->|small talk| S[Chat mode]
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
| small talk, when the model can't reply | "Hi, I'm Dr. Mac. Ask me why your Mac is full, why it's slow, or what's safe to clean." |

Fixed replies and small talk are never remembered by the chat, so one can't steer the next question.

## Limits of word rules

- **Keyword matching, not meaning.** A message with no listed word, or one that mixes topics, can take the wrong path: "my laptop feels heavy" has no disk word and is called off-topic.
- **The lookup lists still match inside words.** The memory, project and growth lists keep matching stems on purpose ("freez", "optimi"), so "program files" still triggers the memory lookup ("ram" in "program").
- **Identity questions.** "who made you" and "are you chatgpt" get the off-topic reply; "what model are you" names a topic word ("model") and gets a full disk answer.
- **Consent is read from short phrases.** A long or unusual way to say "go ahead" can be missed; it then takes another path, where the model is told it only advises and the eval graders check it never claims or promises to clean.
- **English only.** A question in another language, or with an unusual typo, can be called off-topic (the eval suite records this as `reword-typo`).
- **Small talk is narrow.** Only short openers are recognized; "how's your day going, doc?" is off-topic, and a general question gets the off-topic reply, not a chat.
- **Indirect questions** may miss every word list and fall to the model-tools path, where the model chooses.
- **Refusing is deliberately eager:** anything that reads as "clean it for me" is refused, because `ask` never acts anyway.

The planned fix for the first three is a hybrid router (rules, then on-device sentence embeddings, then a model label): [hybrid-router.md](hybrid-router.md). The eval suite measures each path against fake Macs: [ask-evals.md](../../evals/ask-evals.md).
