# 0022: The `/ask` chat remembers its last few questions, in memory only

**Status:** Accepted (owner decisions: dashboard only, 3 turns kept and 2 shown, cleared on quit and on a new scan, silent). Implemented; [ADR 0023](0023-ask-rescans-when-stale.md) added an expiry (a turn older than 12 hours, or from another scan, is dropped). Extends [ADR 0020](0020-ask-tools.md). **Recorded in:** `internal/ask/history.go`, `internal/ask/followup.go`, `internal/ask/ask.go`, `internal/ask/context.go`, `internal/cli/inquiry.go`, `helper/ask/main.swift`. The full design, including its limitations, is in [docs/architecture/on-device-ai/chat-memory.md](../architecture/on-device-ai/chat-memory.md).

## Context

Every question was answered alone. "Why?", "what about the second one?" and "is it safe?" had nothing to lean on: the router called a bare "why?" off-topic, and the model could not tell what "it" meant.

## Decision

1. **RAM only.** The chat keeps the last `MaxTurns` (3) answered questions, each cut short (a question, up to five suggestion IDs and the first 200 characters of the validated answer). Nothing is written to disk, so it is gone when you quit. It is emptied when a new scan loads, because suggestion IDs belong to one scan.
2. **Dashboard only.** The one-shot `macdoc ask` has no memory: each run is a new process, and remembering would need a file.
3. **Plain Go resolves follow-ups before the model.** `ask.Resolve` runs ahead of `Classify`: a request that starts with delete or clean and means "it" is refused; "the second one" is replaced by the ID from the last answer's list (a fixed reply when there is no such one); a short question that points back and cannot stand alone ("why?") is routed on the earlier question followed by this one. Only earlier questions and IDs steer the route, never the model's earlier answer text.
4. **The model sees the last two turns, as background.** The context gains `earlier_in_this_chat`, cut to 100 and 140 characters per turn and at most 700 bytes in all, cleaned like every disk-sourced text. It is absent for a first question, so that context is byte-for-byte what it was. The helper is told to use it only to understand "it" and "that", and to take every fact from the rest of the context.
5. **Only real answers are remembered.** A refusal, an off-topic reply, a "no such one" reply, an error or an empty answer is not stored, so none of them can steer the next question.
6. **Silent.** There is no hint on the page and no command to clear it.
7. **No retrieval machinery.** No embedding model and no vector store: three short turns fit in the context, so there is nothing to search.

## Consequences

- A follow-up works in the chat, and nothing about safety loosens: `ask` still only advises, every ID is still checked against macdoc's own suggestions, and a request to delete or clean is still refused with or without history.
- The follow-up rule is keyword based and English only, like the router. The limits are listed in the "Limitations" section of `docs/architecture/on-device-ai/chat-memory.md`.
- The helper instruction and the context changed, so recordings of conversations that had history would need re-recording; first-question recordings are unchanged.

## Tests

`internal/ask/tests.TestHistoryKeepsTheLastThreeTurnsAndNeverChangesTheReceiver`, `internal/ask/tests.TestHistoryRemembersOnlyRealAnswers`, `internal/ask/tests.TestContextCarriesTheLastTwoTurnsWithinTheCap`, `internal/ask/tests.TestContextHasNoEarlierBlockWithoutHistoryAndNoPaths`, `internal/ask/tests.TestResolve`, `internal/ask/tests.TestRunUsesTheChatToAnswerFollowUps`, `internal/ask/tests.TestRunDoesNotAskTheModelForANoSuchOneOrADeleteIt`, `internal/cli/tests.TestTUIAskRemembersForFollowUps`.
