# 0019: `macdoc ask` answers with Apple's on-device model through a small Swift helper

**Status:** Accepted (ticket "`macdoc ask`: why the Mac is full"). Implemented; extended by [ADR 0020](0020-ask-tools.md) (read-only lookups), which [ADR 0021](0021-ask-eval-suite.md) (evals) and [ADR 0022](0022-ask-memory.md) (chat memory) build on; point 1 amended by [ADR 0023](0023-ask-rescans-when-stale.md) (a rescan when the scan is over 12 hours old). **Recorded in:** `internal/ask`, `internal/cli/ask.go`, `helper/ask/main.swift`, `scripts/helper.sh`, `schema/ask.json`, `docs/product/commands.md`.

## Context

People ask "why is my Mac full?" in words, not in `macdoc reclaim` flags. Apple's Foundation Models framework (macOS 26 and later, Apple Intelligence) runs a language model on the device, with no network. It is a Swift API; Go cannot call it. The command must stay read-only and keep the rules that make macdoc safe: IDs, never paths (ADR 0002), and one mutator, the executor (ADR 0003).

## Decision

1. **`macdoc ask "<question>"` is read-only advice.** It reads the latest scan through `engine.Opportunities` and the disk numbers through `engine.Doctor`, never plans, moves, deletes or runs a cleanup, and (as first written) never started a scan. *Amended by [ADR 0023](0023-ask-rescans-when-stale.md): it scans first when the stored scan is over 12 hours old.* It imports neither the executor nor the planner. Acting on a suggestion stays `macdoc reclaim` or the dashboard, at a real terminal (ADR 0001, ADR 0015).
2. **A separate helper program talks to the model.** `helper/ask/main.swift` builds to `macdoc-ask`, one file, no dependencies beyond Apple's frameworks. It has no network code, reads no files, runs no commands and is given no paths. `macdoc ask` runs it only through `platform.Runner` (the read-only runner already allowed by `forbidcheck`), with a fixed argv and no shell, after the same ownership and permission checks as any tool (`platform.ResolveFile`).
3. **The protocol is one JSON document each way over stdin and stdout.**
   - `macdoc-ask check` prints `{"available":bool,"reason":string}`; exit 0 when the model is ready, 2 when it is not.
   - `macdoc-ask answer` reads `{"question":string,"context":string}` and prints `{"answer":string,"suggestion_ids":[string]}`. Exit 2: the model became unavailable. 3: bad input. 4: the model failed.
   - The reply shape is asked for with `DynamicGenerationSchema`, not the `@Generable` macro, so the helper builds with the Command Line Tools alone.
4. **The context is compact and holds no paths.** `ask.BuildContext` sends the largest 25 suggestions (ID, title, size and its source, risk, idle days, what removal costs, toolchain), totals by risk and category, and the disk's total and free space. An unknown size says `unknown`, never 0 (rule 7). Titles come from the disk, so they are cleaned (`textsafe.Model`), have paths replaced and are capped; the instructions tell the model to treat them as data.
5. **Everything the model says is checked in Go.** `ask.Validate` keeps an ID only if a suggestion with that ID exists in this scan; unknown IDs are dropped from the list and removed from the text (`dropped_ids` counts them). The suggestions shown (title, size, risk) come from macdoc's data, not from the model. Paths in the text become `[path]`, and terminal escapes are removed.
6. **A seam for other answerers.** `ask.Answerer` has `Available` and `Answer`. The helper-backed `ask.Helper` is the only implementation now. A rule-based answerer is a separate ticket and plugs in here without touching the command, the validation or the schema.
7. **When the model can't be used, `ask` says why and exits with code 3** (`ask.ExitUnavailable`), distinct from 1 (any other error): macOS older than 26 (checked with `sw_vers` before the helper runs), Apple Intelligence off or not supported, the model still downloading, or no `macdoc-ask` next to the binary. With `--json` it first prints the usual envelope with `"available": false` and the reason. All other macdoc commands are unaffected.
8. **The helper is found, not downloaded.** `macdoc` looks for `macdoc-ask` in its own folder, then `../libexec`, then `PATH`. `make helper` (`scripts/helper.sh`) builds `bin/macdoc-ask`; the release builds one per architecture and puts it in each archive beside `macdoc`; `install.sh` and the Homebrew formula install it when the archive has it. The helper targets macOS 26 and links the framework weakly.

## Consequences

- Nothing leaves the Mac: no network call in Go or Swift, and no telemetry. The question and the context go only to a process on this Mac.
- The model can be wrong or vague. It cannot make macdoc act, cite a suggestion that doesn't exist, or show a path; the worst case is a poor sentence beside a correct list.
- A second binary to build and ship. It is unsigned beyond the linker's ad-hoc signature until the release signs it; `macdoc` works without it.
- The Swift helper is not covered by Go's tests. The Go side is tested with a fake runner and a fake answerer; the model itself is never needed in tests.
- Answers depend on the latest scan. A scan from a while ago is said so in the footer.

## Not decided here

- A rule-based answer for Macs without Apple Intelligence.
- Signing and notarizing the helper.
- Following up a question (a conversation). Each `ask` is one question.

## Tests

`internal/ask/tests.TestValidateDropsUnknownIDs`, `internal/ask/tests.TestContextHasIDsAndNoPaths`, `internal/ask/tests.TestHelperUnavailable`, `internal/cli/tests.TestAskJSONShapeAndDroppedIDs`, `internal/cli/tests.TestAskModelUnavailable`, `internal/cli/tests.TestAskChangesNothing`, `internal/platform/tests.TestRunnerPathAndStdin`.
