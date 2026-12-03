# Data flow: diagnosis (health, slowness, vitals)

macdoc reads the machine's state with read-only probes: hardware, memory, swap, processes, disk and APFS, local snapshots, CPU, disk I/O, network and power. These readings are live; they never come from a stored scan. Three engine functions combine them: `Doctor` (the health check behind the overview), `Slow` (why the Mac is slow) and `Status` (the live `vitals` page).

Code: `internal/probe`, `internal/engine/doctor.go`, `slow.go`, `status.go`, `overview.go`; `internal/platform` (the read-only `Runner`).

## Probes

```mermaid
flowchart LR
    subgraph Commands["Read-only commands via platform.Runner"]
        S1[sysctl, sw_vers]
        S2[vm_stat, memory_pressure,<br/>sysctl pressure level]
        S3[sysctl vm.swapusage]
        S4[ps]
        S5[diskutil info, diskutil apfs list]
        S6[tmutil listlocalsnapshots]
        S7[top, iostat, netstat,<br/>pmset, ioreg]
    end
    S1 --> H[CollectHardware]
    S2 --> M[CollectMemory]
    S3 --> W[CollectSwap]
    S4 --> P[CollectProcesses,<br/>CollectProcessAlerts]
    S5 --> D[CollectDisk]
    S6 --> N[CollectSnapshots]
    S7 --> L[CollectCPU, DiskIO,<br/>Network, Power]
    C[cgo shim, optional] --> D
```

Each probe has a parser that is unit-tested against captured output. A probe that fails adds a warning and leaves its section out; it never fails the whole reading. Every external command has a timeout (10 s by default, `MACDOC_TIMEOUT` to change it).

## How the readings are used

```mermaid
flowchart TB
    subgraph Probes
        HW[hardware] & MEM[memory] & SW[swap] & PR[processes] & DK[disk + APFS] & SN[snapshots]
        CPU[CPU] & IO[disk I/O] & NET[network] & PWR[power] & AL[process alerts]
    end
    HW & MEM & SW & PR & DK & SN --> DOC["engine.Doctor<br/>report + findings<br/>(low free space, heavy swap,<br/>a heavy app group)"]
    DOC --> OVR[engine.Overview<br/>bare macdoc, the scan view]
    DOC --> SLW["engine.Slow<br/>verdict, checks, top memory groups,<br/>swap trend, tips"]
    DOC --> ASK[ask: free space,<br/>vitals_memory]
    DOC --> VS[(vitals sample<br/>in state.db)]
    VS --> SLW
    DOC & CPU & IO & NET & PWR & AL --> ST["engine.Status<br/>all probes in parallel,<br/>0–100 health score with reasons"]
    ST --> VIT[macdoc vitals, /vitals<br/>refreshed on a tick]
```

## Thresholds the findings use

| Finding | Threshold |
|---|---|
| Low free space | under 10 GB |
| Critical free space | under 5 GB |
| Heavy swap | over 2 GiB in use |
| A heavy app group | over 1.5 GiB resident |

The health score in `vitals` comes from fixed rules it lists with their points. It is a summary for reading, not a guarantee. macdoc never kills a process, "frees RAM" or changes a setting: it explains and suggests.
