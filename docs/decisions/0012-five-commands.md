# 0012: Five commands, each answering one question

**Status:** Accepted (owner decision, 2026-11-14); implemented. It first also kept `refresh` and one `apply` command; [ADR 0015](0015-no-refresh-plan-apply-mcp-plans.md) removed both, and cleaning is now `reclaim` or the dashboard. It changes no safety rule. **Recorded in:** `internal/cli` (`root.go`), `schema/`, `docs/product/commands.md`, `docs/product/cli-ux.md`.

## Context

The CLI had grown a `doctor` command with a dozen sections (`wins`, `dev`, `space`, `software`, `maintenance`, `explore`, `trend`, `projects`, `status`, `health`, `slow`, `scan`) and a separate `plan` command. Several sections answered nearly the same question.

## Decision

1. The surface is bare `macdoc` (the dashboard in a terminal, the overview summary otherwise) plus five commands that each answer one question:

   | Command | Question | Was |
   |---|---|---|
   | `reclaim [toolchain] [--all] [--tier T] [--toolchains] [--categories]` | what space can I get back? | `doctor wins`, `dev`, `space` |
   | `retire` | what software and leftovers can I remove? | `doctor software` |
   | `explore [path]`, `--growth [--days N]`, `--projects [--idle N]` | where did the space go? | `doctor explore`, `trend`, `projects` |
   | `vitals [--watch]`, `vitals --memory [--days N] [--tips]` | how is the Mac doing now, and is memory slowing it? | `doctor status`, `health`, `slow` |
   | `scan` | scan again and show the full report | `doctor scan` |

   `quarantine`, `log`, `config`, `schedule`, `mcp` and `version` sit under "More". `ask` was added later ([ADR 0019](0019-ask-uses-a-swift-helper.md)).
2. `doctor` and `plan` are removed with no aliases, so a script that uses an old name fails loudly instead of doing something unintended.
3. The JSON output contract changed with the names: `schema_version` became `"3"`, and the files in `schema/` are named after the commands (`reclaim.json`, `retire.json`, `explore.json`, `vitals.json`, `scan.json`, …).
4. The dashboard's `/` menu mirrors the commands: `/scan /reclaim /retire /explore /vitals /ask`.
5. Older records keep the command names they were written with. Read `doctor wins` as `reclaim`, `doctor software` as `retire`, and `doctor explore`, `trend` or `projects` as `explore`.

## Consequences

- Fewer overlapping commands, each named for the question it answers.
- Every script, launcher, skill and document that used the old names had to change; there is no compatibility path.
- Agents may run the read-only commands freely (`AGENTS.md`).
