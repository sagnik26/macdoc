# 0001: Only a person at a real terminal approves a removal

**Status:** Accepted; implemented. **Recorded in:** `docs/safety/safety-model.md` §1 (4) and §4.2, `AGENTS.md` rule 3. Amended by [ADR 0014](0014-reclaim-system-cleanup.md) §5 for `macdoc reclaim` only: `--tier safe|caution --yes` moves SAFE and CAUTION items into quarantine with no prompt. Amended by [ADR 0025](0025-mcp-cleans-after-the-person-approves.md): while the person has MCP cleanup on, they approve an MCP cleanup of SAFE and CAUTION items in a dialog the server shows in the MCP client.

## Context

macdoc deletes files. The same engine is also exposed to Claude over MCP, and text on disk (file names) can try to steer an AI client. A removal that any program, script or model could confirm would make every other safeguard advisory.

## Decision

A removal needs a person at a real terminal: stdin and stdout must be a TTY (checked with `isatty`, so pipes and `/dev/null` are refused), in `macdoc reclaim` and in the dashboard alike.

- **`macdoc reclaim`** lists what it found, the person picks the risk types to clean, and one Enter on Clean confirms SAFE and CAUTION items ([ADR 0013](0013-reclaim-cleans-on-enter.md)). RISKY items ask y/N one by one, with a default of No, and then the plan's four-character code is typed.
- **The dashboard** removes only what the person ticks, after Enter in its confirmation box; each RISKY item's ID is typed first ([ADR 0018](0018-reclaim-lists-and-asks.md)).
- **Administrator items** ask their own y/N each ([ADR 0014](0014-reclaim-system-cleanup.md)).
- The only exception is `reclaim --tier safe|caution --yes`, which moves SAFE or CAUTION items into quarantine with no prompt (ADR 0014 §5). There is no other non-interactive path.

## Consequences

- macdoc can't be scripted into unattended cleanup beyond `--yes` for SAFE and CAUTION quarantine moves. Scheduled work (`macdoc schedule`) only scans.
- The MCP server has no tool that plans or removes ([ADR 0015](0015-no-refresh-plan-apply-mcp-plans.md)): Claude suggests, the person cleans.
- Approval has a cost: RISKY items take a confirmation each. The single Enter for SAFE and CAUTION items is a deliberate relaxation chosen by the owner.

## Tests

`internal/cli/tests.TestApplyNeedsATerminal`, `internal/cli/tests.TestApplyRiskyAsksPerItem`, `internal/mcp/tests.TestToolList`, `internal/cli/tests.TestTUIRemoveEnterTwice`.
