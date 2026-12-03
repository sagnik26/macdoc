# Data flow: retiring software

`macdoc retire` and the dashboard's `/retire` list the software installed on this Mac (apps, Homebrew formulae and casks, language runtimes, global packages, Docker images, AI models and more) with the data folders each one owns. The command only lists. In the dashboard, Enter on a program offers to delete its app bundle and its data folders, through the same sealed plan and executor as every other removal ([ADR 0017](../../adr/0017-retire-deletes-by-program.md)).

Code: `internal/inventory` (discovery, attribution), `internal/engine/software.go`, `internal/cli/software.go` and `retire.go`, `internal/planner/retire.go`.

## Discovery

```mermaid
flowchart LR
    subgraph Sources["Discovery sources (read-only)"]
        A[App bundles in<br/>/Applications, ~/Applications]
        B[Homebrew formulae + casks]
        C[Language runtimes and<br/>developer tools]
        D[Global npm, pip, pipx, uv,<br/>gem and cargo packages]
        E[Docker images, Ollama models]
        F[Mac App Store apps,<br/>installer receipts]
    end
    Sources --> I[inventory.Discover]
    S[(Newest scan:<br/>data-folder sizes)] --> AT
    I --> AT["inventory.Attribute<br/>match data folders to programs<br/>by name and bundle ID, with a score"]
    AT --> ST[(state.db: software,<br/>software_owner, software_source)]
    ST --> R[engine.Software<br/>sizes, categories, recipes that cover it]
    R --> L[macdoc retire / /retire list]
```

Discovery runs read-only commands only (through `platform.Runner`) and reads files through `internal/fsread`. It never runs a package manager in a way that could download or change anything. Software is **advisory** until something acts on it ([ADR 0007](../../adr/0007-discovered-software-is-advisory.md)).

## Deleting a program (dashboard only)

```mermaid
sequenceDiagram
    autonumber
    actor P as Person
    participant D as Dashboard /retire
    participant Pl as planner
    participant Ex as executor
    participant Au as audit.jsonl

    P->>D: Enter on a program
    D->>D: targets = app bundle + attributed data folders
    D->>Pl: RetireRecipe(paths): one built-in entry,<br/>allows exactly these paths + /Applications/<Name>.app
    D->>Pl: Build plan from the generated IDs
    Pl-->>D: plan (refused items listed)
    D-->>P: "Delete <Name>?" every path, size, total
    alt Enter
        P->>D: delete
        D->>Ex: Apply (DeleteNow)
        loop each path
            Ex->>Ex: app closed? same inode? not protected?<br/>no git repo or .env inside?
            Ex->>Ex: move into quarantine, purge at once
            Ex->>Au: retire.program: done / skipped
        end
        D-->>P: result, and the program leaves the list
    else esc or n
        D-->>P: canceled, nothing changed
    end
```

- The built-in `retire.program` entry exists only while the box is open and is never in `internal/recipes/catalog`. A path with a wildcard, or one that is not absolute, is left out of it.
- The protected paths still win over the entry: `Documents`, `Desktop`, Mail, Keychains, `.ssh`, macdoc's own folder and the rest of [safety model §3](../../safety/safety-model.md).
- Nothing here is reachable from the command line, a flag, `reclaim`, `--yes` or MCP, and nothing takes a path from the person.
- `reclaim` never lists an installed app; those are for `retire` ([ADR 0011](../../adr/0011-app-bundles-and-support-folders.md)). What a removed app left behind is a normal `reclaim` suggestion ([ADR 0008](../../adr/0008-app-leftovers-use-the-normal-removal-path.md)).
