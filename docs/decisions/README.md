# Decisions

The architecture decision records (ADRs) of macdoc: one file per decision, numbered, never rewritten.

Short records of decisions that shape macdoc, written so that someone who was not there can see what was decided, why, and what it costs. How the decisions fit together in the running code is in the [architecture overview](../architecture/architecture.md) and its [data flows](../architecture/data-flow/).

An accepted record is changed only by a new record that supersedes it. `scripts/threats.sh` checks that every test a record names still exists.

## By area

| Area | Records |
|---|---|
| **Safety foundations**: who may change what, and how | [0001](0001-terminal-only-approval.md) terminal-only approval · [0002](0002-ids-not-paths.md) IDs, never paths · [0003](0003-executor-is-the-only-mutator.md) the executor is the only mutator · [0004](0004-delete-right-after-the-quarantine-move.md) delete right after the quarantine move |
| **Measuring**: what a number means | [0005](0005-size-by-allocated-blocks.md) sizes from allocated blocks |
| **Code layout and UI** | [0006](0006-tests-in-a-tests-folder.md) tests in a `tests/` folder · [0016](0016-charm-v2-and-terminal-palette.md) Charm v2 and the palette |
| **Software and apps** | [0007](0007-discovered-software-is-advisory.md) discovered software is advisory · [0008](0008-app-leftovers-use-the-normal-removal-path.md) app leftovers use the normal path · [0010](0010-slimming-universal-apps.md) slimming is report-only · [0011](0011-app-bundles-and-support-folders.md) app bundles and support folders · [0017](0017-retire-deletes-by-program.md) Retire deletes by program |
| **Commands and cleaning** | [0012](0012-five-commands.md) five commands · [0013](0013-reclaim-cleans-on-enter.md) reclaim cleans on Enter · [0014](0014-reclaim-system-cleanup.md) system locations, `.DS_Store`, `--yes` · [0015](0015-no-refresh-plan-apply-mcp-plans.md) no `refresh`, `apply` or MCP plans · [0018](0018-reclaim-lists-and-asks.md) `/reclaim` lists and asks |
| **`macdoc ask`** | [0019](0019-ask-uses-a-swift-helper.md) the Swift helper · [0020](0020-ask-tools.md) four read-only tools · [0021](0021-ask-eval-suite.md) the eval suite · [0022](0022-ask-memory.md) chat memory · [0023](0023-ask-rescans-when-stale.md) rescan after 12 hours · [0024](0024-ask-routes-first-and-small-talk.md) route first, small talk |

## How records change each other

An arrow points from a record to the later one that changed it (amended, extended, superseded or retired it). Each record's Status line says exactly how.

```mermaid
flowchart LR
    A12[0012] --> A13[0013]
    A12 --> A15[0015] --> A18[0018]
    A01[0001] --> A14[0014] --> A18
    A07[0007] --> A17[0017]
    A11[0011] --> A17
    A19[0019] --> A20[0020] --> A21[0021]
    A20 --> A22[0022]
    A19 --> A23[0023] --> A24[0024]
    A19 --> A24
```

## All records

Records keep the command names they were written with; [0012](0012-five-commands.md) maps the old `doctor …` names to today's commands. Record 0009 (privileged maintenance steps) was removed: its code is gone and its `sudo` rules live in 0014.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-terminal-only-approval.md) | Only a person at a real terminal approves a removal | Accepted |
| [0002](0002-ids-not-paths.md) | Plans and tools take opportunity IDs, never paths | Accepted |
| [0003](0003-executor-is-the-only-mutator.md) | Only `internal/executor` may change files or run mutating commands | Accepted |
| [0004](0004-delete-right-after-the-quarantine-move.md) | A quarantine move is deleted right away so the space is freed | Accepted (owner decision, 2026-10-28) |
| [0005](0005-size-by-allocated-blocks.md) | Sizes come from allocated blocks (`st_blocks`); APFS clones are measured by private size | Accepted (owner decision, 2026-11-06); implemented in three stages |
| [0006](0006-tests-in-a-tests-folder.md) | Each package keeps its tests in `internal/<pkg>/tests/` | Accepted; layout under review |
| [0007](0007-discovered-software-is-advisory.md) | Discovered software is advisory until a recipe matches it | Accepted (owner decision, 2026-11-13) |
| [0008](0008-app-leftovers-use-the-normal-removal-path.md) | Removing an app's leftover data uses the normal removal path | Accepted (owner decision, 2026-11-14); implemented; the `/Applications` and Application Support parts were decided in 0011 |
| [0010](0010-slimming-universal-apps.md) | macdoc reports slimmable universal apps and never removes slices or re-signs apps | Accepted (experiment S6, 2026-11-14) |
| [0011](0011-app-bundles-and-support-folders.md) | App bundles directly in `/Applications` and Application Support leftovers may be moved, through one exact pattern and RISKY recipes | Accepted (owner decision, 2026-11-14) |
| [0012](0012-five-commands.md) | The CLI is bare `macdoc` plus five commands that each answer one question (`reclaim`, `retire`, `explore`, `vitals`, `scan`); `doctor` and `plan` are removed | Accepted (owner decision, 2026-11-14); implemented; `refresh` and `apply` later removed by 0015 |
| [0013](0013-reclaim-cleans-on-enter.md) | `macdoc reclaim` cleans SAFE items after a single Enter at a real terminal; elsewhere it only lists; RISKY, administrator and Claude-origin items keep their own confirmations | Accepted (owner decision, 2026-11-16) |
| [0014](0014-reclaim-system-cleanup.md) | `reclaim` may clean named system locations, sweep `.DS_Store` and run with `--yes`, under named limits | Accepted (owner decision, 2026-11-18); all five clauses implemented |
| [0015](0015-no-refresh-plan-apply-mcp-plans.md) | No `refresh`, no `apply` or `/plan`, no MCP plan tools: macdoc cleans after asking, or only suggests | Accepted (owner decision, 2026-11-24); implemented |
| [0016](0016-charm-v2-and-terminal-palette.md) | The terminal UI moves to Charm v2 with its own palette; the Suggestions table and the tier picker stay custom | Accepted (owner decision, 2026-11-24); implemented |
| [0017](0017-retire-deletes-by-program.md) | The Retire tab deletes an installed program (its app and data folders) on Delete or Cancel, with no recipe shown and no typed code | Accepted (owner decision, 2026-11-24); implemented |
| [0018](0018-reclaim-lists-and-asks.md) | The dashboard's `/reclaim` lists what it found and removes only what the person selects and confirms | Accepted (owner decision, 2026-11-30); implemented |
| [0019](0019-ask-uses-a-swift-helper.md) | `macdoc ask` answers with Apple's on-device model through a small Swift helper; it only advises, and every ID it names is checked against macdoc's own suggestions | Accepted; implemented |
| [0020](0020-ask-tools.md) | `macdoc ask` may use four read-only lookups (a suggestion, projects, memory, growth) while it answers; arguments are checked, results cleaned, calls capped | Accepted; implemented |
| [0021](0021-ask-eval-suite.md) | A dev-only eval suite for `macdoc ask`: fixture Macs, a trace of each answer, recorded helper conversations, and a live runner with a scorecard by category | Accepted; implemented |
| [0022](0022-ask-memory.md) | The `/ask` chat remembers its last few answered questions (RAM only, cleared on quit, on a new scan and after 12 hours) so follow-ups like "why?" and "the second one" work | Accepted; implemented |
| [0023](0023-ask-rescans-when-stale.md) | `macdoc ask` scans again first when the stored scan is over 12 hours old (the scan's time to live), and says so; a failed scan falls back to the old data with a warning | Accepted; implemented; point 2 amended by 0024 |
| [0024](0024-ask-routes-first-and-small-talk.md) | `macdoc ask` routes a message before it reads anything; small talk goes to a separate chat mode (Dr. Mac, no data, no tools) and skips the scan, suggestions and disk check | Accepted; implemented |
| [0025](0025-mcp-cleans-after-the-person-approves.md) | Claude can clean SAFE and CAUTION items over MCP when the person turns MCP cleanup on (dashboard MCP page or `macdoc config`) and approves each cleanup in a dialog the server shows; no dialog, no cleanup | Accepted (owner decision, 2026-12-05); implemented; amends 0001 and 0015 §3 |
