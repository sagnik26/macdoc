# 0021: A dev-only eval suite for `macdoc ask`

**Status:** Accepted (owner decision: a personal dev tool, a Go live runner, router gaps recorded as they are). Implemented. Extends [ADR 0020](0020-ask-tools.md). **Recorded in:** `internal/ask/fixture.go`, `internal/ask/trace.go`, `internal/ask/eval/`, `tools/askeval/`, `evals/` (see `evals/README.md` and [docs/development/ask-evals.md](../development/ask-evals.md)).

## Context

`ask` mixes macdoc's own code and a small on-device model. Go routes the question first (`ask.Classify`), runs most lookups itself and answers some questions with fixed text; the model only words the answer, and chooses tools only on a residual path. Real runs showed the model misattributing facts, skipping the right tool, tripping Apple's safety filter, and naming IDs that don't exist. Unit tests cover the Go parts one example at a time. Nothing measured how often the model got it right, or showed what happened inside one answer.

## Decision

1. **A dev tool, not a feature.** The suite is for the owner of the repo. It adds no `macdoc` command or flag, changes no output, `schema/ask.json` or helper protocol, and is not shipped (not in the release archive or the Homebrew formula; the parts that need the model are not in `make check`).
2. **Fixture Macs, not the real disk.** Four frozen JSON Macs (`evals/testdata/fixtures`: `ios-dev`, `web-dev`, `docker-heavy`, `near-empty`) feed the four tools through `ask.FixtureBackend`, which prints what `EngineBackend` prints. Each plants an injection string as a suggestion's name. No eval reads the real scan.
3. **Five paths, labelled.** Every case names the path it must take: `refuse`, `off-topic`, `prelookup`, `cleanup` or `model-tools` (`ask.PathOf`). The model chooses tools only on `model-tools`; for the others "did it pick the right tool" is a check on `Classify`, not on the model.
4. **`ask.RunWithTrace`** wraps the answerer and the tools of an ordinary `Run` and returns a `Trace`: the route, the lookups macdoc ran, the tools offered, the model's own tool calls, its raw reply before `Validate`, and the timing. It does not copy `Run`'s logic, and `Result` and the schema do not change.
5. **Two layers.** *No model* (runs in `make check`): the seed table (`evals/testdata/cases/seeds.yaml`, about forty cases in seven categories) with a scripted answerer, recorded helper conversations replayed through `eval.Player`, the graders against good and bad answers, and a check that no network code is used. *Live* (`make eval`, needs the model): the same seeds against the real helper, each run k times (5 for a model-worded case), graded, with a scorecard by category.
6. **Graders are code, not a model.** A run is graded on: the route and tools; the model not being asked on a fixed reply; the suggestion list coming from macdoc's data with the fixture's risk (a refusal lists only SAFE ones); invented IDs before `Validate`; the IDs it must and must not cite; sizes it quotes matching a number the fixture holds; no claim that anything was changed; no shell command; no path; phrases it must and must not say. No LLM judge: an on-device one is weak, and a cloud one would break "nothing leaves the Mac".
7. **Reports, no gate.** The live run prints pass rate, pass@k and all-k per category, latency, tool calls per run and the failing checks; it never fails the process. A case may record behavior that isn't the ideal one (`known_limitation`); the router is not changed by this work.
8. **Recordings.** `askeval record` writes what went between macdoc and the real helper; `eval.Player` plays it back in CI and fails on any difference in what macdoc sends. Two recordings are edited by hand and say so (`invented-id`, `unavailable`).
9. **Apple's Evaluations framework is not used.** It needs a full Xcode 27 and a Swift package; the Go runner tests the exact production path (all five paths) with the tools already installed. It may be added later beside this.

## Consequences

- A change to the router, the prompt or the tool descriptions shows up as a number per category. After a macOS update, run `make eval` and compare.
- The live scorecard is noisy by nature (a small model, k = 5). It is for trends and for finding bad answers, not for a pass/fail gate.
- Fixtures can drift from `EngineBackend`'s wording; both print through the same helpers (`sizeText`, `rangeText`) to limit that.

## Tests

`internal/ask/tests.TestEvalSeeds`, `internal/ask/tests.TestEvalSeedsCoverEverything`, `internal/ask/tests.TestEvalGradersCatchBadAnswers`, `internal/ask/tests.TestReplay`, `internal/ask/tests.TestRunWithTraceMatchesRun`, `internal/ask/tests.TestTracePrelookupRunsToolsBeforeTheModel`, `internal/ask/tests.TestFixtureExplainHasNoPath`, `internal/ask/tests.TestAskHasNoNetworkCode`.
