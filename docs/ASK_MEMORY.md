# Short-term memory for the `/ask` chat: architecture

**Status:** Implemented. Decisions confirmed by the owner. Recorded in [ADR 0021](adr/0021-ask-memory.md); it extends [ADR 0018](adr/0018-ask-uses-a-swift-helper.md) and [ADR 0019](adr/0019-ask-tools.md).

## 1. The problem

Every `/ask` question is answered on its own. The chat page shows earlier questions, but the model never sees them. So a follow-up has nothing to lean on:

| Person asks | What happens today |
|---|---|
| "why is my Mac full", then "why?" | "why?" has no topic word, so it gets the off-topic reply |
| "...", then "what about the second one?" | the router can't tell which suggestion is meant, and the model may guess |
| "...", then "is it safe?" | "it" means nothing to the model |
| "...", then "delete it" | no refusal rule matches "it" alone |

## 2. Decisions

| Decision | Choice | Reason |
|---|---|---|
| Where | the dashboard's `/ask` chat only | the one-shot `macdoc ask` is a new process each time; remembering there would need a file |
| Storage | **RAM only**, never written to disk | nothing to clean up, nothing leaves the Mac |
| How much | the last **3** answered questions kept, the last **2** shown to the model | the on-device model's context is small; the suggestion list must not be crowded out |
| Cleared when | you **quit** (it is only in memory), and when a **new scan loads** | suggestion IDs belong to one scan |
| Visible to the person | **not at all**: no hint, no command, no indicator | owner decision: stay silent |
| Retrieval | none: no embedding model, no vector store | three short turns fit in the context; there is nothing to search |

## 3. What is remembered

One `Turn` per answered question:

| Field | Content | Limit |
|---|---|---|
| `Question` | the cleaned question | 500 characters |
| `IDs` | suggestion IDs the validated answer pointed to, in the order shown | 5 |
| `Gist` | the start of the validated answer | 200 characters |

The data comes from the validated `ask.Result`, so it holds no invented ID and no path. A **refusal, an off-topic reply, or a "there is no third one" reply is never remembered**, so it can't steer the next question. About 1 KB in total.

`History` is a small slice of `Turn`, oldest first. Its methods return a new value and never change the receiver, so copies of the dashboard model are safe.

## 4. The flow

```
 person types a question
        │
        ▼
 inquiry.go  askSend ──► deps.ask(ctx, question, history)
        │
        ▼
 ask.Run(question, Source{..., History})
   1. Resolve(question, history)         plain Go, no model
        ├─ delete/clean "it"            ─► Refuse
        ├─ "the second one"             ─► replaced by an ID from the last answer
        │      └─ no such number        ─► fixed reply, model not asked
        └─ short "why?" / "and ..."     ─► route on  <earlier question> + <this one>
   2. Classify(routing text)              the existing router
   3. fixed reply?  (refuse / off-topic / no such item) ─► done, model not asked
   4. lookups macdoc runs itself (memory, projects, growth, one suggestion)
   5. BuildContext(src)  adds  "earlier_in_this_chat"  (last 2 turns, ≤ 700 bytes)
   6. model words the answer; ask.Validate drops unknown IDs, scrubs paths
        │
        ▼
 askLoaded: Remember(question, result) ─► History  (skipped for fixed replies)
```

New scan loads ─► the chat's `History` is emptied.

## 5. Resolving a follow-up (`Resolve`)

It runs before `Classify`, in this order:

1. **No history:** nothing changes.
2. **Delete or clean "it"** (`delete it`, `clean those`, `remove the first one`): the question is refused. History cannot turn a request to act into an answer.
3. **"the first / second / third / last one"** (also "1st", "2nd", "3rd"): replaced by the matching ID from the last answer's list. "what about the second one?" becomes "what about O-simios?". If the last answer named fewer, the reply is fixed text ("My last answer named only 2 suggestions…") and the model is not asked.
4. **A short question that points back** (8 words or fewer, starts with *and, also, why, so, then, what, how, more, else* or has *it, that, this, those, them, these*) **and cannot stand alone** (the router would call it off-topic): routed on the earlier question followed by this one.
5. **Anything else:** unchanged. A question with its own topic ("why is my Mac slow") is never merged with the earlier one.

Only earlier **questions and IDs** steer the route. The model's earlier answer text never does.

## 6. What the model sees

When the chat has history, the context gains one key, placed after the suggestion list:

```json
"earlier_in_this_chat": [
  {"question": "why is my Mac full", "answer": "Most of it is Xcode DerivedData (O-deriv7)…", "ids": ["O-deriv7","O-simios"]}
]
```

| Rule | Value |
|---|---|
| Turns | the last 2, newest preferred |
| Size | each turn cut again (question 100, answer 140 characters); the whole block at most 700 bytes of JSON |
| Cleaning | escapes and invisible characters removed, paths replaced with `[path]` (same as every other disk-sourced text) |
| Absent | when there is no history, so a first question sends exactly what it sends today |

One new instruction in the helper: the block is background, used **only** to understand what words like "it" or "that" refer to; every fact must come from the rest of the context, never from an earlier answer.

## 7. Safety and trust

| Concern | How it is handled |
|---|---|
| A past answer was wrong, and the next answer copies it | the model is told to take no facts from it; routing never reads it; a grader checks the answer against the current context |
| Prompt injection through a remembered answer | it is model output cleaned like any disk text, labelled as background, and cut to 140 characters |
| History turns a refusal into an answer | refusals are decided by `Resolve` and `Classify` before the model; refused turns are not stored |
| Stale IDs after a rescan | `History` is emptied when a new scan loads |
| Privacy | in memory only; the chat is gone when you quit; nothing is written or sent |
| The memory grows | hard caps: 3 turns, fixed field lengths, 700 bytes in the context |

## 8. Limitations

What this design does **not** do, so nobody expects it to. Each item says why, and what would change it.

### Scope and lifetime

| Limitation | Why | What would change it |
|---|---|---|
| **Dashboard `/ask` only.** The one-shot `macdoc ask "..."` command has no memory | each run is a new process; remembering would need a file on disk | a small state file, which conflicts with "nothing written" and needs a cleanup story |
| **Forgets when you quit** | memory is RAM only (owner decision) | writing it to disk: not planned |
| **Forgets when a new scan loads** (the dashboard's, one `ask` ran because the scan was over 12 hours old, or one run in another terminal), even if you are still on the same topic | suggestion IDs belong to one scan, so a remembered ID could point at nothing or at the wrong item. Each turn carries its scan, and a turn from another scan is dropped ([ADR 0022](adr/0022-ask-rescans-when-stale.md)) | stable IDs across scans: a separate, larger change |
| **Forgets any turn older than 12 hours** | the data it came from has expired | none: the same 12-hour limit as the scan |
| **No memory across days or sessions** | no long-term store, no embeddings, no vector store | a different feature (long-term memory), with its own privacy decision |
| **No way to see or clear it** | owner decision: stay silent; no `/ask clear` | adding a command later is small |

### How much it remembers

| Limitation | Why |
|---|---|
| **Only the last 3 answered questions are kept, and only the last 2 are shown to the model** | the on-device model's context is small, and the suggestion list must not be crowded out |
| **The model sees a short summary of each earlier answer** (the first ~140 characters), **not the whole answer** | a long block would hurt the answer more than a missing detail would |
| **A detail from 3 or more questions ago is gone** | the ring buffer drops the oldest turn |
| **A refusal, an off-topic reply or a "no third one" reply is not remembered** | so it can't steer the next question. The cost: after "delete everything for me", the next "why?" has nothing to lean on |
| **An answer that failed (the model was unavailable, or errored) is not remembered** | there is nothing validated to store |

### Understanding follow-ups

| Limitation | Example |
|---|---|
| **Follow-up detection is a rule, not an understanding.** It looks for a short question (8 words or fewer) that starts with *and, also, why, so, then, what, how, more, else* or has *it, that, this, those, them, these* | "tell me more about that folder" is 6 words with "that": it works. "go on, I'd like the full story please" has no marker: it is treated as a new question |
| **A longer follow-up is treated as a new question** | "could you explain that again but in much simpler words" is more than 8 words |
| **Only English markers.** Hindi-English or other languages are not recognised as follow-ups, the same as the router | "aur uska size?" is not merged with the earlier question |
| **A short off-topic question with a pronoun or connector can be merged** and then reach the model | "tell me a joke about it" after a Mac question. Questions with no pronoun or connector are never merged, so "what's the weather" stays off-topic |
| **"it" means the earlier question's topic, not a specific thing.** If the last answer named several suggestions, "is it safe?" is answered about the topic, not about one of them | to point at one, the person says "the second one" or an ID |
| **Ordinals ("the first / second / third / last one") refer to the last answer's list only** | after a second answer with a different list, "the first one" means the new list. Older lists are not searched |
| **An ordinal only works if the last answer named suggestions.** Otherwise the reply is fixed text asking for an ID | "the second one" after a memory answer that named no suggestion |
| **"Delete it" style requests are refused** even when the person meant something harmless ("clean up it" as a typo for "clean it up" is also refused) | refusing too often is the safe side; `ask` never acts anyway |

### The model

| Limitation | Why |
|---|---|
| **Memory does not make the model more accurate.** It only tells it what "it" refers to. A loosely worded or wrong answer stays loosely worded or wrong | it is a small on-device model; the live eval measures how often it holds up |
| **A wrong earlier answer can still colour the next one**, even though the model is told to take no facts from it | prompts reduce this; they can't remove it. The earlier text is cut to ~140 characters to limit the damage |
| **The earlier-turns block can pull the model toward the old topic** (a similar effect to the `largest_suggestion` line, which made it stop calling tools on a health question) | the block exists only when there is history; the live suite compares before and after |
| **Each question still gets a fresh context.** The model does not keep a session | the helper is one process per question by design (ADR 0018) |

### Safety is not affected

None of these limitations loosens a safety rule. `ask` still only advises, still checks every ID it shows against macdoc's own suggestions, still scrubs paths, and a request to delete or clean is still refused, with or without history.

## 9. How it will be tested

| Layer | What |
|---|---|
| Unit | `History` ring buffer and cut-offs; `Remember` skips fixed replies; `Resolve` table (including "the third one" with only two, "delete it", an unrelated question); context block size and absence |
| Dashboard | the second question receives the first as history; a new scan clears it; a refused turn is not stored |
| Eval seeds | a new category `follow-up` with an explicit `history` field in each case (written by hand, so the setup does not depend on the live model) |
| Replay | the first-question context is unchanged, so existing recordings still replay; one new recording with history |

Seeds planned: `followup-why`, `followup-second`, `followup-first`, `followup-third-missing`, `followup-delete`, `followup-weather`, `followup-it-safe`.

## 10. Where it is built

| # | Step | Files |
|---|---|---|
| 1 | `Turn`, `History`, `Add`, `Remember`, context cut | new `internal/ask/history.go` |
| 2 | `Resolve` | new `internal/ask/followup.go` |
| 3 | `Run` and `RunWithTrace` use `Resolve`; `Source.History` | `internal/ask/ask.go`, `trace.go` |
| 4 | the `earlier_in_this_chat` block | `internal/ask/context.go` |
| 5 | one helper instruction | `helper/ask/main.swift` |
| 6 | store turns, pass history, clear on new scan | `internal/cli/inquiry.go`, `dashboard.go`, `ask.go` |
| 7 | eval `history` field, `follow-up` category and seeds | `internal/ask/eval/`, `evals/testdata/cases/seeds.yaml` |
| 8 | unit and dashboard tests; re-record what changed | `internal/ask/tests/`, `internal/cli/tests/` |
| 9 | ADR 0021 and doc updates | `docs/adr/`, `docs/ASK_EVALS.md`, `docs/COMMANDS.md` |
