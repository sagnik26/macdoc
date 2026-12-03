# Data flow: cleaning (reclaim)

Every removal in macdoc, from the terminal or the dashboard, goes the same way: a fresh scan, the suggestions, the person's choice, a **sealed plan** made from suggestion IDs, a confirmation at a real terminal, and then `internal/executor`, which re-checks each item just before acting and writes the audit log. Nothing else in the code can delete, move or run a mutating command.

Code: `internal/cli/reclaim.go`, `reclaimflow.go`, `yes.go`, `apply.go` (`runApply`), `reclaimpick.go` and `removal.go` (dashboard); `internal/planner`; `internal/executor`.

## The three ways in

| Way in | What is confirmed | Record |
|---|---|---|
| `macdoc reclaim` at a terminal | the risk tiers to clean, then one Enter; a RISKY item asks y/N and the plan's code is typed | [ADR 0013](../../adr/0013-reclaim-cleans-on-enter.md) |
| `macdoc reclaim --tier safe\|caution --yes` | nothing at run time; only SAFE or CAUTION items that are moved into quarantine | [ADR 0014](../../adr/0014-reclaim-system-cleanup.md) §5 |
| Dashboard `/reclaim` and the Suggestions tab | the ticked items, then Enter in the confirmation box; each RISKY item's ID typed | [ADR 0018](../../adr/0018-reclaim-lists-and-asks.md) |

Without a terminal, or with `--json`, `--quiet` or `--dry-run`, `reclaim` only lists.

## End to end

```mermaid
sequenceDiagram
    autonumber
    actor P as Person
    participant UI as reclaim / dashboard
    participant Eng as engine
    participant Pl as planner
    participant St as state.db + plans/
    participant Ex as executor
    participant Disk as Disk / tools
    participant Au as audit.jsonl

    P->>UI: macdoc reclaim  (or /reclaim)
    UI->>Eng: Scan (always fresh)
    UI->>Eng: Opportunities, minus installed apps
    UI-->>P: the list, by tier
    P->>UI: choose tiers / tick items
    UI->>Pl: Build(Selector{IDs})
    Pl->>Pl: re-check each ID: exists, actionable,<br/>not protected, inside its recipe's allow-list
    Pl->>St: Save plan P-XXXX (hash, 30 min expiry)
    UI-->>P: confirm (Enter, y/N per RISKY, typed code)
    P->>UI: confirmed
    UI->>Ex: Apply(plan, approvals)
    Ex->>St: Verify hash + record, not expired, not applied
    Ex->>St: MarkApplied (the lock: never runs twice)
    Ex->>Au: started
    loop each approved item, in order
        Ex->>Ex: re-check recipe, method, preconditions,<br/>fingerprint, canonical path, policy
        alt still matches
            Ex->>Disk: native command, or move to quarantine then purge
            Ex->>Au: done / failed
        else changed since the plan
            Ex->>Au: skipped (with the reason)
        end
        Ex-->>UI: progress event
    end
    Ex->>Au: finished (expected vs measured free space)
    UI-->>P: removed n of m, freed X
```

## The plan

A plan is the only input the executor accepts. It is built from suggestion IDs, never paths ([ADR 0002](../../adr/0002-ids-not-paths.md)).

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
    A[Approved item] --> C{Re-check}
    C -->|"recipe gone or changed,<br/>precondition fails (app running,<br/>emulator on, Docker down)"| SK[Skip + audit]
    C -->|ok| M{Method}
    M -->|native| N["Run the recipe's fixed argv<br/>(exact allow-list, no shell)"]
    M -->|quarantine| Q1{"Same dev + inode?<br/>Same canonical path?<br/>Not a symlink? Not protected?"}
    Q1 -->|no| SK
    Q1 -->|yes| Q2["Write manifest, then rename into<br/>quarantine/Q-XXXX (same volume)"]
    Q2 --> Q3[Purge the entry at once]
    Q3 -->|refused| H[Left in quarantine,<br/>listed by macdoc quarantine]
    M -->|system| SY["Administrator prompt,<br/>only from privileged.go (ADR 0014)"]
    N --> AU[Audit: done / failed]
    Q3 --> AU
    SY --> AU
```

- **Native first.** When a tool can clean its own data (`docker builder prune -f`, `brew cleanup --prune=all`, `npm cache clean --force`), macdoc runs that tool's command with a fixed argument list from the recipe.
- **Quarantine as a staging step.** A folder is renamed into `quarantine/Q-XXXX/` with a manifest written first, and then purged right away so the space is freed ([ADR 0004](../../adr/0004-delete-right-after-the-quarantine-move.md)). A crash at any step leaves either the original or a restorable entry, never half a folder.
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
