# macdoc: CLI UX

## 1. Commands

> **Command set (2026-11-14, ADR 0012):** bare `macdoc` is the overview (the dashboard in a terminal, the summary when piped), plus five commands that answer one question each: `reclaim` (what can I get back), `retire` (what software and leftovers can I remove), `explore` (where did the space go, with `--growth` and `--projects`) and `vitals` (how is the Mac doing now, with `--memory` for the slowness verdict). `scan` rescans. `ask` answers questions with the on-device model ([ADR 0019](../adr/0019-ask-uses-a-swift-helper.md)). There is no `apply`, `plan` or `refresh` command ([ADR 0015](../adr/0015-no-refresh-plan-apply-mcp-plans.md)): cleaning is `reclaim` or the dashboard. `quarantine`, `log`, `config`, `schedule`, `mcp`, `completion` and `version` are unchanged. The "What grew" block is on Space, reached with `tab`.

| Command | Mode | Purpose |
|---|---|---|
| `macdoc` | read | One-screen health summary and top findings (dashboard in a terminal, summary when piped or with `--json`/`--quiet`) |
| `macdoc scan [--workers N] [--foreground]` | read | The full report. It always scans the disk afresh, with no question; other commands reuse a scan < 6 h old. In the dashboard, `/scan` does the same |
| `macdoc reclaim [toolchain] [--all] [--small] [--tier safe\|caution\|risky] [--toolchains] [--categories]` | read; cleans the chosen risk types at a real terminal (ADR 0013) | Top space wins, tiered. At a terminal (not `--json`, `--quiet`, piped or `--dry-run`) it lists everything by risk, then "What do you want to clean?" with a row each for SAFE, CAUTION and RISKY (count, size, note; RISKY only when something is in it). Type `safe`, `caution`, `risky` or `all` and press Enter to seal and apply through the executor; Enter alone is SAFE only, `n` or an unrecognised answer cancels. CAUTION only when named; RISKY only when named, and then each item asks y/N and the plan's code is typed; advice-only items have no row (they are in the list above) and can never be chosen. `--tier X` skips the question and cleans only that tier on Enter. `--tier safe|caution --yes` cleans that tier with no prompt and no terminal (quarantine moves only; audit `non_interactive`); a bare `--yes` is refused. Administrator steps and Claude plans never. `--toolchains` and `--categories` stay read-only. a toolchain name (xcode, android, node, homebrew, docker, python, ai, system) shows that toolchain and `--toolchains` all of them; `--categories` gives the category breakdown with "System Data" decoded and unknown big items |
| `macdoc explore --projects [--idle 90]` | read | Projects with idle days and artifact weight (§1b) |
| `macdoc explore [path]` | read | Folder explorer from the last scan (ExploreResult: entries, share, largest files, `complete`/`partial`/`unavailable`). Dashboard: `enter` on the Space tab |
| `macdoc retire` | read (stores a software snapshot with the scan) | Installed software, its data folders, the largest unowned folders under home (three levels deep, anywhere), and what is new since the previous scan (ADR 0007). A folder holding owned software is not listed whole; its unowned parts are listed instead |
| `macdoc vitals [--watch --interval D]` | read | Live status (StatusResult): health score and reasons, CPU, memory, disk and traffic, network, battery, top processes, process alerts (zombie parents, busy processes). `--watch` streams NDJSON (interval of at least 1s). the `/vitals` page shows the live block every 3s while open |
| `macdoc vitals --memory [--days 7] [--tips]` | read (stores a vitals sample) | Verdict, biggest users against RAM, what each known group is, swap now and over the window |
| `macdoc explore --growth [--days 30]` | read | Growth per area (Xcode, Gradle, Docker, …) and the folders that grew most, between the latest scan and one about N days old. Sizes of folders a scan didn't store are bounds ("<105 MB", "or more") |
| `macdoc quarantine list\|restore <Q-id>\|purge [--expired]` | restore/purge mutating, TTY | Manage quarantine |
| `macdoc log [--json]` | read | Audit history |
| `macdoc config [set\|protect\|unprotect\|hide\|unhide\|path]` | writes macdoc's settings file | `hide <id>` takes an `O-…` ID from the list or a recipe ID and adds it to `excluded_recipes` (it only subtracts); `unhide` removes it; the list's notes count hidden items; in the dashboard `x` on a suggestion hides its kind and reads the list again. `plan_minutes`, `native_timeout_minutes`, extra protected folders (add-only on top of the built-in list), and `excluded_recipes` (recipe IDs or `prefix.*` to turn off; only subtracts, shown in `config` and its JSON). No `edit`: opening an editor would run a program outside the executor; `config path` prints the file |
| `macdoc mcp` | read | MCP stdio server for Claude Code / Claude Desktop ([MCP](../architecture/mcp.md)). Prints a hint to stderr if started by hand |
| `macdoc ask "<question>" [--json]` | read (scans first when the scan is over 12 hours old) | Plain-English answers from Apple's on-device model ([ask data flow](../architecture/data-flow/ask.md)). Exit 3 when the model is unavailable |
| `macdoc schedule enable\|disable` | writes one launchd file | Writes or removes the daily read-only scan's launchd agent; the person runs the printed `launchctl` line in Terminal |

Global flags: `--json`, `--quiet`. (`--no-color` and `--verbose` were dropped as unused. Color follows the `NO_COLOR` convention instead.)

### 1a. The dashboard and colors

- **Bare `macdoc` in an interactive terminal opens the dashboard** (`internal/cli/dashboard.go`, Bubble Tea). Bare `macdoc` prints when stdin or stdout isn't a TTY, with `--json`/`--quiet`, or on `TERM=dumb`.
- **Welcome screen first** (`internal/cli/intro.go`). Nothing runs until the user chooses.
  - It shows:
    - A gradient ANSI-Shadow logo, or `◆ macdoc` when the window is under 34 rows.
    - The tagline.
    - The last scan, from `engine.LastScan`, which only reads macdoc's own store.
    - A box listing every command (`scan`, `reclaim`, `retire`, `explore`, `vitals`) with a one-line explanation; `↑↓` choose and `enter` runs the highlighted one.
    - The promises. ("How it works" and "From the shell" were removed on 2026-11-16.)
  - Under 104 columns, the menu drops its descriptions and shows only the selected one's.
  - `/slow` starts the dashboard on that view.
- **Layout:**
  - Header: brand, machine, free space and scan age.
  - Tab row (the scan view only): Overview, Suggestions, Projects, Space (`1`–`4`). Every other command opens a page of its own with the brand, its title and no tabs, and works without the scan view.
  - Body.
  - A context-sensitive help footer, generated from the key bindings.
- **Suggestions:**
  - Tier totals, then a selectable table (marker, ID, size, risk, suggestion, restore).
  - At ≥ 120 columns, the selected item's detail view sits beside the list. Narrower, `e` swaps the list for it.
- **Charts (design system 4.10):** the Overview draws "Where your space is" as one stacked bar of the biggest folders (colors, or different glyphs without color) with a legend, and the Space tab draws a share bar per reclaimable category.
- **`/` palette:** `/scan /reclaim /retire /explore /vitals /ask`, with prefix completion. `/reclaim` scans afresh, then shows its own page with the suggestions table (never an installed app) and removes nothing by itself (ADR 0018). Each removable row has a checkbox (`[ ]`, `[x]`; advice rows `-`): `space` ticks it, and the top row, All SAFE and CAUTION (or `a`), ticks or unticks every such item, showing `[-]` when only some are. `Enter` removes the ticked items, or the highlighted one when nothing is ticked; a line under the table says which, and that an unticked highlighted row is left out. The confirmation box follows, where each RISKY item's ID must be typed. A summary of the ticks sits above the highlighted item's details. `esc` closes details, unticks, then leaves. A running removal shows progress by category and `esc` stops it after the current item; removed items are deleted for good. The checkboxes work the same on the Suggestions tab. `/help` and `/quit` are not menu entries: the footer shows `? help` and `q quit` (and `/help`, `/quit` while typing), and typing them still works. `/vitals` is the live page (CPU, memory, disk, network, battery, biggest memory users; no Health section, which only the printed `macdoc vitals` has). A "● Live · updated Ns ago" line shows it is current (the clock ticks every second, a reading is taken every 3), each number has an arrow for the way it moved since the last reading; a red alert appears only when memory pressure is warn or critical, or the disk is low (under 10 GB free) with high swap (2 GiB or more). Three gauges are always shown under it, with no title line: memory pressure (Normal / Warn / Critical), swap in use (Low / Rising / High) and free disk (Plenty / Getting low / Low), each marked "▲" under the current stop, with the value and its alert limit; `/explore` opens the folder tree (read-only, from the last scan; `→`/`enter` opens a folder in place, `←` closes it). `/retire` shows the `retire` list, read in the background; `enter` on a program asks "Delete <Name>?" with its app and data folders, and Enter deletes them ([ADR 0017](../adr/0017-retire-deletes-by-program.md)). `/ask` opens the chat page ([ask data flow](../architecture/data-flow/ask.md)). View-only tabs have no command; reach them with `tab` or `1`–`5`.
- **`/retire` (ADR 0017):** a list of installed programs (filter `f`: deletable, new, all; the Data column is what their folders hold). `enter` on a program asks "Delete <name>?" with the app bundle and data folders that go, their sizes and the total; `enter` deletes them for good, `esc` cancels. It shows no recipe, no advice and no risk label, and asks for no code. A program with no app and no data folder says there is nothing to delete.
- **No `@` mentions.** A toolchain filter was tried and removed as unnecessary. `macdoc reclaim --toolchains` and `macdoc reclaim <toolchain>` cover it. Nothing in the dashboard accepts a path (safety invariant 4).
- **Accessible tables** (`internal/cli/tables.go`). Every list in every view is a table:
  - Rounded border with column rules and an underlined, bold header row.
  - Right-aligned sizes and counts.
  - Text labels for risk and severity, so color is never the only signal.
  - The selected row is pale text on purple (no pointer). Without color it shows a `▶` marker instead.
  - `fitColumns` shrinks only long text columns (wrap or cut with …), so IDs, sizes and risk labels are never truncated.
- **Loading:**
  - The real engine stages appear as a checklist with timings (`engine.OverviewOptions.Step`).
  - A scan shows a progress bar measured against the previous scan's size, plus bytes, files and the current folder.
  - `esc` cancels. Results of a stopped scan are discarded, and the previous results stay.
  - `q` while loading stops the engine before exiting.
- **Read-only:** the dashboard calls the same engine as the read-only commands and nothing else.
- **Theme** (`internal/cli/theme.go`, palette in `docs/product/design-system.md`):
  - Every color is a truecolor value for a dark and for a light background, reduced to 256 or 16 colors for terminals that show fewer (Charm v2: `colorprofile`).
  - Palette:
    - indigo brand (`#7571F9` dark, `#5A56E0` light) for the mark, headings, the active tab and IDs
    - a brand-to-pink gradient on the header rule, the welcome logo and the progress bar
    - ANSI 212 (dark) or 162 (light) for the selected row's marker, ANSI 62 on 230 for the page title chip
    - SAFE green, CAUTION yellow, RISKY orange, ADVISE and info blue, errors red (these never change with the look)
    - muted and faint grays
  - `MACDOC_THEME=light|dark` skips background detection. `NO_COLOR` disables color. A colored dashboard also asks the terminal for its background color at start and restyles if the answer differs from the guess.
  - Non-terminal output uses a plain theme with no color and no attributes, so it carries no escape sequence, with no boxes or dots, so pipes, files and golden tests stay stable. The golden snapshots are in `internal/cli/tests/testdata/golden`.
  - Native commands are highlighted: tool green, flags yellow, arguments plain.

### 1b. `macdoc explore --projects`

```
macdoc explore --projects · scan S-TEST · 2h ago

 Projects ────────────────────────────────────────────────── 802 MB in 2
  ~/code/app · react-native, ios, android
    idle 120 days (git commit) · 800 MB · uncommitted changes
    node_modules 500 MB · ios/Pods 300 MB
  ~/Desktop/site · node
    idle time unknown · 2.0 MB · git clean
    .next 2.0 MB
    In a protected folder: listed only, macdoc never moves anything here.

 DerivedData of deleted projects ──────────────────────────────── 900 MB
     900 MB  ~/old/Gone.xcodeproj

 macdoc reclaim · nothing has been changed
```
- One entry per project with at least 1 MB of build folders, biggest first. `--idle N` keeps projects known to be idle N+ days; an unknown idle time never counts as idle.
- **Idle** is the newest of: the last commit touching the project, the newest source file or folder (build folders, `.git` and caches excluded) and the newest build folder (a build or install is use). Access times are never used. The activity source is shown in brackets.
- **Git:** `git clean`, `uncommitted changes` (untracked Finder `.DS_Store` files don't count), `not in git`, or `git not checked` (projects with under 50 MB of build folders, or git failed).
- The dashboard's **Projects** tab shows the same as a table (Project, Idle, Size, Git, Biggest folders), with protected projects marked `(protected)`.
- `--json` returns `engine.ProjectsResult`: `projects[]` (root, name, kinds, artifacts, artifact_bytes, last_active, activity_source, idle_days, git, git_note, protected) and `derived_data[]` (path, bytes, workspace, project, missing).

### 1c. Cleaning, `quarantine`, `log` and timeouts

How a removal works end to end is in [the reclaim data flow](../architecture/data-flow/reclaim.md). What the person sees:

- **Progress** is one line per item: `[i/n] O-id Title … done | skipped: <reason> | failed: <reason>`. The summary has the counts, the measured free-space change, what native commands were expected to free, why the measured number may be lower (snapshots, purgeable accounting, other writes), and a pointer to `macdoc log`. Ctrl-C stops before the next item.
- **Delete at once:** each moved item is deleted right away (the quarantine is only a crash-safe staging step), so a folder's line reads `→ deletes <path>` with "Not undoable by macdoc: …". An item whose purge is refused stays in quarantine and progress says `moved aside, not deleted: Q-XXXX`.
- **Dashboard remove:** on Suggestions and on `/reclaim`, `enter` removes the items ticked with `space`, or the highlighted one: it seals a plan and opens a confirmation box with each item's risk, size and path, the total, and "Enter remove · esc cancel". A second `enter` removes SAFE and CAUTION items; each RISKY item needs its ID typed first ([ADR 0018](../adr/0018-reclaim-lists-and-asks.md)). While it runs, the box shows each item as it finishes. Afterwards the removed items leave the list and a flash gives "Removed n of m · freed X" (measured). `enter` on an advice-only item opens its explanation instead; `e` opens the explanation for any item.
- **Dashboard range (ADR 0005, stage 3):** when the detail pane shows a measured folder whose files may share space with copies, the dashboard measures the range in the background and then shows "Removing this frees at least X and at most Y. The difference is space shared with copies of its files." If the walk fails, is skipped or finds nothing shared, the usual note stays. The keys never wait for it, and the walked path is the suggestion's own, never typed.
- `macdoc quarantine [list]`: each entry with its state (held, interrupted, not-moved, missing, damaged), size, original path, plan and recipe. Folders without macdoc's record are listed as "Not macdoc's (never touched)". `--json`: `engine.QuarantineResult`.
- `macdoc quarantine restore <Q-id>` never overwrites. `macdoc quarantine purge <Q-id…>` lists what will go and asks for the word `purge` at a real terminal.
- `macdoc log [-n N]`: one line per audit record (apply started, done / skipped / failed with reason, apply finished with the measured change, restored, purged). `--json` returns the raw records. Each record has a `run` ID (`R-xxxxxxxx`) shared by everything one command wrote, plus the `plan` and `item` IDs.
- **Timeouts:** read-only external commands stop after 10 s by default. `MACDOC_TIMEOUT=<seconds>` changes that for all of them, and `MACDOC_TIMEOUT_<COMMAND>=<seconds>` for one (command name upper-cased, other characters `_`, such as `MACDOC_TIMEOUT_SYSTEM_PROFILER`). Only whole seconds from 1 to 600 are accepted. Cleanup commands keep the `config` setting.
- The `macdoc` overview adds a Quarantine line when anything is held. It only reports.

## 2. Report mockups

These are design mockups; the README shows real output.

### `macdoc` (overview)
```
macdoc · MacBook Air (M1, 8 GB) · macOS 15.x                     scan: 2h ago

Disk   ▕██████████████████████████▌▏ 236 / 245 GB used   9.1 GB free  (+3.2 GB purgeable)
RAM    8 GB · pressure HIGH · swap 6.2 GB (on disk)      Snapshots: 2 local

What matters most
  1. Free space is under 10 GB while swap is 6 GB. macOS may hang under load.
  2. 31.4 GB is safely reclaimable (caches and build artifacts).
  3. Docker Desktop VM is using 3.1 GB of RAM while idle.

Next:  macdoc reclaim     macdoc vitals --memory
Nothing has been changed. macdoc is read-only unless you clean something with `reclaim`.
```

### `macdoc reclaim`
```
 Free & safe ──────────────────────────────────────────────── 31.4 GB
  O-ab12cd  14.2 GB  Xcode DerivedData · 9 projects idle 60d+       rebuilds on next build
  O-k3m9pq  11.0 GB  Docker build cache                              rebuilds layers
  O-x7v2rt   6.2 GB  npm · pnpm · Homebrew caches                    re-downloads on demand

 Worth considering ─────────────────────────────────────────── 27.8 GB
  O-p0q8ws  12.6 GB  node_modules in 23 projects idle 90d+           `npm i` to restore
  O-z4n1ty   8.4 GB  Android system images API 29, 30 (no AVD uses)   re-download ~1.2 GB each
  O-c6h5ju   6.8 GB  Ollama llama3:8b · unused 41 days               re-download 4.7 GB

 Do it yourself (macdoc can't clean these) ───────────────────────────────────── 18.0 GB
            18.0 GB  iPhone backup (Mar 2025)        Finder › iPhone › Manage Backups

 macdoc reclaim   (asks before anything is removed)
```

- Homebrew suggestions (`brew cleanup -n`, `brew autoremove -n`) may be up to 10 minutes old: a repeat command reuses brew's last dry run (kept in macdoc's own database) while Homebrew's folders are unchanged. A removal always asks brew itself again.


## 3. Tone rules
- Use neutral words: "regenerable", "idle", "duplicate", "held". Never use "junk", "threat", "danger" or "clean your Mac now".
- Show **restore cost** on every line.
- Put a footer on every read-only screen saying "Nothing has been changed."
- Use color sparingly: green for SAFE, amber for CAUTION, plain for advice. Never use flashing or red alarm banners.
- Never show a fake "health score". Show real numbers with their source.
- Unknowns are explicit: `—  unmeasured (no permission)`.
- A measured suggestion size is explained once, in the Suggestions detail pane (`e`): "This is the space removing it is certain to free. It can be less than the folder's total when its files share space with copies." A suggestion that would free under 1 MB is hidden with the note "N item(s) that would free under 1 MB not shown", a fully shared folder (a known 0) included; with the threshold off it is listed last, as 0 B. When a folder's files look shared with copies (allocated bytes exceed the size by more than 1% and 1 MB), the dashboard measures it in the background and replaces that sentence with "Removing this frees at least 1.2 GB and at most 1.9 GB. The difference is space shared with copies of its files."; if the most could not be worked out it says "Removing this frees at least 1.2 GB. The most it could free could not be worked out." Lists, totals and plans keep the lower figure. The cleaning report says when the measured gain is above the expected size (the expected size is a floor), and names files that share space with copies among the reasons for a gain below it.
- Names from the disk are shown cleaned: terminal escapes and invisible characters are dropped and newlines become spaces (`display` in `theme.go`, built on `internal/textsafe`). Renderers start from that copy and never plan from it. `--json` shows the data as found.
- Keep the overview to 80 columns and 20 lines at most.

## 4. JSON contract
- Every command supports `--json` (cleaning itself needs a person at a terminal) and outputs `{"schema_version": "3", "command": "...", "generated_at": "...", "data": {...}, "warnings": [...]}`. Scan details, where relevant, are inside `data`.
- Byte values are integers. Every measurement has a `source`: `measured | tool | estimated | unknown`.
- An opportunity's `bytes` (and so a plan item's `expected_bytes`) is the space removing it is certain to free: for a size measured from the scan, the node's private size when the volume reports it, else its allocated bytes (ADR 0005, stage 2). the suggestion's detail (`e`) carries optional `bytes_lower` and `bytes_upper` when a range was measured (`bytes_upper` is absent when the most is unknown). `explore --projects` keeps `bytes` as allocated and adds `reclaimable_bytes` (omitted when unknown) on artifacts and DerivedData, and `reclaimable_bytes` on each project.
- JSON schemas live in `schema/` (one per command, generated from the Go types) and are contract-tested: `TestSchemasFrozen` fails on any change to an output type, and `TestJSONOutputMatchesSchema` validates real output. Additive changes regenerate them with `go test ./internal/cli -run TestSchemasFrozen -update`; renaming, removing or retyping a field bumps `schema_version`. The MCP tools return the same shapes.

## Discovery sources (`retire`, `/retire`)

Each source reads one place software is installed. Every query is a fixed, read-only command, or a read of a folder. A source that can't run is `absent` (its tool isn't installed); one that fails or times out is `unknown`, with the first line of the error as the reason.

| Category | Source | What it reads |
|---|---|---|
| Apps and system packages | `apps` | `.app` bundles in `/Applications` and `~/Applications` (`Info.plist`) |
| | `brew` | `brew list --formula` and `--cask` |
| | `pkgutil` | installer receipts: `pkgutil --pkgs`, then `--pkg-info` for each |
| | `mas` | App Store apps: `mas list` |
| Language packages | `npm` | `npm ls -g --depth=0 --json` |
| | `pip` | `pip3 list --format=json` |
| | `pipx` | `pipx list --json` |
| | `uv-tool` | `uv tool list` |
| | `gem` | `gem list --local --no-details` |
| | `cargo` | `cargo install --list` |
| Runtimes | `runtimes` | version folders: nvm (`~/.nvm/versions/node`), pyenv, rustup toolchains, and Java JDKs (`/Library/Java/JavaVirtualMachines` and the per-user folder) |
| Programs on PATH | `tools` | executables in the folders on `PATH` that you own; a copy that a package manager already lists is counted once, under the package manager |
| Images and models | `docker` | `docker images` (needs the daemon running) |
| | `ollama` | `ollama list` |

Each install is counted once: a PATH program already listed by a package manager is left out, and an App Store entry for an app that's installed as a bundle is left out.

**Not covered yet:** conda environments and packages, Poetry's own installs, Composer, Maven and Gradle's global tools, Homebrew taps, Docker containers (only images are listed), and anything installed by hand into an unusual folder. These need their own source and tests before they appear.
