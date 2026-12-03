# Evals for `macdoc ask`

A dev-only tool ([ADR 0021](../docs/decisions/0021-ask-eval-suite.md)). It is not shipped and `macdoc` doesn't know about it.
The full guide (how to test it, and how to add cases, fixtures, categories, checks and recordings) is [docs/evals/ask-evals.md](../docs/evals/ask-evals.md).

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

## Paths and checks

The paths a question can take are in [routing.md](../docs/architecture/on-device-ai/routing.md); every case and the checks each answer is graded on are in [edge-cases.md](../docs/evals/edge-cases.md). A case may carry `known_limitation`: behavior recorded as it is today, not as it should be.

## After a macOS update

Run `make eval`, keep the JSON under `evals/results/`, and compare the per-category pass rates.
