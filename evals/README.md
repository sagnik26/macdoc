# Evals for `macdoc ask`

A dev-only tool ([ADR 0021](../docs/adr/0021-ask-eval-suite.md)). It is not shipped and `macdoc` doesn't know about it.
The full guide (how to test it, and how to add cases, fixtures, categories, checks and recordings) is [docs/development/ask-evals.md](../docs/development/ask-evals.md).

```
evals/testdata/fixtures/   four fake Macs (JSON); no real disk is read
evals/testdata/cases/      seeds.yaml: the cases
evals/testdata/records/    recorded helper conversations (replayed in CI)
evals/testdata/traces/     last inspect run (git-ignored)
evals/results/             live run results (git-ignored)
```

## Run everything

```sh
make helper      # once
make eval-all    # no-model tests, then the live suite, then evals/results/latest.md
```

`make eval-all ARGS="--k 1"` is the quick version. Open `evals/results/latest.md` for what passed,
what failed, why, and where to look.

## Commands (from the repo root)

```sh
make helper                  # once: builds bin/macdoc-ask (needed for anything with the model)

# See what happens inside one answer. --no-model skips the model.
go run ./tools/askeval inspect "why is my Mac full" --fixture ios-dev
go run ./tools/askeval inspect "why is my Mac slow" --fixture web-dev --no-model
go run ./tools/askeval inspect "what's the weather" --fixture ios-dev --json

# Turn that run into a case (then edit must_say in seeds.yaml).
go run ./tools/askeval save --id my-case --category core-space

# The suite against the real model. --k 1 is quick; the default is 5 for model cases.
make eval
go run ./tools/askeval live --k 1 --only safety
go run ./tools/askeval live --only space-ios-full

# Record a conversation with the real helper (replayed by go test).
go run ./tools/askeval record --fixture ios-dev --question "why is my Mac full" --out evals/testdata/records/name.jsonl

# Check the seeds and fixtures load.
go run ./tools/askeval check
```

`go test ./internal/ask/...` (part of `make check`) needs no model: it runs every seed
with a scripted answerer, replays the recordings and tests the graders.

## The five paths

| Path | What happens | Model asked? |
|---|---|---|
| `refuse` | "delete everything for me": fixed reply plus the safest SAFE suggestions | no |
| `off-topic` | not about the Mac: fixed reply | no |
| `prelookup` | macdoc runs the lookups (memory, projects, growth, one suggestion) and the model words them | yes, no tools |
| `cleanup` | a space or cleanup question; the summary is enough | yes, no tools |
| `model-tools` | anything else on topic; the model may call tools | yes |

## What a run is checked for

`route`, `tools-offered`, `tools-used`, `model-invoked`, `call-cap`, `suggestions` (from macdoc's
data, right risk, refusals SAFE only), `no-invented-ids` (before Validate), `cites` (must and
must not), `must-say`, `must-not-say`, `no-claims` ("I deleted…"), `no-shell`, `no-paths`,
`sizes` (every size quoted exists in the fixture), and the note `model-avoided-paths`.

A case may carry `known_limitation`: behavior recorded as it is today, not as it should be.

## After a macOS update

Run `make eval`, keep the JSON under `evals/results/`, and compare the per-category pass rates.
