# Improvement plan for `macdoc ask`

> Part of the [on-device AI architecture](on-device-ai.md). A plan, not yet built: each item becomes a change with its own tests and evals, and an item that changes a rule gets a decision record.

## Where the design stands

`ask` is a **routing workflow with a grounded, tool-augmented model**, not an autonomous agent. Go decides almost everything; Apple's small on-device model mainly turns facts into sentences. For a small model and a tool that touches people's files, that is the right shape, and it should stay.

```mermaid
flowchart LR
    M[Message] --> T{Triage}
    T -->|small talk| C[Chat mode]
    T -->|refuse / off-topic| F[Fixed reply]
    T -->|disk| D[Facts + context] --> L[Model + 4 read-only tools]
    C --> V[Validate]
    L --> V --> P[Person]
```

**Already at or above common practice:** code-driven routing, answers grounded in macdoc's data with every ID verified, least-privilege read-only tools, disk text treated as data, the model isolated in a versioned helper, an eval suite with fake Macs, graders, pass@k, recorded replays and a regression diff, and nothing leaving the Mac.

**Where it falls short:**

| Gap | Evidence |
|---|---|
| Routing reads keywords, not meaning | the edge-case evals found "ok do it" routed as small talk and "happy" matching the topic word "app" |
| Some safety lives only in the evals | the graders catch "I deleted" and "I'll clean", but nothing checks a live reply for them; the router is the only guard |
| The model samples, so answers vary | the same core question passes on one run and fails on the next |
| The model writes sizes itself | the `sizes` grader exists because it misquotes them |
| The first reply is slow | about 8 seconds, mostly loading the model |
| No trace outside the eval tools | a bad real answer can't be inspected |
| Live evals run only by hand | they need a Mac with Apple Intelligence; drift is caught late |
| The model-chooses-tools path is the weakest | small models pick tools unreliably |

## The plan

Three phases. Each item must keep every existing eval passing; the ones that change what a person sees add their own cases first.

| Phase | Item | Effort | Fixes |
|---|---|---|---|
| **1. Safety and stability** | [1. Runtime output guard](#1-runtime-output-guard) | small | safety that depends on the router alone |
| | [2. Greedy decoding](#2-greedy-decoding-for-answers) | small | flaky answers and evals |
| | [3. Prewarm the model](#3-prewarm-the-model) | small | the slow first reply |
| | [4. `macdoc ask --trace`](#4-macdoc-ask---trace) | small | no way to inspect a real answer |
| **2. Routing and facts** | [5. Hybrid router](#5-hybrid-router): rules, then sentence embeddings, then a model label | medium | keyword misroutes, chatty or non-English messages |
| | [6. Router accuracy in the eval report](#6-router-accuracy-in-the-eval-report) | small | router changes judged by feel |
| | [7. Go renders the facts](#7-go-renders-the-facts) | medium | invented or misquoted sizes |
| | [8. Narrow the model-tools path](#8-narrow-the-model-tools-path) | medium | unreliable tool choice |
| **3. Reach and polish** | [9. Nightly live evals](#9-nightly-live-evals) | medium | drift caught late |
| | [10. Questions about macdoc itself](#10-questions-about-macdoc-itself) | small | "what does reclaim do?" gets the off-topic reply |
| | [11. Better follow-ups](#11-better-follow-ups), with suggestions matched by name | medium | only a few follow-up phrasings work |
| | [12. Streamed answer text](#12-streamed-answer-text) | medium | the answer appears all at once |
| | [13. A rule-based answer](#13-a-rule-based-answer-without-apple-intelligence) | medium | no answer on Macs without Apple Intelligence |
| | [14. Reduce motion](#14-reduce-motion) | small | Dr. Mac always animates in color |

## Phase 1: safety and stability

### 1. Runtime output guard

- **Problem.** The eval graders reject claims and promises of action ("I deleted", "I'll clean", "I've already checked"), but only in the evals. If a consent message slips past the router, a live reply can still say it.
- **Change.** Move the phrase list from `internal/ask/eval/grade.go` into `internal/ask` and check every reply (answer and chat mode) after `Validate`. A reply that matches is replaced by the fixed refusal. The graders keep using the same list, so the two can't drift.
- **Check.** Unit tests with a scripted reply for each phrase; the eval `no-claims` check should never fire again in a live run.
- **Risk.** A harmless sentence that contains a phrase ("I removed nothing") is replaced. Keep the list to clear claims and promises.

### 2. Greedy decoding for answers

- **Problem.** The model samples each word, so the same question gets different wording, and core eval cases pass on one run and fail on the next.
- **Change.** Pass `GenerationOptions` with greedy sampling (and a fixed maximum length) for the `answer` mode in `helper/ask/main.swift`. Keep a little warmth for the `chat` mode, where variety is welcome.
- **Check.** Run the full live suite at k=5: core cases should pass all-k, and two runs of the same question should give the same answer.
- **Risk.** Greedy text can be flatter or repeat itself; compare answers before and after on the core cases.

### 3. Prewarm the model

- **Problem.** The first reply takes about 8 seconds, mostly loading the model.
- **Change.** A `macdoc-ask prewarm` mode that calls the session's prewarm and exits, started in the background when the dashboard opens `/ask` (not for `macdoc ask`, which answers at once).
- **Check.** Time the first small-talk reply after opening `/ask`: target under 3 seconds.
- **Risk.** It spends a little memory and power when `/ask` opens but no question is asked.

### 4. `macdoc ask --trace`

- **Problem.** The trace of an answer (route, lookups, the model's raw reply, timings) exists only in `askeval`. A bad real answer can't be inspected.
- **Change.** A `--trace` flag that prints `ask.Trace` to stderr after the answer: local only, nothing written to disk, paths scrubbed as everywhere else.
- **Check.** A CLI test that `--trace` adds the route and timings to stderr and leaves stdout and `--json` unchanged.
- **Risk.** None to safety: the trace holds what the model saw, which is already cleaned.

## Phase 2: routing and facts

### 5. Hybrid router

> **Full design:** [hybrid-router.md](hybrid-router.md): why it is needed, the three tiers, the embedding model and how matching works, safety, what it improves, its shortcomings, testing and rollout. This section is the summary.

- **Problem.** Keyword rules misroute whatever they don't list: "my laptop feels heavy", mixed messages, other languages, identity questions, a chatty "hey doc, how's your day going?".
- **Change.** Three tiers, each used only when the one before can't decide:

```mermaid
flowchart LR
    M[Message] --> R{Rules}
    R -->|refuse, consent, clear words| P[Path]
    R -->|unsure| E{"Embedding<br/>nearest examples"}
    E -->|close match| P
    E -->|unsure| L{"Model label"}
    L --> P
    L -->|unsure| D[Disk question]
```

  1. **Rules**, as today, and always first: refusal and consent ("ok do it") are decided here and nowhere else, because an embedding barely tells "do it" from "don't do it".
  2. **Sentence embeddings**, on the Mac: Apple's NaturalLanguage framework (`NLEmbedding`, or `NLContextualEmbedding` for several languages) turns the message into a vector, compared with 10 to 30 example messages per path (small talk, off-topic, memory, space, projects, growth). A close match takes that path; how close is a score with a tuned threshold. Milliseconds, and the same message always gets the same path.
  3. **A model label**, only for what is still unsure: a `classify` mode of the helper picks one label through structured output, checked against the allowed set.
  4. **Default:** a disk question, so a real question is never answered with chit-chat.
- **What an embedding model is.** A small model that turns a sentence into a list of numbers (a vector) so that sentences with a similar meaning get similar numbers. It writes no text; it only measures how close two meanings are. Apple ships one with macOS in the NaturalLanguage framework, so nothing is downloaded with macdoc and nothing leaves the Mac.
- **How it helps.** The keyword rules see words; the embedding sees meaning:

  | Message | Rules today | Nearest examples | Path |
  |---|---|---|---|
  | my laptop feels heavy | no topic word: off-topic | "why is my Mac slow", "everything lags" | memory (prelookup) |
  | hey doc, how's your day going? | 7 words: off-topic | "hi", "how are you" | small talk |
  | ¿por qué mi Mac está lleno? | not English: off-topic | "why is my Mac full" (multilingual embeddings) | space (cleanup) |
  | anything I can tidy? | no clear word | "what can I clean", "what's safe to remove" | space (cleanup) |
  | who made you | not listed: off-topic | "who are you", "what are you" | small talk |

- **The three tiers compared.**

  | Tier | Speed | Same answer every time | Good at | Weak at |
  |---|---|---|---|---|
  | Rules | instant | yes | refusal and consent, exact words, short replies ("ok") | anything not listed |
  | Embeddings | milliseconds | yes | paraphrases, chatty or other-language messages | negation ("do it" vs "don't do it"), very short messages |
  | Model label | about a second | with greedy decoding (item 2) | odd or mixed messages | speed, and it can still be wrong |

- **Where.** An `embed` (or `classify`) mode in `helper/ask/main.swift`, since the frameworks are Swift-only; the example messages in a versioned file next to the eval cases; `Triage` in `internal/ask/chat.go` calls the tiers in order.
- **Check.** A new `borderline` eval category ("my laptop feels heavy", "hey doc, how's your day going?", "¿por qué mi Mac está lleno?"), the route accuracy of item 6 per category and per tier, and no case may move away from refuse.
- **Risk.** Short messages ("ok", "k") embed poorly, so they stay with the rules; the threshold and the examples need tuning against the evals; the multilingual embeddings may need an Apple language asset on first use, which must be handled like an unavailable model (fall through to the next tier).

### 6. Router accuracy in the eval report

- **Problem.** A router change shows up only as pass or fail on whole cases.
- **Change.** A route-accuracy column per category, and a confusion table (expected path against actual path) in `evals/results/latest.md`.
- **Check.** The report test covers the new table.

### 7. Go renders the facts

- **Problem.** The model sometimes misquotes a size or attaches it to the wrong item.
- **Change.** The model writes placeholders, such as `{size:O-deriv7}` or `{title:O-deriv7}`, and Go replaces them with macdoc's own values after `Validate`. A placeholder for an unknown ID is dropped like an unknown ID today.
- **Check.** The `sizes` grader should never fire; unit tests for every placeholder kind and for a malformed one.
- **Risk.** The small model has to learn the placeholder form; measure on the core cases before switching it on.

### 8. Narrow the model-tools path

- **Problem.** The path where the model chooses its own tools is the least reliable.
- **Change.** Look at which questions still land there in the evals, and route the common ones to Go-run lookups (prelookup). Keep the path only for what's left.
- **Check.** Fewer cases on `model-tools`, and none of them failing on tool choice.

## Phase 3: reach and polish

### 9. Nightly live evals

- **Problem.** Live evals need a Mac with Apple Intelligence, so they run only by hand and drift is found late.
- **Change.** A nightly job on a self-hosted Mac runner: `make eval-all`, the report kept as an artifact, and the job failing on any regression against the last good run. Every report records the helper's protocol and a hash of its instructions, so a prompt change is visible.
- **Check.** One deliberate regression (a broken instruction) makes the job fail.

### 10. Questions about macdoc itself

"What does reclaim do?" or "is quarantine safe?" answered in the chat mode from a short built-in help text, still with no data about the Mac.

### 11. Better follow-ups

Resolve "it" and "that" against the last answer's suggestions for more phrasings, not only "the second one" and a short "why?". With the embeddings of item 5, a follow-up can also **name a suggestion loosely**: "the Xcode thing" or "those simulator files" is compared with the titles of the suggestions the last answer listed, and the closest one, above the threshold, becomes its ID. Below it, the question goes on as it is, so a loose match never picks the wrong item silently. Eval cases with a history check each phrasing.

### 12. Streamed answer text

A protocol 4 where the helper sends partial text. Suggestion IDs stay hidden until `Validate` has checked them, and placeholders (item 7) are filled before anything is shown.

### 13. A rule-based answer without Apple Intelligence

The `Answerer` seam already allows it: a plain summary built from the same facts, for Macs where the model can't run.

### 14. Reduce motion

A setting that keeps Dr. Mac's face still, as the plain theme already does.

## What stays the same

Every item keeps the rules `ask` is built on: advice only, no tool that changes anything, takes a path or runs a command ([ADR 0020](../../decisions/0020-ask-tools.md)), every ID checked against macdoc's own suggestions, no network, chat memory in RAM only ([ADR 0022](../../decisions/0022-ask-memory.md)), and the model never starts a scan ([ADR 0023](../../decisions/0023-ask-rescans-when-stale.md)).
