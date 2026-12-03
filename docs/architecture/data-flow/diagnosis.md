# Data flow: diagnosis (health, slowness, vitals)

> Part of [macdoc architecture](../architecture.md).

macdoc reads the machine's state with read-only probes: hardware, memory, swap, processes, disk and APFS, local snapshots, CPU, disk I/O, network and power. These readings are live; they never come from a stored scan. Three engine functions combine them: `Doctor` (the health check behind the overview), `Slow` (why the Mac is slow) and `Status` (the live `vitals` page).

Code: `internal/probe`, `internal/engine/doctor.go`, `slow.go`, `status.go`, `overview.go`; `internal/platform` (the read-only `Runner`).

## Probes

```mermaid
flowchart LR
    CMD["Read-only commands<br/>sysctl, vm_stat, ps,<br/>diskutil, tmutil, top"] --> PR[Probes]
    PR --> DOC[Doctor]
    PR --> ST[Status]
    DOC --> SL[Slow]
    DOC --> OUT[Overview, ask, MCP]
    ST --> V[vitals]
```

Each probe has a parser that is unit-tested against captured output. A probe that fails adds a warning and leaves its section out; it never fails the whole reading. Every external command has a timeout (10 s by default, `MACDOC_TIMEOUT` to change it).

## How the readings are used

- `engine.Doctor` reads hardware, memory, swap, processes, disk and snapshots, and turns them into findings. The overview, `ask` and MCP use it.
- `engine.Slow` adds the swap history (a sample is kept in `state.db`) and explains memory pressure (`vitals --memory`).
- `engine.Status` runs every probe at once, including CPU, disk I/O, network and power, and gives the 0–100 health score (`vitals`, `/vitals`).

## Thresholds the findings use

| Finding | Threshold |
|---|---|
| Low free space | under 10 GB |
| Critical free space | under 5 GB |
| Heavy swap | over 2 GiB in use |
| A heavy app group | over 1.5 GiB resident |

The health score in `vitals` comes from fixed rules it lists with their points. It is a summary for reading, not a guarantee. macdoc never kills a process, "frees RAM" or changes a setting: it explains and suggests.
