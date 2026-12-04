# Hybrid router: rules, sentence embeddings, then a model label

> Part of the [on-device AI architecture](on-device-ai.md). **Status: proposed, not built.** It is item 5 of the [improvement plan](improvement-plan.md#5-hybrid-router). Today's router is described in [routing.md](routing.md).

`macdoc ask` decides what a message needs before it reads anything or asks the model ([ADR 0024](../../decisions/0024-ask-routes-first-and-small-talk.md)). Today that decision is made by keyword rules alone. This doc proposes adding two tiers behind the rules: an on-device **sentence embedding** that routes by meaning, and a **model label** for what is still unclear.

## Why it is needed

The rules read words, not meaning. Whatever they don't list takes the wrong path, and every fix is another word in a list. The edge-case evals found these:

| Message | What the rules do | What it means |
|---|---|---|
| my laptop feels heavy | no topic word: off-topic | the Mac is slow |
| hey doc, how's your day going? | 7 words, over the small-talk limit: off-topic | a greeting |
| ¿por qué mi Mac está lleno? | not English: off-topic | why is my Mac full |
| who made you | not in the small-talk list: off-topic | who are you |
| what model are you | "model" is a topic word: a full disk answer | who are you |
| program files | "ram" inside "program": the memory lookup | a question about files |
| anything I can tidy? | only "tidy" matches, as an optimize word | what can I clean |

Two earlier misroutes ("ok do it" as small talk, "happy" matching "app") were fixed with more rules. That works, but each fix is narrow, and the list keeps growing. A router that compares meaning handles whole families of these at once.

## Goals and non-goals

**Goals**
- Route paraphrases, chatty phrasing and other languages to the right path.
- Stay fast (no noticeable delay for most messages) and deterministic (the same message always takes the same path).
- Keep every message the rules decide today on the same path.
- Measure it: route accuracy per path and per tier in the evals.

**Non-goals**
- Deciding refusal or consent. That stays with the rules, always first.
- Replacing the rules. They stay the fastest and most predictable tier.
- Anything that reaches the network or a model outside the Mac.

## The design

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

Each tier is used only when the one before it can't decide.

| Tier | Decides | Speed | Same path every time |
|---|---|---|---|
| 1. Rules | refusal and consent (always), and messages with clear words | instant | yes |
| 2. Sentence embeddings | paraphrases, chatty or other-language messages close to a known example | milliseconds | yes |
| 3. Model label | odd or mixed messages still unclear | about a second | yes, with greedy decoding ([plan item 2](improvement-plan.md#2-greedy-decoding-for-answers)) |
| Default | anything still unclear | — | a disk question, so a real question is never answered with chit-chat |

### Tier 1: rules

Today's `Classify` and `Resolve`, unchanged, with one new output: **sure or unsure**. A message is sure when a rule decided it positively: a refusal or consent, small talk, an ID, or a clear topic or lookup word. It is unsure when it was only called off-topic for lacking a word, or when it fell to the model-tools path. Only unsure messages go on to tier 2.

### Tier 2: sentence embeddings

#### What an embedding model is

A small model that turns a sentence into a list of numbers, a **vector**, so that sentences with a similar meaning get vectors that point the same way. It writes no text; it only measures how close two meanings are. Closeness is the **cosine similarity** of two vectors: 1 is the same meaning, 0 unrelated.

#### Which model

Apple ships sentence embeddings with macOS in the **NaturalLanguage** framework, so macdoc downloads nothing and nothing leaves the Mac:

| API | What it is | Languages | Notes |
|---|---|---|---|
| `NLEmbedding.sentenceEmbedding(for:)` | a fixed sentence-embedding model | a few major languages, each its own model | in macOS for years; one call per sentence; the simplest start |
| `NLContextualEmbedding` | a transformer that embeds each word in its context | many languages in a few shared models (by script) | newer; gives a vector per word, so a sentence vector is their average; its assets may need a one-time download by macOS on first use |

The proposal starts with `NLEmbedding` for English and adds `NLContextualEmbedding` for other languages once the English tier proves itself. The exact models and languages are checked against the macOS version macdoc targets when this is built.

#### Example messages

Each path has 10 to 30 **example messages** (exemplars) in a versioned file, `evals/testdata/router/examples.yaml`:

```yaml
small-talk: [hi, hello there, how are you, who are you, thanks a lot, see you later]
memory:     [why is my Mac slow, everything lags, the fan is loud and apps freeze]
space:      [why is my Mac full, what can I clean, what's taking all my space]
projects:   [which projects can I clean, old node_modules folders]
growth:     [what grew this month, why did my disk fill up lately]
off-topic:  [what's the weather, write me a poem, tell me a joke]
```

Refusal and consent have **no examples**: an embedding must never decide them.

#### Matching

1. Embed the message.
2. Compare it with every example; for each path, take its best match.
3. Take the path with the best score, if **both** hold:
   - the score is above a **threshold** (say 0.75), and
   - it beats the next path's score by a **margin** (say 0.05), so a message halfway between two paths isn't forced into one.
4. Otherwise the message is unsure and goes to tier 3.

The threshold and the margin are tuned against the evals, never guessed once.

#### Who does what

| Part | Where | Why |
|---|---|---|
| Embedding a sentence | the Swift helper, a new `embed` mode: a list of sentences in, their vectors out | the frameworks are Swift-only |
| Example vectors | embedded once per process, kept in memory (the dashboard keeps them for the session) | about 150 short sentences: milliseconds |
| Matching, threshold, margin | Go, in `internal/ask` | the routing stays in Go, where it is tested with fake vectors and no model |

### Tier 3: model label

For what tiers 1 and 2 couldn't place, a `classify` mode of the helper asks the on-device model to pick **one** label from a fixed list (small talk, off-topic, memory, space, projects, growth, unsure) through structured output, with greedy decoding. Go checks the label against the list like any other model output. "unsure", or anything else, becomes a disk question.

### Safety

- **Refusal and consent are decided only by the rules, before any other tier.** The embedding and the model can choose only paths that read or reply; none of them acts.
- **The worst a misroute can do** is answer the wrong kind of question: a disk question answered as small talk, or the reverse. It can never clean, take a path or reach the network. The runtime output guard ([plan item 1](improvement-plan.md#1-runtime-output-guard)) still checks every reply.
- **Disk words still win.** A message with a clear disk word is decided by the rules and never reaches the embedding.

### When it can't run

| Situation | What happens |
|---|---|
| the helper is older (no `embed` or `classify` mode) | rules only, as today |
| the embedding model or its language asset isn't available | skip tier 2, go to tier 3 |
| the model is unavailable | skip tier 3: the default, a disk question (which then reports the model is unavailable, as today) |

## What it can improve

| Area | Today | With the hybrid router |
|---|---|---|
| Paraphrases ("my laptop feels heavy") | off-topic | the right lookup |
| Chatty greetings over 6 words | off-topic | small talk |
| Other languages | off-topic | the right path (with multilingual embeddings) |
| Identity questions ("who made you") | off-topic, or a full disk answer | small talk |
| Words inside words ("program files") | the wrong lookup | decided by meaning, when the rules are unsure |
| New phrasings | a code change per word | an example message added to the file |
| Following up by name ("the Xcode thing") | not resolved | matched against the last answer's suggestion titles, with the same embeddings ([plan item 11](improvement-plan.md#11-better-follow-ups)) |

## Shortcomings

| Shortcoming | Why | How it is handled |
|---|---|---|
| **Negation** | "do it" and "don't do it" embed almost the same | refusal and consent never reach the embedding |
| **Very short messages** | "ok" or "k" carry too little meaning to embed well | the rules decide them |
| **Thresholds need tuning** | too low misroutes, too high sends everything to tier 3 | a threshold sweep in the evals; the margin rule |
| **Examples need care** | a path with poor examples attracts the wrong messages | examples reviewed like code; every eval miss becomes a new example or case |
| **Overfitting to the evals** | examples copied from eval cases score well and prove nothing | examples and eval cases are kept separate; a held-out set of borderline messages |
| **Hard to explain** | a similarity score is less obvious than "it said slow" | `--trace` ([plan item 4](improvement-plan.md#4-macdoc-ask---trace)) shows the tier, the nearest example and the score |
| **Language coverage varies** | not every language has a model on every macOS version | a missing model skips the tier; English is the baseline |
| **First-use download** | contextual embeddings may need macOS to fetch an asset once | handled like an unavailable model: skip the tier |
| **Tier 3 is slower** | the model takes about a second | reached only by messages both other tiers couldn't place |
| **More moving parts** | two new helper modes, an example file, thresholds | each tier can be switched off; rules alone remain today's behavior |

## Fixing the shortcomings: common practice

Each shortcoming above has a standard fix in production intent routing:

| Shortcoming | Common fix | For macdoc |
|---|---|---|
| Negation | never let embeddings decide safety-critical intents; train with **hard negatives** (pairs close in words, opposite in meaning: "clean it" / "don't clean it") | rules decide refusal and consent; hard negatives in the classifier's training data (below) |
| Very short messages | **length gating**: short messages are routed by rules or a lookup table | already in the design |
| Thresholds | **calibration** on a labeled validation set: a **threshold per path** chosen from precision and recall, and **abstaining** when unsure (selective classification) | per-path thresholds from the classifier's probabilities; abstain → tier 3 |
| Example quality and coverage | **augmentation**: paraphrases of each example generated offline and reviewed by a person; several nearest examples voting (k-nearest neighbours) or each path's average (a centroid) instead of one best match; every miss becomes a new labeled example | augmentation is a developer step before shipping: the reviewed file is committed, so `ask` itself still uses no network |
| Overfitting to the evals | separate **train, validation and test** sets; a frozen test set never used for tuning | examples train, eval cases tune, a held-out borderline set reports |
| Hard to explain | show the **evidence**: the score and the nearest examples | in `--trace` |
| Language coverage | **identify the language first**, then pick a model, or **translate to English on the device** before the English router | Apple's `NLLanguageRecognizer`, and the on-device Translation framework on recent macOS versions |
| First-use download | **preflight and degrade**: request the asset early; skip the tier when it isn't there | requested in the background when `/ask` opens |
| Tier 3 latency | **cache** results by normalized message; prewarm; use it only for what is left | a session cache in RAM, and [plan item 3](improvement-plan.md#3-prewarm-the-model) |
| More moving parts | feature flags, shadow mode, eval gates | already in the rollout |

## Upgrade: a trained classifier in tier 2

Nearest-example matching is the simple start. The common next step, and the usual way intent routing is built today, is a small **classifier trained on top of the embeddings**: it learns from the example messages instead of comparing with them one by one (few-shot methods such as SetFit, or a plain logistic-regression "head" on fixed embeddings).

### What it replaces, and what stays

Only the **matching step inside tier 2** changes:

```
Nearest examples:  message → embedding → compare with every example → best score > threshold + margin? → path
Classifier:        message → embedding → trained classifier         → path + probability > path's threshold? → path
```

| Part | With the classifier |
|---|---|
| Tier 1: rules | unchanged |
| Tier 2: the embedding model | kept: the classifier is built on its output |
| Tier 2: matching against examples, one threshold, a margin | **replaced** by the classifier and a threshold per path |
| The example-message file | kept, as the **training data**, with paraphrases and hard negatives added |
| Tier 3: model label, and the default | unchanged |
| Matching suggestions by name ("the Xcode thing") | stays nearest-match: suggestion titles change with every scan, so there is nothing fixed to train on |

### What it solves

| Problem with nearest examples | How the classifier solves it |
|---|---|
| **One threshold for every path.** A short path like small talk and a broad one like space need different cut-offs, but nearest-example scores aren't comparable across paths | it gives each path a **calibrated probability**, so each path gets its own threshold, chosen from the evals |
| **One bad example misroutes.** A single example that sits close to another path pulls messages the wrong way | it learns from all examples together; one bad example barely moves it |
| **Negation and near-opposites.** "clean it" and "don't clean it" score almost the same | trained with **hard negatives**, it learns the difference (refusal and consent still stay with the rules) |
| **Coverage grows only by adding examples.** Every new phrasing needs its own close example | it **generalizes** from the examples it has to phrasings it hasn't seen |
| **Cost grows with the examples.** Every message is compared with every example | one small calculation per message, whatever the number of examples |
| **"How sure is it?" is vague.** A similarity score isn't a probability | a probability is a meaningful number to **abstain** on, to show in `--trace` and to measure in the evals |

### Where it runs

| Option | How | Trade-off |
|---|---|---|
| **A. A Core ML model in the helper** | trained with Create ML's text classifier (`MLTextClassifier`) on Apple's embeddings; the helper returns a path and its probability | the most accurate and the simplest to build, but the decision moves into Swift, so Go tests can only fake the helper's answer |
| **B. Embeddings plus a small head in Go** | a logistic-regression head trained offline; its weights are a small file; the helper still returns vectors and Go does the arithmetic | keeps the routing in Go, tested with fake vectors, and the weights file can be reviewed in a diff; a little less accurate than A |

Start with **B**: it keeps today's split (Swift makes vectors, Go decides) and its tests. Move to **A** only if the evals show B isn't accurate enough.

### When to switch

Tier 2 starts with nearest-example matching in shadow mode. The classifier replaces the matching step when the evals show it falling short: route accuracy on the borderline set below target, too many messages left unsure, or misses on paraphrases and near-opposites. The training runs at development time from the reviewed example file; nothing is trained on the person's Mac, and nothing leaves it.

## How it is tested

- **Unit tests in Go** with fake vectors: matching, threshold, margin, the fallbacks when a mode is missing, and that refusal never reaches tier 2.
- **A `borderline` eval category**: paraphrases, chatty and other-language messages, identity questions, words inside words.
- **Route accuracy per path and per tier** ([plan item 6](improvement-plan.md#6-router-accuracy-in-the-eval-report)), with a confusion table (expected path against actual path).
- **A held-out set** of borderline messages never used as examples, to measure how well it generalizes.
- **No regression:** every existing eval case keeps its path.

## Rollout

1. **Shadow mode.** The embedding runs and its choice is shown in `--trace` and recorded in the eval report, but the rules still decide. This measures it on real messages with no risk.
2. **On, with a strict threshold.** Tier 2 decides only very close matches; everything else goes on as today.
3. **Tune.** Lower the threshold as the evals allow; add examples from misses.
4. **Tier 3,** once tier 2 is stable, for what is left.
5. **The trained classifier,** when the evals show nearest-example matching falling short ([above](#upgrade-a-trained-classifier-in-tier-2)).

## Open questions

- Which macOS versions macdoc supports decides which embedding APIs and languages are available.
- Nearest example or the average of each path's examples (a centroid) for the first version? Nearest is simpler to explain; a centroid is less sensitive to one bad example. The trained classifier makes the question moot once it lands.
- For the classifier: how many paraphrases and hard negatives per path, and who reviews them.
- Should tier 2 also pick the lookups (memory, projects, growth), or only the kind of message, leaving lookups to the word rules?
