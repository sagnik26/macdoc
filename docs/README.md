# macdoc documentation

Start with the [README](../README.md) to install and use macdoc. This folder is for understanding how it works, why it works that way, and how to change it safely.

```mermaid
flowchart LR
    R["README<br/>install and use"] --> P["product/<br/>what it does"]
    P --> A["architecture/<br/>how it works"]
    A --> S["safety/<br/>what it must never do"]
    A --> D["adr/<br/>why it was decided"]
    S --> V["development/<br/>build, test, release"]
    D --> V
```

## product/: what macdoc does

| Doc | Read it for |
|---|---|
| [prd.md](product/prd.md) | the problem, users, goals and non-goals, requirements, what is left |
| [commands.md](product/commands.md) | every command and flag, with examples |
| [cli-ux.md](product/cli-ux.md) | how the terminal output and the dashboard behave, report mockups, the JSON contract |
| [design-system.md](product/design-system.md) | colors, type, components of the terminal UI |

## architecture/: how it works

| Doc | Read it for |
|---|---|
| [overview.md](architecture/overview.md) | the parts, the layers, the packages, where state lives, the rules the code relies on |
| [data-flow/scan.md](architecture/data-flow/scan.md) | how a scan crawls the disk and what it stores |
| [data-flow/suggestions.md](architecture/data-flow/suggestions.md) | how a scan becomes ranked, safety-checked suggestions |
| [data-flow/reclaim.md](architecture/data-flow/reclaim.md) | cleaning end to end: plan, confirmation, executor, audit |
| [data-flow/retire.md](architecture/data-flow/retire.md) | software discovery and deleting a program |
| [data-flow/diagnosis.md](architecture/data-flow/diagnosis.md) | health, slowness and live vitals from read-only probes |
| [data-flow/ask.md](architecture/data-flow/ask.md) | `macdoc ask`: routing, the on-device model, tools, validation |
| [data-flow/dashboard.md](architecture/data-flow/dashboard.md) | the dashboard's pages and how background work reaches the screen |
| [data-flow/storage.md](architecture/data-flow/storage.md) | the state folder, `state.db` tables, lifetimes, freshness |
| [ask-memory.md](architecture/ask-memory.md) | the `/ask` chat's short-term memory, with its limits |
| [mcp.md](architecture/mcp.md) | the MCP server for Claude: tools and hardening |

## safety/: what it must never do

| Doc | Read it for |
|---|---|
| [safety-model.md](safety/safety-model.md) | risk tiers, protected paths, the plan → confirm → re-check → execute lifecycle, quarantine, audit |
| [threat-model.md](safety/threat-model.md) | attacks and the tests that answer each one (checked by `make check`) |
| [recipe-catalog.md](safety/recipe-catalog.md) | every recipe, and what a new one needs |

## adr/: why it was decided

[adr/README.md](adr/README.md) lists all 23 decision records by area, with a graph of which ones change which.

## development/: build, test, release

| Doc | Read it for |
|---|---|
| [ask-evals.md](development/ask-evals.md) | running and extending the `ask` eval suite |
| [releasing.md](development/releasing.md) | cutting a release, signing, the install script and Homebrew |
| [experiments/](development/experiments/) | the experiments (S1–S6) behind measuring, testing and naming decisions |

Contributing rules are in [CONTRIBUTING.md](../CONTRIBUTING.md); the rules for AI agents are in [AGENTS.md](../AGENTS.md).
