# 0015: No `refresh`, no `apply` or `/plan`, and no MCP plan tools: macdoc cleans after asking, or only suggests

**Status:** Accepted (owner decision, 2026-11-24). Implemented. It removed `refresh` and `apply` from the command set of [ADR 0012](0012-five-commands.md) and retired the earlier record on privileged maintenance steps (0009, since removed; its `sudo` rules live in [ADR 0014](0014-reclaim-system-cleanup.md)). Amended by [ADR 0018](0018-reclaim-lists-and-asks.md): the dashboard's `/reclaim` asks before it removes. §3 amended by [ADR 0025](0025-mcp-cleans-after-the-person-approves.md): while the person has MCP cleanup on, `clean_opportunities` cleans SAFE and CAUTION items after the person approves a dialog. **Recorded in:** `internal/cli`, `internal/mcp`, `internal/recipes/catalog`, `internal/executor/privileged.go`, `AGENTS.md`, `docs/safety/safety-model.md`.

## Context

macdoc had three ways to get a cleanup done: `reclaim`, the dashboard's Enter on a suggestion, and a separate plan-then-apply path (`macdoc apply`, `/plan`, `/apply`, the `p` and `a` keys, a plan overlay, and the MCP tools `create_cleanup_plan` and `get_plan`). Next to them sat `refresh`, a page of maintenance steps (flush DNS, free memory, reset Quick Look) that free no space and need a password. People found the extra path and the refresh page confusing.

## Decision

1. **`refresh` is removed:** the command, the `/refresh` page, the welcome-screen entry, the `maintenance.*` recipes and detector, the `on_request` and `privileged` recipe fields, the privileged-command allow-list and the executor's native privileged path.
2. **`macdoc apply`, `/plan`, `/apply`, the `p` and `a` keys and the plan overlay are removed.** A plan still exists inside every removal: it is sealed, verified and re-checked by the executor, because that is how the safety checks run (ADR 0002, 0003). It is no longer something a person or an assistant creates, lists or applies by name.
3. **The MCP server loses `create_cleanup_plan` and `get_plan`.** Claude can diagnose and suggest; the person cleans with `macdoc reclaim` or the dashboard. The tool list stays pinned by `internal/mcp/tests.TestToolList`.
4. **`sudo` stays, for one thing.** `internal/executor/privileged.go` runs the fixed commands of the `system` method only, under the rules in ADR 0014: a real terminal, no sandbox, the password asked by the system, `sudo -k` after, never `sudo -S`, never from a Claude plan, its own y/N for each item.
5. **RISKY items are confirmed one by one.** In `macdoc reclaim` each asks y/N and then the plan's code is typed; in the dashboard each RISKY item's ID is typed. They are never part of a no-prompt run.

## Consequences

- One fewer way to delete, and no administrator step outside system cleanup. The surface that can reach root is smaller than before.
- The Claude-origin plan guards in the planner and executor stay as defense in depth, although no tool can now create such a plan.
- `macdoc reclaim --tier safe|caution --yes` is the only cleaner with no prompt (ADR 0014 §5). The dashboard always asks (ADR 0018).
- The JSON schemas `apply`, `apply-list`, `apply-show` and `refresh` are deleted. This was a breaking change for anyone who scripted them.

## Tests

`internal/cli/tests.TestCommandSet`, `internal/mcp/tests.TestToolList`, `internal/mcp/tests.TestRedteamHeldToolsDontTouchTheMac`, `tools/forbidcheck/check/tests.TestSudoOnlyInThePrivilegedFile`.
