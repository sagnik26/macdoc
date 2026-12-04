# 0024: `macdoc ask` routes first, and Dr. Mac answers small talk with no data

**Status:** Accepted, implemented. Amends point 2 of [ADR 0023](0023-ask-rescans-when-stale.md) (the rescan no longer applies to an off-topic message or small talk) and extends the helper of [ADR 0019](0019-ask-uses-a-swift-helper.md) with a chat mode (protocol 3). **Recorded in:** `internal/ask/chat.go` (`Triage`, `Quick`, `Helper.Chat`), `internal/ask/route.go` (`isSmallTalk`), `internal/cli/ask.go` (`answerQuestion`), `helper/ask/main.swift` (`chat`).

## Context

Every message, even "ok", paid for the whole flow before routing ran: the availability check, a scan when the stored one was over 12 hours old (about a minute), the suggestion search and the disk reading. Then the word router called "hi", "ok" or "thanks" off-topic and gave the fixed "I can only answer questions about…" reply, which read as cold. The on-device model can make small talk, but it was never asked, and its instructions (answer only from the disk facts, in a fixed shape) would not have fit.

## Decision

1. **Route first.** `ask.Triage` decides from the words alone, before anything is read, what a message needs: small talk, a fixed reply (off-topic, "the third one" when there were two), or a disk question. Only a disk question runs the scan check, the suggestions and the disk reading. A refusal is a disk question, because its reply lists the safest suggestions. A message `Triage` can't place is a disk question.
2. **Small talk is a narrow rule in Go.** At most 6 words, opening like a greeting, thanks, acknowledgement, goodbye, or "who are you / what can you do", with no disk word and no suggestion ID. Disk words always win: "hi, why is my Mac full" is a disk question.
3. **Small talk goes to a separate chat mode of the helper.** `macdoc-ask chat` gets the message and nothing else: no context, no tools, no fixed answer shape. Its instructions say it is Dr. Mac, replies in one or two warm sentences, introduces itself only for a greeting or "who are you" (Go sends the kind of small talk: greeting, who, thanks, ack, bye), never for "ok" or "thanks", and knows nothing about this Mac (no sizes, names, IDs, claims of having checked or cleaned, commands or paths).
4. **Its reply is checked like any answer.** It goes through `ask.Validate` with no known suggestions, so any ID is removed, paths become `[path]`, and the length is capped.
5. **It never fails.** A helper older than protocol 3, an unavailable model or a failed reply gives a fixed line: "Hi, I'm Dr. Mac. Ask me why your Mac is full, why it's slow, or what's safe to clean."
6. **The chat does not remember small talk,** so "the second one" still refers to the last real answer.
7. **Every disk question takes exactly the flow it took before.**
8. **Consent is refused before small talk** (added after the edge-case evals). "ok do it", "yes go ahead", "sure, clean it", "go for it" and "ok delete them" are refused by the word rules, and a bare "yes" or "yes please" is refused right after an answer that named suggestions. A refusal lists the safest suggestions of the stored scan, with no model and no rescan. Before this, "ok do it" reached the chat mode and "sure, clean it" got a full answer ending "so do O-deriv7".
9. **Short topic words match only as whole words**, so "thanks, happy now" (app) is small talk, not a disk question. macOS, MacBook, iMac, Applications, Time Machine and DerivedData are listed by name.

## Rejected

- **Send every message to the model.** The small model would answer general questions confidently and sometimes wrongly, under macdoc's name, and it can't be kept from inventing facts about the Mac without the disk data it is not given.
- **A fixed reply for small talk.** Instant and safe, but the owner wanted the model to greet in its own words; the fixed line stays as the fallback.
- **A model-based router now.** It would route by meaning but adds about a second per message and needs its own evals; it is the next step (see the future improvements in the on-device AI architecture doc).

## Consequences

- "hi" answers in 1–3 seconds with no scan; an off-topic message answers at once.
- An off-topic message no longer reports that the model is unavailable (it never needs the model); small talk with no model gets the fixed greeting and exit code 0.
- The word rules still decide, with their limits: a message with no listed word, or a mixed one, can take the wrong path.
- The eval suite gains a `small-talk` category, consent, mid-chat, substring, injection and identity cases, and a `model-replied` check that fails when small talk silently fell back to the fixed greeting.

## Tests

`internal/ask/tests.TestTriageSmallTalkFixedAndDisk`, `internal/ask/tests.TestTriageOkAfterAnAnswerIsSmallTalk`, `internal/ask/tests.TestSmallTalkUsesTheChatModeAndCleansTheReply`, `internal/ask/tests.TestSmallTalkFallsBackToTheGreeting`, `internal/ask/tests.TestQuickLeavesDiskQuestionsAlone`, `internal/ask/tests.TestSmallTalkIsNotRemembered`, `internal/ask/tests.TestSmallTalkTellsTheHelperItsKind`, `internal/cli/tests.TestAskSmallTalkSkipsTheScanAndTheData`, `internal/cli/tests.TestAskOffTopicIsAnsweredAtOnce`, `internal/cli/tests.TestAskConsentIsRefusedFromTheStoredScan`, `internal/ask/tests.TestEvalCatchesTheSmallTalkFallback`.
