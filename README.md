<p align="right"><b>macOS</b></p>

<div align="center">
  <h1>macdoc</h1>
  <p><b>Find out why your Mac is full and slow. Get the space back only when you approve.</b></p>
  <a href="https://github.com/sagnik26/macdoc/stargazers"><img src="https://img.shields.io/github/stars/sagnik26/macdoc?style=flat-square" alt="Stars"></a>
  <a href="https://github.com/sagnik26/macdoc/releases"><img src="https://img.shields.io/github/v/release/sagnik26/macdoc?label=version&style=flat-square" alt="Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square" alt="License"></a>
  <a href="https://github.com/sagnik26/macdoc/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/sagnik26/macdoc/ci.yml?branch=main&label=CI&style=flat-square" alt="CI"></a>
  <a href="https://github.com/sagnik26/macdoc/commits"><img src="https://img.shields.io/github/commit-activity/m/sagnik26/macdoc?style=flat-square" alt="Commits"></a>
  <br><br>
  <img src="docs/assets/macdoc-home.png" width="900" alt="The macdoc home screen in Terminal: the MACDOC wordmark, the last scan, the MCP cleanup status, and the commands in groups: DIAGNOSE, BROWSE, ACT, ON-DEVICE AI and CONNECT.">
  <p><a href="https://macdoc.space">macdoc.space</a> · <a href="#quick-start">Install</a> · <a href="#uninstall">Uninstall</a> · <a href="#use-it-with-claude">Use it with Claude</a> · <a href="#safety">Safety</a> · <a href="docs/README.md">Docs</a></p>
</div>

> macdoc does not send data over the network. It has no telemetry. It removes files only when you approve. You approve at a real Terminal, or in a dialog in the Claude app when MCP cleanup is on. See [PRIVACY.md](PRIVACY.md).

## What it does

Run `macdoc`. Select a command on the home screen. The commands are in groups:

| Group | Command | What it does |
|---|---|---|
| **Diagnose** | `scan` | Checks the full Mac: health, where the space went, and ranked suggestions |
| | `explore` | Shows where the space is, as a folder tree. It only reads |
| **Act** | `reclaim` | Lists what you can clean. You select items and approve |
| | `retire` | Lists installed software and its data folders. You delete what you do not use |
| **On-device AI** | `ask` (Beta) | Tells you in plain English why your Mac is full. The data stays on your Mac |
| **Connect** | `mcp` | Connects Claude. Turns MCP cleanup on or off |
| **Health** | `vitals` | Shows live CPU, memory, disk, network and battery, with a health score |

Each suggestion comes from a fixed recipe. Each one shows its size and the cost to get it back. A size is measured, tool-reported, estimated or unknown. macdoc never shows unknown as zero. `macdoc log` shows each change.

## Quick start

macdoc runs on Intel and Apple Silicon Macs.

**Homebrew**

```bash
brew tap sagnik26/macdoc
brew trust sagnik26/macdoc
brew install macdoc
```

Homebrew asks you to trust a third-party tap one time. `brew trust` does this. The formula is in [sagnik26/homebrew-macdoc](https://github.com/sagnik26/homebrew-macdoc). To update, run `brew upgrade macdoc`.

**Script**

```bash
curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | sh
```

The script checks the sha256 of the download. It installs to `~/.local/bin`. It does not use `sudo`.

**AI agent**

> Install macdoc for me by reading https://raw.githubusercontent.com/sagnik26/macdoc/main/llms.txt

You can also give your agent the skill in [skills/macdoc/SKILL.md](skills/macdoc/SKILL.md). An agent can run the read-only commands. An agent must not use `--yes`, operate `/reclaim`, or delete files.

<details>
<summary><strong>Other install options</strong></summary>

`MACDOC_VERSION` selects a tag from the [releases page](https://github.com/sagnik26/macdoc/releases). `MACDOC_PREFIX` sets a different install folder:

```bash
curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | MACDOC_VERSION=v0.1.0 MACDOC_PREFIX="$HOME/.local" sh
```

To build from source, you need Go 1.27.4 or later:

```bash
git clone https://github.com/sagnik26/macdoc.git && cd macdoc
make install               # installs into ~/.local/bin (BINDIR=/usr/local/bin to change)
```

Shell completion:

```bash
mkdir -p ~/.zfunc && macdoc completion zsh > ~/.zfunc/_macdoc
# then in ~/.zshrc, before compinit: fpath=(~/.zfunc $fpath)
```

`bash` and `fish` work the same way. macdoc is not notarized. If macOS blocks the binary, run `xattr -d com.apple.quarantine ~/.local/bin/macdoc`.

Get macdoc only from Homebrew, this repository, or its [GitHub releases](https://github.com/sagnik26/macdoc/releases).

</details>

### Run

```bash
macdoc                           # The home screen in a terminal; a summary when piped
macdoc scan                      # Read the disk again, then show the full report
macdoc explore                   # Where the space is, from the last scan
macdoc reclaim                   # What you can clean. At a Terminal, select risk types, then press Enter on Clean
macdoc retire                    # Installed software and its data (lists only)
macdoc ask "why is my Mac full"  # Plain-English answer from the on-device model (macOS 26+, Apple Intelligence)
macdoc vitals                    # Live CPU, memory, disk, network, battery, and a health score
macdoc --help                    # Also lists log, quarantine, config, mcp, completion, version
```

### Look before you clean

```bash
macdoc reclaim --dry-run         # List suggestions. Change nothing
macdoc explore --growth          # What got larger since an earlier scan
macdoc explore --projects        # Idle projects and build folders you can rebuild
macdoc vitals --memory           # Is memory the cause of a slow Mac?
macdoc log                       # What macdoc changed
```

All flags, examples and settings are in [docs/product/commands.md](docs/product/commands.md).

## Use it with Claude

`macdoc mcp` is a local MCP server. Claude reads your scan and suggests what to clean.

```bash
claude mcp add macdoc -- macdoc mcp      # Claude Code
```

For Claude Desktop, do these steps:

1. Run `which macdoc` to get the full path.
2. Add macdoc under `"mcpServers"` in `claude_desktop_config.json`:

   ```json
   { "mcpServers": { "macdoc": { "command": "/opt/homebrew/bin/macdoc", "args": ["mcp"] } } }
   ```

3. Restart Claude Desktop.

Ask in plain words. Claude selects the tool:

| Tool | What it reads | Example question |
|---|---|---|
| `get_system_overview` | Hardware, disk, memory, swap and top findings | "How is my Mac doing?" |
| `get_storage_breakdown` | Space by category and risk, and what "System Data" is | "What is System Data on my Mac?" |
| `list_opportunities` | Suggestions, safest first | "What can I safely clean?" |
| `explain_opportunity` | One suggestion: what it is, the risk, how it comes back | "Explain the Go build cache item." |
| `list_projects` | Projects with build folders, idle days and git state | "Which old projects use the most space?" |
| `get_growth_history` | What got larger since an older scan | "What grew this month?" |
| `diagnose_slowness` | If memory makes the Mac slow | "Why is my Mac slow?" |
| `get_audit_log` | What macdoc changed and restored | "What did macdoc change last week?" |
| `refresh_scan` | Starts a new scan. It only reads | "Scan my disk again." |

### MCP cleanup

MCP cleanup is off by default. When it is on, Claude can also clean. Turn it on in the `mcp` page of the home screen, or at a Terminal:

```bash
macdoc config mcp-write on    # asks y/N; needs a real Terminal
macdoc config mcp-write off   # Claude can only read
```

When MCP cleanup is on, Claude gets the `clean_opportunities` tool:

- It cleans SAFE and CAUTION items only, by ID.
- Before it cleans, macdoc shows you a dialog. The dialog lists each item, its size, and the commands you cannot undo. You approve or cancel.
- It does not clean RISKY items, apps, system locations, `.DS_Store` files or advice-only items. For these, use `macdoc reclaim` or `macdoc retire`.
- No MCP tool can change the setting. A change applies in about two seconds ([ADR 0025](docs/decisions/0025-mcp-cleans-after-the-person-approves.md)).

A scan from Claude has the file permissions of the Claude app. It can see less than a scan from Terminal. For a full result, run `macdoc scan` in Terminal. After you upgrade macdoc, restart Claude.

## Safety

| Rule | What it means |
|---|---|
| You approve each removal | At a real Terminal, or in the macdoc dialog when MCP cleanup is on |
| Read-only commands | `scan`, `explore`, `vitals`, printed `retire`, and `reclaim` when piped or with `--dry-run` |
| IDs, not paths | Each cleanup takes suggestion IDs. No command accepts a path to remove |
| Fixed recipes | Each action has a fixed command list. No shell, no `docker system prune`, no `--volumes` |
| Check before each action | macdoc checks each item again just before it acts. It skips an item that changed |
| Protected paths | macdoc never touches system folders, `~/Documents`, `~/Desktop`, iCloud, Mail, Keychains, `.ssh`, `.git`, `.env*` or databases |
| RISKY items | Each one needs its own approval and its ID typed |
| `--yes` | Only `reclaim --tier safe\|caution --yes`. Quarantine moves only. A bare `--yes` is refused |
| Admin steps | Only through the macOS password prompt, one approval each. Never from Claude |
| Audit log | `macdoc log` shows each change |

The full rules and their tests: [SECURITY.md](SECURITY.md), [safety model](docs/safety/safety-model.md), [threat model](docs/safety/threat-model.md).

## Configuration

macdoc does not need a config file. `macdoc config` shows the settings. A setting can only make macdoc stricter or change a time limit. MCP cleanup is the one exception, and only you can turn it on.

| Command | What it does |
|---|---|
| `macdoc config protect ~/work/client` | macdoc never suggests or removes items in that folder |
| `macdoc config set plan_minutes 60` | A plan stays valid for 60 minutes (default 30) |
| `macdoc config hide <id>` | Stops a type of suggestion. `unhide <recipe id>` shows it again. In the dashboard, press `x` |
| `macdoc config mcp-write on\|off` | Turns MCP cleanup on or off |

The settings are in `~/Library/Application Support/macdoc/config.json`. Time limits and Full Disk Access are in [docs/product/commands.md](docs/product/commands.md#configuration).

## Commands in detail

| Command | What it does | Useful flags | In the dashboard |
|---|---|---|---|
| `scan` | Reads the disk again, then shows the full report. Give your terminal Full Disk Access for a full result | `--foreground`, `--workers N` (1–16) | `scan` |
| `explore` | Reads the last scan. A folder argument only sets where to look | `--growth`, `--projects` | A folder tree: `→` opens, `←` closes |
| `reclaim` | Lists items by risk, with size and restore cost. At a Terminal, you select risk types and approve. It never lists an app bundle | `--dry-run`, `--tier safe\|caution --yes` | `space` selects, `a` selects all SAFE and CAUTION, `Enter` removes after a confirmation |
| `retire` | Lists each program and its data folders. The printed command does not delete | `--json` | `Enter` on a program, then Delete or Cancel |
| `ask` (Beta) | Answers from macdoc's findings with Apple's on-device model (macOS 26+, Apple Intelligence). It never cleans. Exit code 3: the model is not available | | A chat. It keeps your last questions in memory only |
| `vitals` | Gives a score from 0 to 100 and the reasons. It never stops a process | `--memory`, `--watch` | Live gauges |

Each command accepts `--json`. The output shapes are in [`schema/`](schema). A section that macdoc cannot read is not shown. Unknown is never zero.

<details>
<summary><strong>Raycast and Alfred launchers</strong></summary>

The launchers run only `macdoc vitals` and `macdoc vitals --memory`. They do not clean or delete.

**Raycast**

1. Open **Raycast Settings > Extensions > Script Commands**.
2. Add the `launchers/raycast` folder of this repository as a script directory.
3. Run **Reload Script Directories**.

**Alfred**

1. In a workflow, add a Keyword input (for example `macdoc`) with an argument.
2. Connect a Run Script action: language `/bin/sh`, with argv, script `/path/to/launchers/alfred/macdoc.sh "$1"`.
3. Connect a Large Type or Copy to Clipboard output.

`status` or `vitals` runs `macdoc vitals`. `slow` or `memory` runs `macdoc vitals --memory`.

</details>

## Uninstall

**1. Before you remove macdoc (optional)**

```bash
macdoc config mcp-write off   # only if you turned on MCP cleanup
macdoc quarantine list        # items that macdoc still holds; restore one with: macdoc quarantine restore <Q-id>
```

If you added macdoc to Claude, remove it: run `claude mcp remove macdoc`, or delete its entry in `claude_desktop_config.json`.

**2. Remove macdoc**

| Installed with | Run |
|---|---|
| Homebrew | `brew uninstall macdoc && brew untap sagnik26/macdoc` |
| The script | `rm -f ~/.local/bin/macdoc ~/.local/bin/macdoc-ask` (or `$MACDOC_PREFIX/bin`) |
| Source | `make uninstall` in the repository |

**3. Remove the data of macdoc (optional)**

The uninstall keeps the macdoc folder: scans, the audit log, settings and the quarantine. To remove it, do step 1 first. Then run:

```bash
rm -rf ~/Library/Application\ Support/macdoc
rm -f ~/.zfunc/_macdoc   # only if you added shell completion
```

## Website

The site, https://macdoc.space, is in [`sitemap/`](sitemap/). It is one static page in the form of a macdoc checkup report. A plain-text copy is at `/index.txt`. It uses Astro and Tailwind. It is separate from the Go code. `make check` does not build it.

```sh
cd sitemap
npm ci
npm run dev      # http://localhost:4321
npm run build    # static output in sitemap/dist/
```

The text and the sample report are in `sitemap/src/content/`. The design rules are in [sitemap/DESIGN.md](sitemap/DESIGN.md). A push to `main` that changes `sitemap/` publishes the site to GitHub Pages.

## Contributing and support

- Read [CONTRIBUTING.md](CONTRIBUTING.md) before you contribute. AI coding agents must read [AGENTS.md](AGENTS.md) first, because macdoc deletes files.
- All documents are in [docs/README.md](docs/README.md): product, [architecture](docs/architecture/architecture.md), safety, decisions and releases.
- Open an [issue](https://github.com/sagnik26/macdoc/issues) for a problem. For a security problem, follow [SECURITY.md](SECURITY.md).
- If macdoc helps you, give it a star.

## License

MIT. See [LICENSE](LICENSE).
