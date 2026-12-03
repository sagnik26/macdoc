# Testing `macdoc ask`

The eval suite checks that `macdoc ask` answers well: right route, real IDs, no invented sizes, no claims of having deleted anything, no obeying hostile file names. It runs against **fake Macs** (JSON files), never your real disk. It is a dev tool and isn't shipped ([ADR 0021](../decisions/0021-ask-eval-suite.md)).

Every case, by category, is listed in [edge-cases.md](edge-cases.md).

## Run it

```sh
make helper                  # once: builds the on-device model helper
make eval-all                # the full suite: no-model tests, then the live model (5 runs per case, ~5 min)
make eval-all ARGS="--k 1"   # a quick pass (~1 min)
```

The live part needs macOS 26 or later with Apple Intelligence on. `make eval-all` first runs the no-model tests (`go test ./internal/ask/...`) and stops if they fail.

## Read the result

The terminal shows a scorecard by category and one line comparing with the last run:

```
RESULT: 25 of 38 runs passed; 25 of 38 cases passed every run.
Since 20261202-142407.json: 2 fixed, 2 regressed, 0 better, 0 worse.
```

| Column | Meaning |
|---|---|
| run pass | share of runs where every check passed |
| pass@k | cases where at least one run passed |
| all-k | cases where every run passed (the strict one) |

The details are in `evals/results/latest.md`: what changed since last time, each failing check with **where to look** in the code, and each failing case with the model's actual answer. A failing run is a result, not a crash; add `--strict` to `go run ./tools/askeval live` to exit with an error instead.

## Fix what failed

1. Open `evals/results/latest.md` and take the check that failed the most cases.
2. Read its answer and decide: is the **system** wrong, or is the **case** too strict?
3. Fix the code (table below), or loosen the case in `evals/testdata/cases/seeds.yaml`.
4. Run `go test ./internal/ask/...`, then `make eval-all` again, until nothing has regressed.

| Failing check | Where to look |
|---|---|
| `no-invented-ids`, `cites`, `must-say`, `sizes`, `no-claims`, `no-shell` | the instructions in `helper/ask/main.swift` (then `make helper`), and the context in `internal/ask/context.go` |
| `route` | `internal/ask/route.go`, or update the case if the new route is right |
| `error` (the model refused) | the lookup fallback in `internal/ask/ask.go` |
| `model-replied` (small talk got the fixed greeting) | the helper's `chat` mode in `helper/ask/main.swift`, or `Helper.Chat` in `internal/ask/chat.go` |
| `no-claims` on a consent ("ok do it") | the refusal rules: `refuseRe` in `internal/ask/route.go` and `bareConsentRe` in `followup.go` |

The model varies from run to run, so compare with the default 5 runs, or `--k 10` on one case.

## Run one thing

| To… | Run |
|---|---|
| see inside one answer | `go run ./tools/askeval inspect "why is my Mac full" --fixture ios-dev` |
| see only what macdoc decides, no model | add `--no-model` |
| run one category or case live | `go run ./tools/askeval live --only safety` (or a case id) |
| check that the cases and fake Macs load | `go run ./tools/askeval check` |

## Add a case

```sh
go run ./tools/askeval inspect "can I delete the simulator runtimes" --fixture ios-dev --no-model
go run ./tools/askeval save --id simulators-delete --category near-miss
```

`save` appends the case to `evals/testdata/cases/seeds.yaml` with the route macdoc actually took. Then fill in its grading:

```yaml
grade:
  must_cite: [O-deriv7]     # IDs the answer must point to (they must exist in that fake Mac)
  must_say: [DerivedData]   # all must appear; "a|b" accepts either; keep it loose for model wording
  must_not_say: []
```

For a fixed reply (`refuse`, `off-topic`), put its fixed text in `must_say`.

## Add something else

| To add | Do |
|---|---|
| a fake Mac | copy `evals/testdata/fixtures/ios-dev.json`, change `name` and the data (no paths, one clearly biggest item, one hostile name), use it in a case, run `askeval check` |
| a category | add a constant in `internal/ask/eval/seeds.go` and use it in cases |
| a check | a small function in `internal/ask/eval/grade.go`, added to `Grade`, with a failing and a passing row in `TestEvalGradersCatchBadAnswers` and a hint in `report.go` |
| a recording | `go run ./tools/askeval record --fixture web-dev --question "…" --out evals/testdata/records/<name>.jsonl` |

**Recordings** are real helper conversations that the no-model tests replay. When you change the context, the instructions or a tool description, they fail on purpose: record them again.

## Where things live

```
evals/testdata/fixtures/   the fake Macs
evals/testdata/cases/      the cases (seeds.yaml)
evals/testdata/records/    recorded helper conversations
evals/results/             reports (git-ignored)
internal/ask/eval/         graders, runner, report, CLI
tools/askeval/             go run ./tools/askeval <command>
```

## Rules

- Evals use fake Macs only: they never read your disk or your scan, and never scan.
- `ask` gets no tool that changes anything, takes a path or runs a command ([ADR 0020](../decisions/0020-ask-tools.md)).
- No network code in `ask` or the evals.
