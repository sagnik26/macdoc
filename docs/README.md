# macdoc documentation

Start with the [README](../README.md) to install and use macdoc. This folder is for understanding how it works, why it works that way, and how to change it safely.

```mermaid
flowchart LR
    R["README<br/>install and use"] --> P["product/<br/>what it does"]
    P --> A["architecture/<br/>how it works"]
    A --> S["safety/<br/>what it must never do"]
    A --> D["decisions/<br/>why it was decided"]
    A --> E["evals/<br/>testing ask"]
    S --> X["experiments/<br/>the evidence"]
    D --> X
    R --> L["release/<br/>shipping"]
```

## product/: what macdoc does

| Doc | Read it for |
|---|---|
| [prd.md](product/prd.md) | the problem, users, goals and non-goals, requirements, what is left |
| [commands.md](product/commands.md) | every command and flag, with examples |
| [cli-ux.md](product/cli-ux.md) | how the terminal output and the dashboard behave, report mockups, the JSON contract |
| [design-system.md](product/design-system.md) | colors, type, components of the terminal UI |

## architecture/: how it works

Start at **[architecture/architecture.md](architecture/architecture.md)**: the architecture of the whole project in one place. It links to:

- [architecture/data-flow/](architecture/data-flow/): one doc per flow: [scan](architecture/data-flow/scan.md), [suggestions](architecture/data-flow/suggestions.md), [reclaim](architecture/data-flow/reclaim.md), [retire](architecture/data-flow/retire.md), [diagnosis](architecture/data-flow/diagnosis.md), [ask](architecture/data-flow/ask.md), [dashboard](architecture/data-flow/dashboard.md), [storage](architecture/data-flow/storage.md)
- [architecture/on-device-ai/](architecture/on-device-ai/on-device-ai.md): the on-device AI behind `macdoc ask`: the model and helper, routing, context and tools, chat memory, and the improvement plan
- [architecture/mcp.md](architecture/mcp.md): the MCP server for Claude

## safety/: what it must never do

| Doc | Read it for |
|---|---|
| [safety-model.md](safety/safety-model.md) | risk tiers, protected paths, the plan → confirm → re-check → execute lifecycle, quarantine, audit |
| [threat-model.md](safety/threat-model.md) | attacks and the tests that answer each one (checked by `make check`) |
| [recipe-catalog.md](safety/recipe-catalog.md) | every recipe, and what a new one needs |

## decisions/: why it was decided

[decisions/README.md](decisions/README.md) lists all 22 decision records (ADRs, architecture decision records) by area, with a graph of which ones change which.

## evals/: testing `macdoc ask`

[evals/ask-evals.md](evals/ask-evals.md): running the eval suite, fixing what failed, and adding cases; [evals/edge-cases.md](evals/edge-cases.md) lists every case by category.

## experiments/: the evidence behind decisions

[experiments/](experiments/): the experiments (S1–S6) that ADRs 0005, 0006 and 0010, the threat model and some tests rely on: APFS sizes, mutation testing, test-only exports, the scan index, file naming, slimming universal apps.

## release/: shipping macdoc

[release/releasing.md](release/releasing.md): cutting a release, signing and notarization, the install script and Homebrew.

Contributing rules are in [CONTRIBUTING.md](../CONTRIBUTING.md); the rules for AI agents are in [AGENTS.md](../AGENTS.md).
