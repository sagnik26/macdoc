# AGENTS.md

Rules for AI coding agents working in this repository. People should read [CONTRIBUTING.md](CONTRIBUTING.md); this file is the short list of things an agent must not get wrong. macdoc deletes files on people's Macs, so a mistake here can lose someone's data.

## Never, on this machine

- Do not run `macdoc quarantine purge` or `restore`, or any native cleanup command (`brew cleanup`, `docker … prune`, `xcrun simctl delete`, `npm cache clean`, and the like), unless the user asks for it in this session.
- Read-only commands (`macdoc reclaim`, `retire`, `explore`, `vitals`, `scan`, `ask`, and bare `macdoc`, all without a terminal) are fine to run for real.
- Executor tests run only under `MACDOC_SANDBOX=<tmpdir>` with fixture trees from `t.TempDir()`. Never point an executor test at a real home directory.
- Never answer `macdoc reclaim`'s prompts (the "What do you want to clean?" question, ticking its boxes, and the Clean button or Enter that starts the cleanup), and never feed them input or a pseudo-terminal. Agents run `reclaim` without a terminal, where it only lists; the answer and Enter there are the person's approval (ADR 0013).
- Do not turn on MCP cleanup (`macdoc config mcp-write on`, the dashboard's MCP page, or `mcp_write` in `config.json`), and never call `clean_opportunities` against this machine. Only the person turns it on and approves a cleanup ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md)).
- Do not run `macdoc reclaim … --yes` on this machine: it cleans with no prompt. The dashboard asks before it removes (ADR 0018), and the answer there is the person's approval; never launch the dashboard and feed it keys or a pseudo-terminal. Do not run a system-location removal (a `system.*` recipe other than `system.ds_store`) either.
- Do not commit or push unless the user asks.

## The rules the code depends on

The docs are indexed in [docs/README.md](docs/README.md); how the code fits together is in [docs/architecture/architecture.md](docs/architecture/architecture.md). The reasoning is in [docs/safety/safety-model.md](docs/safety/safety-model.md), [docs/safety/threat-model.md](docs/safety/threat-model.md) and [docs/decisions/](docs/decisions/README.md). If a task seems to need breaking one, stop and ask.

1. Only `internal/executor` may delete, move or run mutating commands ([ADR 0003](docs/decisions/0003-executor-is-the-only-mutator.md)). `internal/mcp`, `internal/engine` and `internal/planner` must never import it. Never loosen the import and forbidden-call guards.
2. Plans and tools take opportunity IDs, never paths ([ADR 0002](docs/decisions/0002-ids-not-paths.md)). No command, flag or MCP tool may accept a path as a cleanup target.
3. Only a person at a real terminal approves a removal ([ADR 0001](docs/decisions/0001-terminal-only-approval.md)). Never add `--yes` or any non-interactive bypass anywhere but `macdoc reclaim --tier safe|caution --yes` (SAFE and CAUTION quarantine moves only, [ADR 0014](docs/decisions/0014-reclaim-system-cleanup.md) §5), and never let a plan Claude proposed skip per-item confirmation. The dashboard is not an exception: its `/reclaim` only lists until the person selects and confirms ([ADR 0018](docs/decisions/0018-reclaim-lists-and-asks.md)). The one other path is MCP cleanup ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md)): only while the person has it on, SAFE and CAUTION items only, and only after the person approves macdoc's dialog in the MCP client; never widen it, and never let Claude answer the dialog.
4. Every action comes from a recipe in `internal/recipes/catalog/*.yaml`. An item no recipe covers is advice-only. Native commands use a fixed argv from the recipe: no shell, no `--volumes`, no `docker system prune`. `sudo` appears only in `internal/executor/privileged.go`, never from a plan Claude proposed and never as `sudo -S`. An agent must never run a privileged item or any `sudo`. [ADR 0014](docs/decisions/0014-reclaim-system-cleanup.md) is the only way root is used: the `system` method for named system locations (`/Library/Caches`, logs, orphaned LaunchDaemons and helpers, interrupted Time Machine backups; `safety.CheckSystemTarget`): it runs only from `privileged.go`, with a command the executor builds, each with its own y/N, never from a Claude plan. An agent must never run one of those either.
   The one exception is the dashboard's Retire tab ([ADR 0017](docs/decisions/0017-retire-deletes-by-program.md)): Enter on a program, then Delete or Cancel, deletes its app bundle and its attributed data folders through one built-in `retire.program` entry (`planner.RetireRecipe`) that allows exactly those paths. It is dashboard-only at a real terminal, takes no path from the person, never runs from a Claude plan, `reclaim` or `--yes`, and the protected paths and every re-check still apply.
   `reclaim` never lists an installed app's bundle (`apps.user_bundle`, `apps.system_bundle`); those are for `retire` and the scan view. Removing an app's leftover data is a recipe like any other ([ADR 0008](docs/decisions/0008-app-leftovers-use-the-normal-removal-path.md)). Only `/Applications/<Name>.app` and Application Support leftovers are added, by RISKY recipes ([ADR 0011](docs/decisions/0011-app-bundles-and-support-folders.md)). If the installed-app list can't be read, offer nothing.
5. Re-validate every item immediately before acting. On a mismatch, skip and audit; never "fix up" a target.
6. Protected paths are never touched (`docs/safety/safety-model.md` §3). Configured protection can only add to the built-in list. The one exception is `/Applications/<Name>.app` one level down, through `safety.AppsPattern` and a RISKY quarantine recipe ([ADR 0011](docs/decisions/0011-app-bundles-and-support-folders.md)); never widen `safety.AppsPattern`. The other exception is the `.DS_Store` sweep (`system.ds_store`, method `sweep`): exact file name only, CAUTION, never in a Claude plan ([ADR 0014](docs/decisions/0014-reclaim-system-cleanup.md) §4).
7. Every number a person sees is measured, tool-reported, estimated or unknown. Never show unknown as zero.

## The MCP server

`macdoc mcp` lets Claude diagnose and **suggest**. It has no plan or apply tool ([ADR 0015](docs/decisions/0015-no-refresh-plan-apply-mcp-plans.md)): the person cleans from `macdoc reclaim` or the dashboard. The one exception is `clean_opportunities` ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md)): it exists only while the person has MCP cleanup on, takes IDs only, cleans SAFE and CAUTION items only, and runs only after the person approves macdoc's dialog (MCP elicitation); it reaches the executor only through the cleaner `internal/cli` gives the server. Do not add any other tool that plans, executes, accepts a path, or runs a command, and no tool that reads or changes the setting. The tool list is pinned by `internal/mcp/tests.TestToolList` (off) and `TestToolListWithMCPCleanup` (on).

## `macdoc ask`

`macdoc ask "<question>"` is read-only advice from Apple's on-device model through the `macdoc-ask` helper ([ADR 0019](docs/decisions/0019-ask-uses-a-swift-helper.md)). It must never plan, clean, accept a path or reach the executor, and every ID it shows must be checked against macdoc's own suggestions (`ask.Validate`). Its exit code 3 means the model is unavailable. The model may call exactly four read-only tools ([ADR 0020](docs/decisions/0020-ask-tools.md)): never add one that changes anything, takes a path or runs a command. The dashboard chat's short-term memory is RAM only ([ADR 0022](docs/decisions/0022-ask-memory.md)): never write it to disk. `ask` scans again first when the stored scan is over 12 hours old ([ADR 0023](docs/decisions/0023-ask-rescans-when-stale.md)): Go decides that from the scan's age, the model must never get a tool or a way to start a scan. Small talk goes to the helper's `chat` mode with the message only ([ADR 0024](docs/decisions/0024-ask-routes-first-and-small-talk.md)): never give that mode the context, a tool or any data about the Mac.

## Working here

- Go. Keep dependencies minimal and ask before adding one.
- Tests live in `internal/<pkg>/tests/` (`package tests`), not beside the code ([ADR 0006](docs/decisions/0006-tests-in-a-tests-folder.md)). Plain `go test -cover` reports 0% under this layout; use `make cover`.
- Name each file with one word that says what it does, with no underscores or joined words (`apply.go`, not `apply_cmd.go` or `applycmd.go`). A test file is the same word plus `_test`. A name with an underscore can be read by Go as a build constraint and silently dropped (`_linux.go`, `_arm64.go`); a single word never is.
- Every path-dependent function takes a home or root override so tests can use fixtures. External commands go through `platform.Runner`.
- A new recipe needs a positive test, a look-alike negative test and a precondition-failure test (`docs/safety/recipe-catalog.md` §3).
- A new exported name needs a doc comment that starts with its name. New code is held to the complexity limits in `.golangci.yml`.
- If code and a document disagree, stop and ask. Update the document in the same change when a design changes.

## Before finishing a change

`make check` passes (race tests, lint, import guard, forbidden-call guard, threat-model guard). If output changed, the JSON schema and its contract tests are updated: `go test ./internal/cli -run TestSchemasFrozen -update` is for additive changes only, and anything else bumps `schema_version`.
