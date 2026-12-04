<p align="right"><b>macOS</b></p>

<div align="center">
  <h1>macdoc</h1>
  <p><b>Find out why your Mac is full and slow, and get the space back only after you say so.</b></p>
  <a href="https://github.com/sagnik26/macdoc/stargazers"><img src="https://img.shields.io/github/stars/sagnik26/macdoc?style=flat-square" alt="Stars"></a>
  <a href="https://github.com/sagnik26/macdoc/releases"><img src="https://img.shields.io/github/v/release/sagnik26/macdoc?label=version&style=flat-square" alt="Version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square" alt="License"></a>
  <a href="https://github.com/sagnik26/macdoc/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/sagnik26/macdoc/ci.yml?branch=main&label=CI&style=flat-square" alt="CI"></a>
  <a href="https://github.com/sagnik26/macdoc/commits"><img src="https://img.shields.io/github/commit-activity/m/sagnik26/macdoc?style=flat-square" alt="Commits"></a>
</div>

> macdoc makes no network calls of its own and sends no telemetry. It removes files only after a person acts in Terminal. An assistant can suggest a cleanup. It cannot apply one. See [PRIVACY.md](PRIVACY.md).

## Features

- **One terminal UI** for the overview, suggestions, projects, and where the space is
- **Suggestions from a fixed recipe catalog**, each with an honest size and what it costs to get back
- **Retire** lists installed software. In the dashboard, Enter on a program asks Delete or Cancel before its app and data folders go
- **Explore** reads the last scan: a folder tree, what grew, and idle project build folders. It never takes a path as a cleanup target
- **Vitals** shows live CPU, memory, disk, network, and battery, with a health score from fixed rules it prints
- **Ask** in plain English why your Mac is full or slow: Apple's on-device model answers from macdoc's own findings, read-only, and nothing leaves the Mac
- **An audit log** of every change

## Quick Start

macdoc supports Intel and Apple Silicon Macs.

**Install via Homebrew**

```bash
brew tap sagnik26/macdoc
brew trust sagnik26/macdoc
brew install macdoc
```

Newer Homebrew asks you to trust a third-party tap once before it installs from it; `brew trust` does that. The formula lives in the tap repo [sagnik26/homebrew-macdoc](https://github.com/sagnik26/homebrew-macdoc). Update later with `brew upgrade macdoc`.

**Or via script**

```bash
curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | sh
```

The script checks the download's sha256, installs to `~/.local/bin`, and never uses `sudo`.

**With an AI agent**

Tell your agent:

> Install macdoc for me by reading https://raw.githubusercontent.com/sagnik26/macdoc/main/llms.txt

Or give it the skill in [skills/macdoc/SKILL.md](skills/macdoc/SKILL.md). It may run the read-only commands. It must not pass `--yes`, drive `/reclaim`, or delete anything. You clean in Terminal.

```bash
claude mcp add macdoc -- macdoc mcp
```

**Run**

```bash
macdoc                           # Dashboard in a terminal; a summary when piped
macdoc reclaim                   # What can be cleaned. At a Terminal, tick risk types, then Enter on Clean
macdoc retire                    # Installed software and the data that belongs to it (lists only)
macdoc explore                   # Where the space is, from the last scan
macdoc vitals                    # Live CPU, memory, disk, network, battery, and a health score
macdoc scan                      # Read the disk again, then the full report
macdoc ask "why is my Mac full"  # Plain-English answer from the on-device model (macOS 26+, Apple Intelligence)
macdoc --help                    # Also lists log, quarantine, config, schedule, mcp, completion, version
```

**Preview safely**

```bash
macdoc reclaim --dry-run         # List suggestions. Changes nothing, even at a Terminal
macdoc explore --growth          # What grew since an earlier scan
macdoc explore --projects        # Idle projects and rebuildable build folders
macdoc vitals --memory           # Is memory what is slowing the Mac down?
macdoc log                       # What macdoc has already changed
macdoc log --json
```

Flags, examples, configuration, and the launchers are in [docs/product/commands.md](docs/product/commands.md).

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

## Uninstall

**1. Before you remove it (optional)**

```bash
macdoc schedule disable   # only if you turned on the scheduled scan
macdoc quarantine list    # anything still held; put one back with: macdoc quarantine restore <Q-id>
```

**2. Remove macdoc**

Installed with Homebrew:

```bash
brew uninstall macdoc
brew untap sagnik26/macdoc
```

Installed with the script:

```bash
rm -f ~/.local/bin/macdoc ~/.local/bin/macdoc-ask   # or $MACDOC_PREFIX/bin if you set it
```

Built from source: run `make uninstall` in the repository.

**3. Remove macdoc's data (optional)**

Uninstalling leaves macdoc's own folder in place: scans, the audit log, settings and the quarantine. To remove it too, after step 1:

```bash
rm -rf ~/Library/Application\ Support/macdoc
rm -f ~/.zfunc/_macdoc   # only if you added shell completion
```

## Safety

macdoc can remove files. It checks the path, refuses protected places, and asks at a real Terminal before it removes anything.

- `explore`, `vitals`, and `scan` only read. Printed `retire` only lists. `reclaim` only lists unless you are at a real Terminal and confirm, or you pass `--tier safe` or `--tier caution` with `--yes`
- There is no `refresh` command and no `macdoc apply` ([ADR 0015](docs/decisions/0015-no-refresh-plan-apply-mcp-plans.md))
- Cleanups take suggestion IDs, never paths. `--yes` exists only as `reclaim --tier safe|caution --yes`, and it moves SAFE and CAUTION quarantine items with no prompt. A bare `--yes` is refused
- In the dashboard, `/reclaim` lists what its own scan found and removes nothing by itself. You pick items and confirm; each RISKY item needs its ID typed ([ADR 0018](docs/decisions/0018-reclaim-lists-and-asks.md))
- Every action comes from a fixed recipe with an exact command list: no shell, no `docker system prune`, no `--volumes`. Retire in the dashboard is the one built-in exception, and it still goes through the same checks ([ADR 0017](docs/decisions/0017-retire-deletes-by-program.md))
- Each item is checked again immediately before it is touched. Anything that changed is skipped and recorded
- Folders are moved into a private quarantine and deleted at once through the same checks, so a crash never leaves half a folder. Only an entry whose delete was refused stays, and `macdoc quarantine restore` can put it back
- System folders, `~/Documents`, `~/Desktop`, iCloud, Mail, Keychains, `.ssh`, `.git`, `.env*`, and database files are never touched. The one exception is an app bundle directly in `/Applications`, and that has its own confirmation
- Administrator steps run only through the system password prompt, from the system-cleanup list, each with its own confirmation, and never from an assistant
- Every change is in `macdoc log`

The boundaries and the tests that guard them are in [SECURITY.md](SECURITY.md), [docs/safety/safety-model.md](docs/safety/safety-model.md), and [docs/safety/threat-model.md](docs/safety/threat-model.md).

## Configuration

macdoc runs without a config file. Settings can only make it stricter or change timings. `macdoc config` shows them.

- `macdoc config protect ~/work/client` never suggests or removes anything in that folder
- `macdoc config set plan_minutes 60` keeps an internal plan valid longer (default 30)
- `macdoc config hide <id>` stops listing a kind of suggestion. `macdoc config unhide <recipe id>` brings it back. In the dashboard, `x` on a suggestion does the same

Timeouts and Full Disk Access are in [docs/product/commands.md](docs/product/commands.md#configuration).

```bash
MACDOC_TIMEOUT=30 macdoc scan
```

## Features in Detail

### Reclaim

`macdoc reclaim` lists what a recipe can remove, by risk, with the size and the restore cost. At a real Terminal it then asks which risk types to clean. SAFE starts ticked. RISKY is cleaned only when you name it, and then each RISKY item asks y/N on its own and the plan's code is typed. Piped, with `--json`, `--quiet`, or `--dry-run`, it only lists.

`reclaim` does not list an installed app's bundle. That is Retire.

```text
$ macdoc reclaim

 Free & safe ─────────────────────────────────────────────────── 25.2 GB
  O-ab12cd   14.2 GB  Xcode DerivedData · MyApp                     rebuilds on next build
  O-k3m9pq  ~11.0 GB  Docker build cache                            rebuilds on next build

 Needs care ─────────────────────────────────────────── 8.4 GB + unknown
  O-z4n1ty    8.4 GB  Android system image API 29                   re-download ~1.2 GB

 macdoc reclaim (cleans what you choose, after you confirm) · nothing has been changed
```

`--tier safe|caution --yes` cleans that tier with no prompt: quarantine moves only, never RISKY, never a command, never a password. In the dashboard, `/reclaim` asks instead: `space` ticks a row's checkbox, the top row (or `a`) ticks every SAFE and CAUTION item, `Enter` removes the ticked items (or the highlighted one) after a confirmation, and `esc` stops a running removal.

### Retire

`macdoc retire` lists each program and the data folders that belong to it. The printed command does not delete.

In the dashboard, Enter on a program asks once, lists the app bundle and those data folders, and waits for Enter (delete) or Esc (cancel). An app macOS won't let macdoc move is skipped and logged. Universal apps that still carry an Intel slice are reported in `retire --json` as advice only: macdoc does not remove the slice ([ADR 0010](docs/decisions/0010-slimming-universal-apps.md)).

### Explore

`macdoc explore` reads the latest scan. It does not rescan, and a folder argument is only where to look, never a cleanup target. `--growth` shows what grew. `--projects` lists idle projects and rebuildable build folders such as `node_modules` and DerivedData. Projects in protected folders are listed and never touched.

In the dashboard, Enter on the Space tab opens the same scan as a folder tree: `→` or Enter opens a folder, `←` closes it, Backspace goes up, Esc closes the page.

### Vitals

`macdoc vitals` is read-only. It scores the Mac from 0 to 100 and prints why the score is lower. A section it could not read is left out, never shown as zero. It lists zombie parents and busy processes and never ends one. `--memory` answers whether memory is what is slowing the Mac. `--watch` repeats the reading.

<details>
<summary><strong>JSON</strong></summary>

Every command supports `--json`. The shapes are frozen in [`schema/`](schema).

- `macdoc vitals --json` is one status snapshot
- `macdoc vitals --watch --interval 2s --json` is newline-delimited JSON
- `macdoc explore --json` reports `complete`, `partial`, or `unavailable`
- `macdoc log --json` includes a `run` ID shared by everything one command did

A section that could not be read is omitted. Unknown is never zero.

</details>

### Ask

`macdoc ask "<question>"` answers questions about the disk and memory in plain English, with Apple's on-device model (macOS 26 or later, Apple Intelligence on). It answers only from macdoc's own findings, points at suggestions by ID, never cleans anything, and scans first when the last scan is over 12 hours old. In the dashboard, `/ask` opens a chat that remembers your last few questions, in memory only. Without the model it says why and exits with code 3. Details: [docs/product/commands.md](docs/product/commands.md#ask).

### Scan

`macdoc scan` always reads the disk again, then prints the full report. It does not ask whether to reuse the last scan. `--foreground` scans at normal priority. `--workers N` sets how many directory readers run (1 to 16). For a complete result, give your terminal Full Disk Access. Without it, macdoc says how much it could not see.

## Quick Launchers

<details>
<summary><strong>Raycast and Alfred setup</strong></summary>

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

## Website

The project site, https://macdoc.space, lives in [`sitemap/`](sitemap/). It is one static page, laid out as a sample macdoc checkup report, plus a plain-text copy at `/index.txt`. It is built with Astro and Tailwind and has one theme (night). It is separate from the Go code: it does not change how macdoc runs, and `make check` does not build it.

```sh
cd sitemap
npm ci
npm run dev      # http://localhost:4321
npm run build    # static output in sitemap/dist/
```

The page copy and the sample report data are in `sitemap/src/content/`. The design rules are in [sitemap/DESIGN.md](sitemap/DESIGN.md), and setup notes, including the fonts still to add, are in [sitemap/README.md](sitemap/README.md). A push to `main` that changes `sitemap/` publishes the site to GitHub Pages (`.github/workflows/site.yml`).

## Community

Rules for people are in [CONTRIBUTING.md](CONTRIBUTING.md). AI coding agents should read [AGENTS.md](AGENTS.md) first, because macdoc deletes files on people's Macs.

Thanks to everyone who helped: the [contributors](https://github.com/sagnik26/macdoc/graphs/contributors).

## Support

- If macdoc helped you, give it a star and [share it](https://github.com/sagnik26/macdoc)
- Open an [issue](https://github.com/sagnik26/macdoc/issues) for anything that looks wrong or unsafe
- For a security problem, follow [SECURITY.md](SECURITY.md) instead of opening a public issue
- All documentation is indexed in [docs/README.md](docs/README.md): the product docs, the [architecture](docs/architecture/architecture.md) and its data flows, the safety model, the decision records and the release guide. The long command write-up is [docs/product/commands.md](docs/product/commands.md)

## License

macdoc is open source under the MIT license; see [LICENSE](LICENSE).
