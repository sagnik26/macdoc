# Architecture decision records

Short records of decisions that shape macdoc, written so that someone who was not there can see what was decided, why, and what it costs. How the decisions fit together in the running code is in the [architecture overview](../architecture/overview.md) and its [data flows](../architecture/data-flow/).

An accepted record is changed only by a new record that supersedes it. `scripts/threats.sh` checks that every test a record names still exists.

## By area

| Area | Records |
|---|---|
| **Safety foundations**: who may change what, and how | [0001](0001-terminal-only-approval.md) terminal-only approval · [0002](0002-ids-not-paths.md) IDs, never paths · [0003](0003-executor-is-the-only-mutator.md) the executor is the only mutator · [0004](0004-delete-right-after-the-quarantine-move.md) delete right after the quarantine move |
| **Measuring**: what a number means | [0005](0005-size-by-allocated-blocks.md) sizes from allocated blocks |
| **Code layout and UI** | [0006](0006-tests-in-a-tests-folder.md) tests in a `tests/` folder · [0016](0016-charm-v2-and-terminal-palette.md) Charm v2 and the palette |
| **Software and apps** | [0007](0007-discovered-software-is-advisory.md) discovered software is advisory · [0008](0008-app-leftovers-use-the-normal-removal-path.md) app leftovers use the normal path · [0010](0010-slimming-universal-apps.md) slimming is report-only · [0011](0011-app-bundles-and-support-folders.md) app bundles and support folders · [0017](0017-retire-deletes-by-program.md) Retire deletes by program |
| **Commands and cleaning** | [0012](0012-five-commands-and-one-apply.md) five commands · [0013](0013-reclaim-cleans-on-enter.md) reclaim cleans on Enter · [0014](0014-reclaim-system-cleanup.md) system locations, `.DS_Store`, `--yes` · [0015](0015-no-refresh-plan-apply-mcp-plans.md) no `refresh`, `apply` or MCP plans · [0018](0018-reclaim-lists-and-asks.md) `/reclaim` lists and asks |
| **Privileged steps** | [0009](0009-privileged-maintenance-steps.md) (retired) → [0014](0014-reclaim-system-cleanup.md) |
| **`macdoc ask`** | [0019](0019-ask-uses-a-swift-helper.md) the Swift helper · [0020](0020-ask-tools.md) four read-only tools · [0021](0021-ask-eval-suite.md) the eval suite · [0022](0022-ask-memory.md) chat memory · [0023](0023-ask-rescans-when-stale.md) rescan after 12 hours |

## How records change each other

```mermaid
flowchart LR
    A0001["0001 terminal-only<br/>approval"] -->|"amended for reclaim<br/>(--yes) by"| A0014["0014 system cleanup,<br/>.DS_Store, --yes"]
    A0008["0008 app leftovers"] -->|"parts superseded by"| A0011["0011 app bundles,<br/>support folders"]
    A0009["0009 privileged steps<br/>(retired)"] -->|"sudo rules moved to"| A0014
    A0009 -->|"retired by"| A0015["0015 no refresh / apply /<br/>MCP plans"]
    A0012["0012 five commands<br/>+ apply"] -->|"typed code relaxed by"| A0013["0013 reclaim cleans<br/>on Enter"]
    A0012 -->|"refresh, apply<br/>removed by"| A0015
    A0014 -->|"dashboard part<br/>replaced by"| A0018["0018 /reclaim lists<br/>and asks"]
    A0015 -->|"amended by"| A0018
    A0007["0007 software is<br/>advisory"] -->|"Retire part<br/>superseded by"| A0017["0017 Retire deletes<br/>by program"]
    A0011 -->|"typed code for Retire<br/>superseded by"| A0017
    A0019["0019 ask helper"] -->|"extended by"| A0020["0020 ask tools"]
    A0020 -->|"extended by"| A0021["0021 eval suite"]
    A0020 -->|"extended by"| A0022["0022 chat memory"]
    A0019 -->|"point 1 amended by"| A0023["0023 rescan after 12 h"]
```

## All records

Each record keeps the command names it was written with; [0012](0012-five-commands-and-one-apply.md) §7 maps the old names.

| ADR | Decision | Status |
|---|---|---|
| [0001](0001-terminal-only-approval.md) | Only a person at a real terminal approves a removal | Accepted |
| [0002](0002-ids-not-paths.md) | Plans and tools take opportunity IDs, never paths | Accepted |
| [0003](0003-executor-is-the-only-mutator.md) | Only `internal/executor` may change files or run mutating commands | Accepted |
| [0004](0004-delete-right-after-the-quarantine-move.md) | A quarantine move is deleted right away so the space is freed | Accepted (owner decision, 2026-10-28) |
| [0005](0005-size-by-allocated-blocks.md) | Sizes come from allocated blocks (`st_blocks`) | **Under review**: see S1 |
| [0006](0006-tests-in-a-tests-folder.md) | Each package keeps its tests in `internal/<pkg>/tests/` | Accepted; layout under review |
| [0007](0007-discovered-software-is-advisory.md) | Discovered software is advisory until a recipe matches it | Accepted (owner decision, 2026-11-13) |
| [0008](0008-app-leftovers-use-the-normal-removal-path.md) | Removing an app's leftover data uses the normal removal path | Accepted (owner decision, 2026-11-14); partly implemented |
| [0009](0009-privileged-maintenance-steps.md) | Privileged maintenance steps run only through the OS password prompt, from an exact allow-list | **Retired** by 0014 and 0015 (2026-11-24) |
| [0010](0010-slimming-universal-apps.md) | macdoc reports slimmable universal apps and never removes slices or re-signs apps | Accepted (experiment S6, 2026-11-14) |
| [0011](0011-app-bundles-and-support-folders.md) | App bundles directly in `/Applications` and Application Support leftovers may be moved, through one exact pattern and RISKY recipes | Accepted (owner decision, 2026-11-14) |
| [0012](0012-five-commands-and-one-apply.md) | The CLI is bare `macdoc` plus `reclaim`, `retire`, `refresh`, `explore`, `vitals` and `scan`, with one `apply` that plans, confirms and applies; `doctor` and `plan` are removed | Accepted (owner decision, 2026-11-14); `refresh` and `apply` removed by 0015 |
| [0013](0013-reclaim-cleans-on-enter.md) | `macdoc reclaim` cleans SAFE items after a single Enter at a real terminal; elsewhere it only lists; RISKY, administrator and Claude-origin items keep their own confirmations | Accepted (owner decision, 2026-11-16) |
| [0014](0014-reclaim-system-cleanup.md) | `reclaim` may clean named system locations, sweep `.DS_Store` and run with `--yes`, under named limits | Accepted (owner decision, 2026-11-18); all five clauses implemented |
| [0015](0015-no-refresh-plan-apply-mcp-plans.md) | No `refresh`, no `apply` or `/plan`, no MCP plan tools: macdoc cleans on its own, asks, or only suggests | Accepted (owner decision, 2026-11-24); implemented |
| [0016](0016-charm-v2-and-terminal-palette.md) | The terminal UI moves to Charm v2 with its own palette; the Suggestions table and the tier picker stay custom | Accepted (owner decision, 2026-11-24); implemented |
| [0017](0017-retire-deletes-by-program.md) | The Retire tab deletes an installed program (its app and data folders) on Delete or Cancel, with no recipe shown and no typed code | Accepted (owner decision, 2026-11-24); implemented |
| [0018](0018-reclaim-lists-and-asks.md) | The dashboard's `/reclaim` lists what it found and removes only what the person selects and confirms | Accepted (owner decision, 2026-11-30); implemented |
| [0019](0019-ask-uses-a-swift-helper.md) | `macdoc ask` answers with Apple's on-device model through a small Swift helper; it only advises, and every ID it names is checked against macdoc's own suggestions | Accepted; implemented |
| [0020](0020-ask-tools.md) | `macdoc ask` may use four read-only lookups (a suggestion, projects, memory, growth) while it answers; arguments are checked, results cleaned, calls capped | Accepted; implemented |
| [0021](0021-ask-eval-suite.md) | A dev-only eval suite for `macdoc ask`: fixture Macs, a trace of each answer, recorded helper conversations, and a live runner with a scorecard by category | Accepted; implemented |
| [0022](0022-ask-memory.md) | The `/ask` chat remembers its last few answered questions (RAM only, cleared on quit and on a new scan) so follow-ups like "why?" and "the second one" work | Accepted; implemented |
| [0023](0023-ask-rescans-when-stale.md) | `macdoc ask` scans again first when the stored scan is over 12 hours old (the scan's time to live), and says so; a failed scan falls back to the old data with a warning | Accepted; implemented |
