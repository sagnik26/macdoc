# Data flow: retiring software

> Part of [macdoc architecture](../architecture.md).

`macdoc retire` and the dashboard's `/retire` list the software installed on this Mac (apps, Homebrew formulae and casks, language runtimes, global packages, Docker images, AI models and more) with the data folders each one owns. The command only lists. In the dashboard, Enter on a program offers to delete its app bundle and its data folders, through the same sealed plan and executor as every other removal ([ADR 0017](../../decisions/0017-retire-deletes-by-program.md)).

Code: `internal/inventory` (discovery, attribution), `internal/engine/software.go`, `internal/cli/software.go` and `retire.go`, `internal/planner/retire.go`.

## Discovery

```mermaid
flowchart LR
    SRC["Apps, Homebrew, packages,<br/>Docker, Ollama"] --> D[Discover]
    SCAN[(Scan)] --> A[Match data folders]
    D --> A
    A --> L[Retire list]
```

Discovery runs read-only commands only (through `platform.Runner`) and reads files through `internal/fsread`. It never runs a package manager in a way that could download or change anything. Software is **advisory** until something acts on it ([ADR 0007](../../decisions/0007-discovered-software-is-advisory.md)).

## Deleting a program (dashboard only)

```mermaid
sequenceDiagram
    actor P as Person
    participant D as Dashboard
    participant Ex as Executor
    P->>D: Enter on a program
    D-->>P: Delete it? (every path listed)
    P->>D: Enter
    D->>Ex: sealed plan: app + data folders
    Ex->>Ex: re-check, move aside, delete, audit
    Ex-->>D: result
```

- The built-in `retire.program` entry exists only while the box is open and is never in `internal/recipes/catalog`. A path with a wildcard, or one that is not absolute, is left out of it.
- The protected paths still win over the entry: `Documents`, `Desktop`, Mail, Keychains, `.ssh`, macdoc's own folder and the rest of [safety model §3](../../safety/safety-model.md).
- Nothing here is reachable from the command line, a flag, `reclaim`, `--yes` or MCP, and nothing takes a path from the person.
- `reclaim` never lists an installed app; those are for `retire` ([ADR 0011](../../decisions/0011-app-bundles-and-support-folders.md)). What a removed app left behind is a normal `reclaim` suggestion ([ADR 0008](../../decisions/0008-app-leftovers-use-the-normal-removal-path.md)).
