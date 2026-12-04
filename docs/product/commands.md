# macdoc commands

The short tour is in the [README](../../README.md). This page is the per-command detail: what each command prints, which flags change it, and what is read-only. The examples are shortened. Available items, sizes, and restore costs depend on your Mac.

Bare `macdoc` opens the dashboard in an interactive terminal. Piped, with `--json` or `--quiet`, or when `TERM=dumb`, it prints the one-screen overview instead. In the dashboard, `/` lists `scan`, `reclaim`, `retire`, `explore`, `vitals`, and `ask`. There is no `refresh` command and no `macdoc apply` ([ADR 0015](../decisions/0015-no-refresh-plan-apply-mcp-plans.md)).

| Command | Mode |
|---|---|
| `macdoc reclaim [toolchain]` | Lists suggestions. At a real Terminal it can clean the risk types you tick |
| `macdoc retire` | Lists installed software. The dashboard can delete a program after Delete or Cancel |
| `macdoc explore [path]` | Read-only, from the latest scan |
| `macdoc vitals` | Read-only live status |
| `macdoc scan` | Always reads the disk again, then prints the full report |

`ask`, `log`, `quarantine`, `config`, `schedule`, `mcp`, `completion`, and `version` are under More in `macdoc --help`. Every command supports `--json`. The shapes are frozen in [`schema/`](../../schema).

## Preview safely

```bash
macdoc reclaim --dry-run         # List what could be reclaimed; changes nothing, even at a Terminal
macdoc reclaim                   # At a Terminal: tick risk types, then Enter on Clean
macdoc quarantine restore <id>   # Put a moved folder back
macdoc log --json                # Activity as JSON, with a run ID per command
```

## Reclaim

`macdoc reclaim` is the cleaner. At a real Terminal it lists everything by risk, then asks "What do you want to clean?" with a row each for SAFE, CAUTION and RISKY (item count, size, a short note; RISKY only when something is in it). Tick the risk types in a checkbox list (↑↓ move, Enter or space ticks and unticks the highlighted type so several can be ticked, `a` ticks all, Esc cancels; SAFE starts ticked). A separate `Clean N items` button below the list is the only thing that starts the cleanup, and only Enter on it does. Where there is no raw terminal it asks you to type `safe`, `caution`, `risky` or `all` instead, and Enter alone means SAFE. CAUTION is cleaned only when you name it. RISKY is cleaned only when you name it, and then each RISKY item asks y/N on its own and the plan's four-character code is typed, so one Enter never approves RISKY. Advice-only items are listed above but have no row and can never be chosen. Piped, with `--json`, `--quiet` or `--dry-run`, it only lists. `macdoc reclaim <toolchain>` limits the list and the cleaning. `--tier safe` or `--tier caution` skips the question and cleans only that tier on Enter. `--tier safe|caution --yes` cleans that tier with no prompt and no terminal: only quarantine moves, never RISKY, never a command, never a password, and the audit record says `non_interactive` ([ADR 0014](../decisions/0014-reclaim-system-cleanup.md)). A bare `--yes` is refused. `--toolchains` and `--categories` are read-only reports. Items that would free under 1 MB are counted in a note; `--small` lists them too. Installed app bundles are not in this list; those are `retire`.

In the dashboard, `/reclaim` scans, then lists the suggestions and removes nothing by itself. Each removable row has a checkbox: `space` ticks it, and the top row (or `a`) ticks every SAFE and CAUTION item (again to clear). `Enter` asks to remove the ticked items, or the highlighted one when nothing is ticked; a line under the table says which. A confirmation box follows; each RISKY item needs its ID typed. `esc` unticks, then leaves, and stops a running removal after the current item.

```text
$ macdoc reclaim

 Free & safe ──────────────────────────────────────────────────── 6.7 MB
  O-qgqse7    6.7 MB  Homebrew old versions and downloads           re-downloads on demand
                      → brew cleanup --prune=all

 Worth considering ──────────────────────────────────── 279 MB + unknown
  O-heri2j    161 MB  Node.js v20.20.2 (nvm)                        re-downloads on demand
  O-yzbseg    3.2 MB  Data left by com.example.chat (HTTPStorages)  The app isn't installed
                      4 × Background item whose program is gone

 Your call (advice only) ──────────────────────────────────────── 8.8 GB
  O-okj5vt    8.8 GB  Leftover iOS simulator runtime downloads      Runtimes can be downloaded again

$ macdoc reclaim --dry-run
```

Piped input only lists. There is no separate apply command.

`macdoc reclaim` covers caches and logs (browsers, developer tools, desktop apps, sandboxed apps), cached iPhone and iPad restore files, Trash items (CAUTION; like every folder, moved through macdoc's quarantine and deleted at once, so they can't be restored), and the data apps left behind after they were removed. It never offers an app that is still installed (that is the dashboard's Retire tab). Named system locations, such as system caches and logs, orphaned helpers, and interrupted Time Machine backups, can be offered too; those need the system password and each asks on its own ([ADR 0014](../decisions/0014-reclaim-system-cleanup.md)).

`macdoc reclaim` also finds installer files (`.dmg`, `.pkg`, `.mpkg`, `.iso`, `.xip`) and archives in Downloads that haven't changed for a month, and suggests them as CAUTION items that can be downloaded again. Other large downloads, which may be the only copy, are advice only.

```text
$ macdoc reclaim

 Worth considering ──────────────────────────────────── 279 MB + unknown
  O-puaajd    111 MB  Old installer or archive                      re-downloads on demand
```

`macdoc reclaim --categories` is where space goes by category, with "System Data" decoded. `macdoc reclaim --toolchains` is reclaimable space per developer toolchain. `macdoc reclaim xcode` (or android, node, homebrew, docker, python, ai, system) is one toolchain.

## Retire

`macdoc retire` lists each program with the data folders that belong to it. The printed command does not delete.

In the dashboard, Enter on a program asks once: "Delete \<Name\>?", lists the app bundle and the data folders the scan attributed to it, and waits for Enter (delete) or Esc (cancel) ([ADR 0017](../decisions/0017-retire-deletes-by-program.md)). An app macOS won't let macdoc move is skipped and recorded in the log. `reclaim` never lists an installed app's bundle.

`macdoc retire --json` also reports, in each app's `slim` field, which universal apps still carry an Intel slice and, when known, how many bytes it takes. This is advice only: macdoc doesn't remove the slice, because re-signing a thinned Developer-ID app makes Gatekeeper reject it ([ADR 0010](../decisions/0010-slimming-universal-apps.md)).

## Explore

`macdoc explore [path]` shows where the space is inside one folder from the latest scan, biggest items first, with a share bar and a "smaller items" line so the sizes add up. It never rescans and never takes a path as a cleanup target. A size marked `partial` means some paths couldn't be read.

```text
$ macdoc explore

 /Users/you · 53.5 GB · partial
  1 path below could not be read (grant Full Disk Access and rescan), so sizes here are lower bounds
 ╭───────────────┬─────────┬──────────────────┬───────╮
 │ Name          │    Size │ Share            │     % │
 ├───────────────┼─────────┼──────────────────┼───────┤
 │ Library/      │ 43.7 GB │ █████████████░░░ │ 81.7% │
 │ .local/       │  2.4 GB │ █░░░░░░░░░░░░░░░ │  4.4% │
 │ Desktop/      │  1.6 GB │ ░░░░░░░░░░░░░░░░ │  2.9% │
 │ Downloads/    │  729 MB │ ░░░░░░░░░░░░░░░░ │  1.4% │
 ╰───────────────┴─────────┴──────────────────┴───────╯
```

In the dashboard, `/explore` (or `enter` on the Space tab) opens the explorer as a folder tree: `↑↓` move, `→` or `enter` opens a folder in place, `←` closes it, `backspace` goes up one folder.

`macdoc explore --projects` finds rebuildable project artifacts such as `node_modules`, Pods, iOS and Android builds, `.venv`, `.next`, and DerivedData. It groups them by project with how long the project has been idle and its git state. Projects with uncommitted changes raise the risk, and projects in protected folders are listed but never touched.

```text
$ macdoc explore --projects

 Projects ────────────────────────────────────────────────── 1.3 GB in 5
  ~/work/backend · python
    idle 11 days (file change) · 465 MB · git clean
    .venv 465 MB
  ~/work/release-tool · node
    idle 13 days (file change) · 416 MB · git clean
    node_modules 416 MB
```

`macdoc explore --growth [--days 30]` shows what grew since an earlier scan, per well-known area and by folder.

## Vitals

`macdoc vitals` is a read-only dashboard for system pressure, disk activity, network traffic, power, and processes, with a 0 to 100 health score and the reasons it is lower.

```text
$ macdoc vitals

 Health 80 / 100 · MacBookAir10,1 M1
  -10 memory pressure is warn
  -10 swap use is 120% of RAM

 Now
  CPU      ██████░░░░░░░░░░░░░░  31.5%   load 4.57 / 3.94 / 5.08 (8 cores)
  Memory   ██████████████░░░░░░    70%   5.6 GB of 8.0 GB, pressure warn, swap 9.6 GB
  Disk     ██████████████░░░░░░  68.7%   76.8 GB free of 245 GB, 34.4 MB/s
  Network  down 674 B/s   up 252 B/s
  Power    █████████░░░░░░░░░░░    44%   on battery, discharging, 3:31 left · health 100%, 289 cycles

 Biggest memory users
 ╭───────────────┬─────────┬───────────╮
 │ Group         │  Memory │ Processes │
 ├───────────────┼─────────┼───────────┤
 │ Google Chrome │  2.0 GB │        71 │
 │ Cursor        │  427 MB │        18 │
 ╰───────────────┴─────────┴───────────╯
```

`/vitals` in the dashboard is a page of its own with the same live block, refreshed every 3 seconds while it is open, with a "Live · updated Ns ago" line and an arrow after each number for the way it moved. It needs no scan, and memory shows as a red alert only when it is what slows your Mac down.

- `macdoc vitals --json` returns a one-time status snapshot as JSON
- `macdoc vitals --watch --interval 2s --json` streams newline-delimited JSON
- `macdoc explore --json` returns a folder report with `status`: `complete`, `partial`, or `unavailable`
- `macdoc log --json` returns activity as JSON; entries carry a `run` ID shared by everything one command did
- Every command supports `--json`, and its shape is frozen in [`schema/`](../../schema)

```text
$ macdoc vitals --json
{
  "score": 80,
  "reasons": ["-10 memory pressure is warn", "-10 swap use is 120% of RAM"],
  "cpu": { "usage_percent": 29.7, "load_1": 3.75 },
  "alerts": { "zombie_parents": [], "busy_processes": [] }
}
```

A section that couldn't be read (CPU, power, and so on) is left out with a note, never shown as zero. Process alerts are read-only: macdoc lists zombie parents and processes using 80% of a core or more, and never ends a process.

`macdoc vitals --memory [--days 7] [--tips]` answers "Is memory slowing my Mac down?" with a verdict, the biggest users against RAM, and swap over the window.

## Scan

`macdoc scan` always reads the disk again, then prints the full report. It does not ask whether to reuse the last scan. `--foreground` scans at normal priority. `--workers N` sets the number of directory readers (1 to 16). Other commands can still reuse a recent scan.

## Ask

`macdoc ask "<question>"` answers a question about your disk in plain English, for example `macdoc ask "why is my Mac full"`. It is read-only advice: it reads the latest scan, and scans again first when that scan is more than 12 hours old (progress goes to stderr; at a terminal, each step after it also shows there as it happens: finding suggestions, each lookup, the model's turn; with `--json` the result has `rescanned`, and `scan_warning` if the scan could not be done and the older one was used), then gives the facts to Apple's on-device language model, and prints the answer with the suggestions it points to. It never plans, cleans, moves or deletes; to act on a suggestion, run `macdoc reclaim` at a Terminal ([ADR 0019](../decisions/0019-ask-uses-a-swift-helper.md)). Small talk such as `macdoc ask "hi"` or "thanks" gets a short reply from Dr. Mac, with no scan and none of macdoc's data; an off-topic question gets a fixed reply at once ([ADR 0024](../decisions/0024-ask-routes-first-and-small-talk.md)).

```text
$ macdoc ask "why is my Mac full"
Most of the space is in developer caches: Xcode's DerivedData (O-qgqse7) is the largest, and the old simulator runtimes (O-okj5vt) are next. Both come back on demand.

Suggestions it points to
  O-qgqse7  8.1 GB    Xcode DerivedData  SAFE
  O-okj5vt  8.8 GB    Leftover iOS simulator runtime downloads  ADVISE

From the scan 2h ago, answered on this Mac. Nothing has been changed. To clean, run macdoc reclaim at a Terminal.
```

- The model runs on the device through a small helper, `macdoc-ask`, found next to the `macdoc` binary (build it with `make helper`). Nothing is sent over a network.
- The answer can only point at suggestions macdoc found, by ID. An ID the model makes up is dropped (`dropped_ids` in `--json` counts them), and paths in the text are replaced with `[path]`.
- While it answers, the model may look things up with four read-only tools: one suggestion in detail (by ID), your projects' build folders, memory and swap, and what grew since an earlier scan ([ADR 0020](../decisions/0020-ask-tools.md)). So it can answer "why is my Mac slow", "which projects can I clean" or "what grew this month", not only "why is it full". Each lookup takes an ID or a number, never a path, shows folders by name only, and changes nothing; at most four run per question. The footer and `tools_used` in `--json` say which were used. An older `macdoc-ask` helper works without them. macdoc recognizes these question types itself and runs the lookup before the model answers, so the answer rests on the reading rather than the model's guess. A request to delete or clean for you, and a question that isn't about your Mac's disk or memory, get a fixed reply (the first points to `macdoc reclaim`) and the model isn't asked.
- It needs macOS 26 or later with Apple Intelligence turned on. When the model can't be used (older macOS, Apple Intelligence off or unsupported, the model still downloading, or no helper), `ask` says why and **exits with code 3**; any other failure exits with 1. With `--json` it prints `"available": false` and the reason first, then exits 3.
- In the dashboard, `/ask` opens a chat page of its own at once; `/ask why is my Mac full` also sends that question. Answers come from Dr. Mac, `◎(•‿•) Dr. Mac  on-device`: macdoc's small doctor, speaking for Apple's on-device model, whose face follows what the answer is waiting on (scanning, looking something up, thinking, worried at an error). Your questions sit on the right in a box under `ʕ•ᴥ•ʔ you`, and Dr. Mac's answers on the left in the same kind of box (no boxes below 60 columns), and an input line stays at the bottom: type a question and press `enter`. Each question and its answer stay on the page, with each step shown as it happens and the suggestions it points to (no closing line: the steps already show what was scanned and looked up). The dashboard chat remembers its last three answered questions in memory only (nothing is written; it is gone when you quit, when a new scan loads, and after 12 hours), so a follow-up such as "why?" or "what about the second one?" works; the model sees at most the last two, as background. The one-shot `macdoc ask` has no memory. `↑`/`↓` and `pgup`/`pgdn` scroll, `esc` closes the page (an answer that arrives after that doesn't reopen it) and `ctrl+c` quits. If the model can't be used, the page says why. It is as read-only as the command and, like it, scans first for a disk question when there is no scan or the last one is over 12 hours old; "hi" or "thanks" gets Dr. Mac's reply at once, and is not remembered.
- `--quiet` prints the answer alone. With no scan yet, `ask` scans first; if that scan fails, it exits 1.

`macdoc ask --json` is `{"question", "available", "reason"?, "answer", "suggestions": [{"id", "title", "risk", "bytes"}], "dropped_ids", "scan_age", "tools_used", "rescanned", "scan_warning"?}`; the shape is frozen in [`schema/ask.json`](../../schema/ask.json).

## Quarantine and log

`macdoc quarantine restore <Q-id>` puts a moved folder back while it is still there. `macdoc quarantine purge --expired` (or `purge <Q-id>…`) deletes entries after you type `purge` at a real Terminal. Removals delete at once, so an entry is only left behind when its delete was refused.

`macdoc log` is the audit history. `--json` includes a `run` ID shared by everything one command did.

## Configuration

macdoc runs without configuration. Settings can only make it stricter or change timings. `macdoc config` shows them.

- `macdoc config protect ~/work/client`: never suggest or remove anything in that folder
- `macdoc config set plan_minutes 60`: keep plans valid longer (default 30)
- `macdoc config hide <id>` stops listing a kind of suggestion for good (an `O-…` ID from the list, or a recipe ID like `user.trash`); `macdoc config unhide <recipe id>` brings it back. In the dashboard, `x` on a suggestion does the same. It only hides: it never adds or enables anything, and the list's notes say how many items are hidden.
- `"excluded_recipes": ["browser.*"]` in the settings file does the same by hand, for a whole family with a trailing `.*`

These environment variables adapt macdoc to slow disks or stalled network mounts; raise a timeout only when macdoc reports that a command timed out:

- `MACDOC_TIMEOUT` (10): seconds allowed for each read-only command (1 to 600)
- `MACDOC_TIMEOUT_<COMMAND>`: the same for one command, for example `MACDOC_TIMEOUT_TOP=30`

```bash
MACDOC_TIMEOUT=30 macdoc scan
```

For complete results, give your terminal app **Full Disk Access** (System Settings › Privacy & Security), then restart it. Without it, macdoc reports how much space it couldn't see.

## Launchers

The launchers only run the read-only `macdoc vitals` and `macdoc vitals --memory`. They never plan, apply, or delete.

**Raycast:**

1. Open **Raycast Settings > Extensions > Script Commands**.
2. Add the repository's `launchers/raycast` folder as a script directory.
3. Run **Reload Script Directories** in Raycast.

The two scripts are titled `macdoc vitals` and `macdoc vitals memory`.

**Alfred:**

1. In an Alfred workflow add a Keyword input (for example `macdoc`) with an argument.
2. Connect a Run Script action: language `/bin/sh`, with argv, script `/path/to/launchers/alfred/macdoc.sh "$1"`.
3. Connect a Large Type or Copy to Clipboard output.

The script's argument `status` or `vitals` runs `macdoc vitals`. `slow` or `memory` runs `macdoc vitals --memory`. `status` and `slow` are the original keywords and still work.
