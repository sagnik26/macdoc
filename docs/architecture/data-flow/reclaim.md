# Data flow: cleaning (reclaim)

> Part of [macdoc architecture](../architecture.md).

Every removal in macdoc, from the terminal or the dashboard, goes the same way: a fresh scan, the suggestions, the person's choice, a **sealed plan** made from suggestion IDs, a confirmation at a real terminal, and then `internal/executor`, which re-checks each item just before acting and writes the audit log. Nothing else in the code can delete, move or run a mutating command.

Code: `internal/cli/reclaim.go`, `reclaimflow.go`, `yes.go`, `apply.go` (`runApply`), `reclaimpick.go` and `removal.go` (dashboard); `internal/planner`; `internal/executor`.

## The three ways in

| Way in | What is confirmed | Record |
|---|---|---|
| `macdoc reclaim` at a terminal | the risk tiers to clean, then one Enter; a RISKY item asks y/N and the plan's code is typed | [ADR 0013](../../decisions/0013-reclaim-cleans-on-enter.md) |
| `macdoc reclaim --tier safe\|caution --yes` | nothing at run time; only SAFE or CAUTION items that are moved into quarantine | [ADR 0014](../../decisions/0014-reclaim-system-cleanup.md) §5 |
| Dashboard `/reclaim` and the Suggestions tab | the ticked items, then Enter in the confirmation box; each RISKY item's ID typed | [ADR 0018](../../decisions/0018-reclaim-lists-and-asks.md) |

Without a terminal, or with `--json`, `--quiet` or `--dry-run`, `reclaim` only lists.

## End to end

```mermaid
sequenceDiagram
    actor P as Person
    participant UI as reclaim / dashboard
    participant Pl as Planner
    participant Ex as Executor
    P->>UI: reclaim
    UI->>UI: fresh scan, list suggestions
    P->>UI: choose items
    UI->>Pl: suggestion IDs
    Pl-->>UI: sealed plan
    P->>UI: confirm
    UI->>Ex: apply the plan
    Ex->>Ex: re-check each item, act, audit
    Ex-->>P: what was freed
```

## The plan

A plan is the only input the executor accepts. It is built from suggestion IDs, never paths ([ADR 0002](../../decisions/0002-ids-not-paths.md)).

```mermaid
flowchart LR
    IDs["Suggestion IDs<br/>(O-xxxxxx)"] --> B[planner.Build]
    Pol[safety.Policy<br/>built-in + config] --> B
    Cat[recipe catalog] --> B
    B --> Items["Plan items: recipe, method,<br/>target, fingerprint (dev, inode),<br/>argv, preconditions, risk"]
    B --> Ref[Refused IDs, with reasons]
    Items --> Seal["Seal: SHA-256 hash,<br/>ID P-XXXX, expires in 30 min"]
    Seal --> F[(plans/P-XXXX.json)]
    Seal --> R[(plans table:<br/>pending)]
```

`planner.Verify` refuses a plan whose file no longer matches its hash or its record, that has expired, that was already applied, or whose items no longer pass the catalog and the policy.

## Approvals

```mermaid
flowchart TB
    I[Plan item] --> Q{RISKY, privileged,<br/>or proposed by Claude?}
    Q -->|yes| Y{Confirmed<br/>individually?}
    Y -->|yes| OK[Runs]
    Y -->|no| S[Skipped]
    Q -->|no| N{Run with --yes?}
    N -->|no| OK
    N -->|yes| M{SAFE or CAUTION and<br/>a quarantine move?}
    M -->|yes| OK
    M -->|no| S
```

## What one item does

```mermaid
flowchart TB
    A[Approved item] --> C{Still the same<br/>as in the plan?}
    C -->|no| S[Skip + audit]
    C -->|yes| M{Method}
    M -->|native| N[Run the tool's own command]
    M -->|quarantine| Q[Move aside, then delete]
    N --> AU[Audit]
    Q --> AU
```

- **Native first.** When a tool can clean its own data (`docker builder prune -f`, `brew cleanup --prune=all`, `npm cache clean --force`), macdoc runs that tool's command with a fixed argument list from the recipe.
- **Quarantine as a staging step.** A folder is renamed into `quarantine/Q-XXXX/` with a manifest written first, and then purged right away so the space is freed ([ADR 0004](../../decisions/0004-delete-right-after-the-quarantine-move.md)). A crash at any step leaves either the original or a restorable entry, never half a folder.
- **Never fix up a target.** If anything changed since the plan, the item is skipped and the reason audited.
- **Ctrl-C or esc** stops before the next item. The plan is already marked applied, so it can't be run again.

## Safety checks along the way

| Step | Check |
|---|---|
| Load | every recipe passes the lint: exact command allow-lists, `~`-relative allow patterns at least 2 deep |
| Suggestions | protected paths and your protected folders are never offered |
| Plan | each ID re-checked against the catalog and the policy; fingerprint taken |
| Confirm | `RealTTY`: stdin and stdout must be a real terminal (pipes and `/dev/null` refused) |
| Apply | plan hash, record, expiry; the lock; a writable audit log or nothing runs |
| Each item | recipe, method, preconditions, fingerprint, canonical path, policy, sandbox |

The full rules are in the [safety model](../../safety/safety-model.md), and the attacks they answer in the [threat model](../../safety/threat-model.md).
