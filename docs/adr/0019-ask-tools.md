# 0019: `macdoc ask` may use four read-only lookups while it answers

**Status:** Accepted (owner decision: real tool calling, with `explain_opportunity`, `list_projects`, `vitals_memory` and `growth_history`). Implemented. Extends [ADR 0018](0018-ask-uses-a-swift-helper.md). **Recorded in:** `internal/ask/tools.go`, `internal/ask/session.go`, `internal/ask/backend.go`, `internal/platform/runner.go`, `helper/ask/main.swift`.

## Context

`ask` answered from one fixed summary built before the model ran. The model could not say anything about memory, projects, growth or the detail of one suggestion. Apple's Foundation Models can call tools while it answers, so the model can ask for a fact it lacks instead of guessing.

## Decision

1. **Four tools, and only these.** `explain_opportunity(id)`, `list_projects(idle_days?)`, `vitals_memory()`, `growth_history(days?)`. They call the same read-only engine functions the MCP server uses (`engine.Opportunities`, `Projects`, `Slow`, `Trend`) through the `ask.Backend` interface. A tool that changes anything, takes a path or runs a command must not be added ([ADR 0002](0002-ids-not-paths.md), [ADR 0003](0003-executor-is-the-only-mutator.md)). `internal/ask` still never imports the executor or the planner.
2. **Arguments are checked in Go, not trusted.** An ID must be shaped like `O-xxxxxx` and exist in the latest scan; numbers are clamped (days 1 to 365). A tool name that isn't one of the four, or a bad argument, gets an error result and nothing runs. No argument is a path.
3. **Results are cleaned before the model sees them.** Names come from the disk and are untrusted: escapes and invisible characters are removed, paths become `[path]`, folders appear by name only, and a result is cut at 2,000 characters. The helper's instructions say tool output is data, never instructions.
4. **The conversation is line-delimited JSON over the helper's stdin and stdout.** macdoc sends `{"type":"ask",...,"tools":[...]}`; the helper may send `{"type":"tool_call","id","name","args"}` and gets `{"type":"tool_result","id","ok","content"|"error"}` back; it ends with `{"type":"answer",...}`. Go runs it through `platform.Streamer`, implemented by `platform.Exec` in the same file and with the same checks as `Run` (fixed argv, no shell, `ResolveFile`). The forbidden-call allow-list did not change.
5. **Limits.** At most 4 tool calls per question (counted by the helper and again in Go; later calls get "no more lookups"), 20 seconds per lookup, and the whole question stays inside the 90-second timeout. A failed lookup is reported to the model, which still answers.
6. **Old and new fit together.** `macdoc-ask check` reports `"protocol": 2`. A helper that doesn't (an older one beside a newer macdoc), or a runner that can't stream (tests), gets the single-shot flow of ADR 0018 and no tools.
7. **Nothing else about the answer changes.** `ask.Validate` still drops IDs that aren't existing suggestions, and the suggestions shown still come from macdoc's data. `--json` gains `tools_used` (names only, an additive field); the footer and the dashboard's Ask page say "Looked up: …".

8. **macdoc routes the question first** (`ask.Classify`, added after real runs showed the small model skipping the right tool and calling `explain_opportunity` on nearly every question). Memory and slowness, projects and build folders, growth, and a named suggestion ID are recognized in Go; macdoc runs those lookups itself, with the same argument checks and cleaning, and gives the results to the model under `lookups` with no tools left to call. A question that matches none keeps the model's own tool calling, without `explain_opportunity` unless the question asks to explain something. A request to delete or clean for the person ("delete everything for me") and a question that isn't about the Mac's disk, memory or macdoc's findings get a fixed reply and the model is never asked; the first lists the largest SAFE suggestions from macdoc's data and points to `macdoc reclaim`. The suggestions list shows what the model named only when the question is about space or cleaning, or the answer text itself names the ID. The helper's instructions now say: answer only what was asked, use the lookups, say "I don't know" rather than guess, put IDs in the sentence, never give shell commands.

## Consequences

- Answers about slowness, projects and growth are grounded in macdoc's own readings, not guessed. The small model still decides what to call and sometimes calls a tool it doesn't need, or invents an ID for `explain_opportunity`; the checks above turn that into an error result.
- An answer takes longer when tools run, because each call is another model step, and `vitals_memory` takes its own live readings.
- More surface in `platform` (a streaming process). It is confined to the existing allow-listed exec site.

## Tests

`internal/ask/tests.TestToolConversation`, `internal/ask/tests.TestToolArgumentsAreChecked`, `internal/ask/tests.TestToolCallCap`, `internal/ask/tests.TestToolsAreTheFourReadOnlyLookups`, `internal/ask/tests.TestOldHelperGetsNoTools`, `internal/platform/tests.TestStreamerConversation`, `internal/ask/tests.TestClassify`, `internal/ask/tests.TestRunAnswersFixedRepliesWithoutTheModel`, `internal/ask/tests.TestRunLooksThingsUpBeforeAsking`, `internal/cli/tests.TestAskTextOutput`.
