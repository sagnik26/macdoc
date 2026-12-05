<p align="right"><b>macOS</b></p>

<div align="center">
  <h1>macdoc</h1>
  <p><b>Find out why your Mac is full and slow, and get the space back only after you say so.</b></p>
  <a href="https://github.com/sagnik26/macdoc/stargazers"><img src="https://img.shields.io/github/stars/sagnik26/macdoc?style=flat-square" alt="Stars"></a>
  <a href="https://github.com/sagnik26/macdoc/releases"><img src="https://img.shields.io/github/v/release/sagnik26/macdoc?label=version&style=flat-square" alt="Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square" alt="License"></a>
  <a href="https://github.com/sagnik26/macdoc/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/sagnik26/macdoc/ci.yml?branch=main&label=CI&style=flat-square" alt="CI"></a>
  <a href="https://github.com/sagnik26/macdoc/commits"><img src="https://img.shields.io/github/commit-activity/m/sagnik26/macdoc?style=flat-square" alt="Commits"></a>
  <br><br>
  <img src="docs/assets/macdoc-home.png" width="900" alt="The macdoc home screen in Terminal: the MACDOC wordmark, the last scan, the MCP cleanup status, and the commands in groups: DIAGNOSE, BROWSE, ACT, ON-DEVICE AI and CONNECT.">
  <p><a href="https://macdoc.space">macdoc.space</a> · <a href="#quick-start">Install</a> · <a href="#use-it-with-claude">Use it with Claude</a> · <a href="#safety">Safety</a> · <a href="docs/README.md">Docs</a></p>
</div>

> macdoc makes no network calls of its own and sends no telemetry. It removes files only after you approve: at a real Terminal, or, if you turn on MCP cleanup, in a dialog Claude's app shows you for each cleanup. See [PRIVACY.md](PRIVACY.md).

## What it does

Run `macdoc` and pick a command from the home screen. The commands are grouped by what they do:

| Group | Command | What it does |
|---|---|---|
| **Diagnose** | `scan` | Checks the whole Mac: health, where the space went, ranked suggestions |
| | `explore` | Shows where the space is, as a folder tree you can open. Read-only |
| **Act** | `reclaim` | Lists what can be cleaned; you pick items and approve before anything goes |
| | `retire` | Installed software and the data folders that belong to it; delete what you don't need |
| **On-device AI** | `ask` (Beta) | Answers "why is my Mac full?" in plain English with Apple's on-device model. Nothing leaves the Mac |
| **Connect** | `mcp` | Connects Claude, and turns MCP cleanup on or off |
| **Health** | `vitals` | Live CPU, memory, disk, network and battery, with a health score |

Every suggestion comes from a fixed recipe catalog, with an honest size (measured, tool-reported, estimated or unknown, never a fake zero) and what it costs to get back. Every change is in an audit log, `macdoc log`.

## Quick start

macdoc runs on Intel and Apple Silicon Macs.

**Homebrew**

```bash
brew tap sagnik26/macdoc
brew trust sagnik26/macdoc
brew install macdoc
```

Newer Homebrew asks you to trust a third-party tap once; `brew trust` does that. The formula is in [sagnik26/homebrew-macdoc](https://github.com/sagnik26/homebrew-macdoc). Update with `brew upgrade macdoc`.

**Script**

```bash
curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | sh
```

The script checks the download's sha256, installs to `~/.local/bin`, and never uses `sudo`.

**With an AI agent**

> Install macdoc for me by reading https://raw.githubusercontent.com/sagnik26/macdoc/main/llms.txt

Or give it the skill in [skills/macdoc/SKILL.md](skills/macdoc/SKILL.md). An agent may run the read-only commands. It must not pass `--yes`, drive `/reclaim`, or delete anything.

<details>
<summary><strong>Other install options</strong></summary>

`MACDOC_VERSION` selects a tag from the [releases page](https://github.com/sagnik26/macdoc/releases). `MACDOC_PREFIX` installs somewhere other than `~/.local`:

```bash
curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | MACDOC_VERSION=v0.1.0 MACDOC_PREFIX="$HOME/.local" sh
```

Building from source needs Go 1.27.4 or newer:

```bash
git clone https://github.com/sagnik26/macdoc.git && cd macdoc
make install               # installs into ~/.local/bin (BINDIR=/usr/local/bin to change)
```

Shell completion:

```bash
mkdir -p ~/.zfunc && macdoc completion zsh > ~/.zfunc/_macdoc
# then in ~/.zshrc, before compinit: fpath=(~/.zfunc $fpath)
```

`bash` and `fish` work the same way. macdoc is not notarized yet: if macOS blocks a downloaded binary, run `xattr -d com.apple.quarantine ~/.local/bin/macdoc`.

macdoc is only distributed through Homebrew, this repository, and its [GitHub releases](https://github.com/sagnik26/macdoc/releases).

</details>

### Run

```bash
macdoc                           # The home screen in a terminal; a summary when piped
macdoc scan                      # Read the disk again, then the full report
macdoc explore                   # Where the space is, from the last scan
macdoc reclaim                   # What can be cleaned. At a Terminal, tick risk types, then Enter on Clean
macdoc retire                    # Installed software and the data that belongs to it (lists only)
macdoc ask "why is my Mac full"  # Plain-English answer from the on-device model (macOS 26+, Apple Intelligence)
macdoc vitals                    # Live CPU, memory, disk, network, battery, and a health score
macdoc --help                    # Also lists log, quarantine, config, schedule, mcp, completion, version
```

### Look before you clean

```bash
macdoc reclaim --dry-run         # List suggestions. Changes nothing, even at a Terminal
macdoc explore --growth          # What grew since an earlier scan
macdoc explore --projects        # Idle projects and rebuildable build folders
macdoc vitals --memory           # Is memory what is slowing the Mac down?
macdoc log                       # What macdoc has already changed
```

Flags, examples, configuration and the launchers are in [docs/product/commands.md](docs/product/commands.md).

## Use it with Claude

`macdoc mcp` is a local MCP server. Claude can read your scan and suggest what to clean.

```bash
claude mcp add macdoc -- macdoc mcp      # Claude Code
```

For Claude Desktop, add macdoc to `claude_desktop_config.json` under `"mcpServers"`, with the full path `which macdoc` prints, then restart the app:

```json
{ "mcpServers": { "macdoc": { "command": "/opt/homebrew/bin/macdoc", "args": ["mcp"] } } }
```

Ask in plain words, and Claude picks the tool:

| Tool | What it reads | Try asking |
|---|---|---|
| `get_system_overview` | Hardware, disk, memory, swap and top findings | "How is my Mac doing?" |
| `get_storage_breakdown` | Space by category and risk, and "System Data" decoded | "What is System Data on my Mac?" |
| `list_opportunities` | Suggestions, safest first | "What can I safely clean?" |
| `explain_opportunity` | One suggestion: what it is, the risk, how it comes back | "Explain the Go build cache item." |
| `list_projects` | Projects with build folders, idle days and git state | "Which old projects take the most space?" |
| `get_growth_history` | What grew since an older scan | "What grew this month?" |
| `diagnose_slowness` | Whether memory is slowing the Mac | "Why is my Mac slow?" |
| `get_audit_log` | What macdoc changed and restored | "What did macdoc change last week?" |
| `refresh_scan` | Starts a new read-only scan | "Scan my disk again." |

**MCP cleanup** (off by default) lets Claude clean too. Turn it on in the home screen's `mcp` page, or at a Terminal:

```bash
macdoc config mcp-write on    # asks y/N; needs a real Terminal
macdoc config mcp-write off   # Claude can only read again
```

While it is on, Claude gets one more tool, `clean_opportunities`. It cleans **SAFE and CAUTION items only**, by ID, and only after you approve a dialog that lists each item with its size and marks the commands you can't undo. It can't clean RISKY items, apps, system locations, `.DS_Store` files or advice-only items; for those, Claude tells you to use `macdoc reclaim` or `macdoc retire`. The setting is shown on the home screen, takes effect within about two seconds, and no MCP tool can change it ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md)).

A scan started from Claude has the Claude app's file permissions and may see less; for the full picture, run `macdoc scan` in Terminal. Restart Claude after you upgrade macdoc.

## Safety

macdoc can remove files. It checks every path, refuses protected places, and asks before it removes anything.

- `scan`, `explore` and `vitals` only read. Printed `retire` only lists. `reclaim` only lists unless you are at a real Terminal and confirm, or you pass `--tier safe` or `--tier caution` with `--yes`
- Cleanups take suggestion IDs, never paths. `--yes` exists only as `reclaim --tier safe|caution --yes`, and it moves SAFE and CAUTION quarantine items with no prompt. A bare `--yes` is refused
- In the dashboard, `/reclaim` lists what its own scan found and removes nothing by itself. You pick items and confirm; each RISKY item needs its ID typed ([ADR 0018](docs/decisions/0018-reclaim-lists-and-asks.md))
- Claude cleans only with MCP cleanup on, only SAFE and CAUTION items, and only after you approve macdoc's dialog. No dialog, no cleanup ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md))
- Every action comes from a fixed recipe with an exact command list: no shell, no `docker system prune`, no `--volumes`. Retire in the dashboard is the one built-in exception, and it still goes through the same checks ([ADR 0017](docs/decisions/0017-retire-deletes-by-program.md))
- Each item is checked again immediately before it is touched. Anything that changed is skipped and recorded
- Folders are moved into a private quarantine and deleted at once through the same checks, so a crash never leaves half a folder. Only an entry whose delete was refused stays, and `macdoc quarantine restore` can put it back
- System folders, `~/Documents`, `~/Desktop`, iCloud, Mail, Keychains, `.ssh`, `.git`, `.env*` and database files are never touched. The one exception is an app bundle directly in `/Applications`, and that has its own confirmation
- Administrator steps run only through the system password prompt, from the system-cleanup list, each with its own confirmation, and never from Claude
- Every change is in `macdoc log`

The boundaries and the tests that guard them are in [SECURITY.md](SECURITY.md), [docs/safety/safety-model.md](docs/safety/safety-model.md) and [docs/safety/threat-model.md](docs/safety/threat-model.md).

## Configuration

macdoc runs without a config file. `macdoc config` shows the settings. They only make macdoc stricter or change timings, with one exception: MCP cleanup, which only you can turn on.

- `macdoc config protect ~/work/client` never suggests or removes anything in that folder
- `macdoc config set plan_minutes 60` keeps an internal plan valid longer (default 30)
- `macdoc config hide <id>` stops listing a kind of suggestion; `macdoc config unhide <recipe id>` brings it back. In the dashboard, `x` on a suggestion does the same
- `macdoc config mcp-write on|off` turns MCP cleanup on or off (see [Use it with Claude](#use-it-with-claude))

Settings live in `~/Library/Application Support/macdoc/config.json`. Timeouts and Full Disk Access are in [docs/product/commands.md](docs/product/commands.md#configuration).

```bash
MACDOC_TIMEOUT=30 macdoc scan
```

## Commands in detail

### Scan

`macdoc scan` always reads the disk again, then prints the full report. `--foreground` scans at normal priority. `--workers N` sets how many directory readers run (1 to 16). For a complete result, give your terminal Full Disk Access. Without it, macdoc says how much it could not see.

### Explore

`macdoc explore` reads the latest scan. It does not rescan, and a folder argument is only where to look, never a cleanup target. `--growth` shows what grew. `--projects` lists idle projects and rebuildable build folders such as `node_modules` and DerivedData. Projects in protected folders are listed and never touched.

In the dashboard, the same scan opens as a folder tree: `→` or Enter opens a folder, `←` closes it, Backspace goes up, Esc closes the page.

### Reclaim

`macdoc reclaim` lists what a recipe can remove, by risk, with the size and the restore cost. At a real Terminal it then asks which risk types to clean. SAFE starts ticked. RISKY is cleaned only when you name it, and then each RISKY item asks y/N on its own and the plan's code is typed. Piped, with `--json`, `--quiet` or `--dry-run`, it only lists. It never lists an installed app's bundle; that is Retire.

```text
$ macdoc reclaim

 Free & safe ─────────────────────────────────────────────────── 25.2 GB
  O-ab12cd   14.2 GB  Xcode DerivedData · MyApp                     rebuilds on next build
  O-k3m9pq  ~11.0 GB  Docker build cache                            rebuilds on next build

 Needs care ─────────────────────────────────────────── 8.4 GB + unknown
  O-z4n1ty    8.4 GB  Android system image API 29                   re-download ~1.2 GB

 macdoc reclaim (cleans what you choose, after you confirm) · nothing has been changed
```

`--tier safe|caution --yes` cleans that tier with no prompt: quarantine moves only, never RISKY, never a command, never a password. In the dashboard, `/reclaim` asks instead: `space` ticks a row, the top row (or `a`) ticks every SAFE and CAUTION item, `Enter` removes the ticked items (or the highlighted one) after a confirmation, and `esc` stops a running removal.

### Retire

`macdoc retire` lists each program and the data folders that belong to it. The printed command does not delete.

In the dashboard, Enter on a program lists its app bundle and data folders and waits for Enter (delete) or Esc (cancel). An app macOS won't let macdoc move is skipped and logged. Universal apps that still carry an Intel slice are reported in `retire --json` as advice only ([ADR 0010](docs/decisions/0010-slimming-universal-apps.md)).

### Ask (Beta)

`macdoc ask "<question>"` answers questions about the disk and memory in plain English, with Apple's on-device model (macOS 26 or later, Apple Intelligence on). It answers only from macdoc's own findings, points at suggestions by ID, never cleans anything, and scans first when the last scan is over 12 hours old. In the dashboard, `/ask` opens a chat that remembers your last few questions, in memory only. Without the model it says why and exits with code 3. Details: [docs/product/commands.md](docs/product/commands.md#ask).

### Vitals

`macdoc vitals` is read-only. It scores the Mac from 0 to 100 and says why the score is lower. A section it could not read is left out, never shown as zero. It lists zombie parents and busy processes and never ends one. `--memory` answers whether memory is what is slowing the Mac. `--watch` repeats the reading.

<details>
<summary><strong>JSON output</strong></summary>

Every command supports `--json`. The shapes are frozen in [`schema/`](schema).

- `macdoc vitals --json` is one status snapshot
- `macdoc vitals --watch --interval 2s --json` is newline-delimited JSON
- `macdoc explore --json` reports `complete`, `partial` or `unavailable`
- `macdoc log --json` includes a `run` ID shared by everything one command did

A section that could not be read is omitted. Unknown is never zero.

</details>

<details>
<summary><strong>Raycast and Alfred launchers</strong></summary>

The launchers only run `macdoc vitals` and `macdoc vitals --memory`. They never clean or delete.

**Raycast**

1. Open **Raycast Settings > Extensions > Script Commands**.
2. Add the repository's `launchers/raycast` folder as a script directory.
3. Run **Reload Script Directories** in Raycast.

The scripts are titled `macdoc vitals` and `macdoc vitals memory`.

**Alfred**

1. In an Alfred workflow, add a Keyword input (for example `macdoc`) with an argument.
2. Connect a Run Script action: language `/bin/sh`, with argv, script `/path/to/launchers/alfred/macdoc.sh "$1"`.
3. Connect a Large Type or Copy to Clipboard output.

`status` or `vitals` runs `macdoc vitals`. `slow` or `memory` runs `macdoc vitals --memory`.

</details>

## Uninstall

**1. Before you remove it (optional)**

```bash
macdoc schedule disable       # only if you turned on the scheduled scan
macdoc config mcp-write off   # only if you turned on MCP cleanup
macdoc quarantine list        # anything still held; put one back with: macdoc quarantine restore <Q-id>
```

If you added macdoc to Claude, remove it there too: `claude mcp remove macdoc`, or delete its entry from `claude_desktop_config.json`.

**2. Remove macdoc**

| Installed with | Run |
|---|---|
| Homebrew | `brew uninstall macdoc && brew untap sagnik26/macdoc` |
| The script | `rm -f ~/.local/bin/macdoc ~/.local/bin/macdoc-ask` (or `$MACDOC_PREFIX/bin` if you set it) |
| Source | `make uninstall` in the repository |

**3. Remove macdoc's data (optional)**

Uninstalling leaves macdoc's own folder in place: scans, the audit log, settings and the quarantine. To remove it too, after step 1:

```bash
rm -rf ~/Library/Application\ Support/macdoc
rm -f ~/.zfunc/_macdoc   # only if you added shell completion
```

## Website

The project site, https://macdoc.space, lives in [`sitemap/`](sitemap/). It is one static page, laid out as a sample macdoc checkup report, plus a plain-text copy at `/index.txt`. It is built with Astro and Tailwind, is separate from the Go code, and `make check` does not build it.

```sh
cd sitemap
npm ci
npm run dev      # http://localhost:4321
npm run build    # static output in sitemap/dist/
```

The page copy and the sample report are in `sitemap/src/content/`, the design rules in [sitemap/DESIGN.md](sitemap/DESIGN.md), and setup notes in [sitemap/README.md](sitemap/README.md). A push to `main` that changes `sitemap/` publishes the site to GitHub Pages (`.github/workflows/site.yml`).

## Contributing and support

- Rules for people are in [CONTRIBUTING.md](CONTRIBUTING.md). AI coding agents should read [AGENTS.md](AGENTS.md) first, because macdoc deletes files on people's Macs
- All documentation is indexed in [docs/README.md](docs/README.md): the product docs, the [architecture](docs/architecture/architecture.md) and its data flows, the safety model, the decision records and the release guide
- Open an [issue](https://github.com/sagnik26/macdoc/issues) for anything that looks wrong or unsafe. For a security problem, follow [SECURITY.md](SECURITY.md) instead
- If macdoc helped you, give it a star and [share it](https://github.com/sagnik26/macdoc). Thanks to all the [contributors](https://github.com/sagnik26/macdoc/graphs/contributors)

## License

macdoc is open source under the MIT license; see [LICENSE](LICENSE).
