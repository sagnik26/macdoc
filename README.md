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

<p align="center">
  <img src="./docs/img/overview.png" alt="macdoc dashboard overview, drawn from the test fixtures" width="1000" />
</p>

> The pictures on this page are the dashboard drawn by macdoc's own UI code from its test fixtures (a sample scan named MacBookAir10,1). They are not a recording of someone's Mac. Sizes in the pictures are fixture data.

> macdoc makes no network calls of its own and sends no telemetry. It removes files only after a person acts in Terminal. An assistant can suggest a cleanup. It cannot apply one. See [PRIVACY.md](PRIVACY.md).

## Features

- **One terminal UI** for the overview, suggestions, projects, and where the space is
- **Suggestions from a fixed recipe catalog**, each with an honest size and what it costs to get back
- **Retire** lists installed software. In the dashboard, Enter on a program asks Delete or Cancel before its app and data folders go
- **Explore** reads the last scan: a folder tree, what grew, and idle project build folders. It never takes a path as a cleanup target
- **Vitals** shows live CPU, memory, disk, network, and battery, with a health score from fixed rules it prints
- **An audit log and a quarantine** you can restore while the entry is still there

## Quick Start

macdoc supports Intel and Apple Silicon Macs.

**Install via Homebrew**

```bash
brew install sagnik26/macdoc/macdoc
```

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

Flags, examples, configuration, and the launchers are in [docs/COMMANDS.md](docs/COMMANDS.md).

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

<p align="center">
  <img src="./docs/img/demo.gif" alt="Fixture screens of the overview, suggestions, space, vitals, and retire pages, in that order" width="1000" />
</p>

## Safety

macdoc can remove files. It checks the path, refuses protected places, and asks at a real Terminal before it removes anything.

- `explore`, `vitals`, and `scan` only read. Printed `retire` only lists. `reclaim` only lists unless you are at a real Terminal and confirm, or you pass `--tier safe` or `--tier caution` with `--yes`
- There is no `refresh` command and no `macdoc apply` ([ADR 0015](docs/adr/0015-no-refresh-plan-apply-mcp-plans.md))
- Cleanups take suggestion IDs, never paths. `--yes` exists only as `reclaim --tier safe|caution --yes`, and it moves SAFE and CAUTION quarantine items with no prompt. A bare `--yes` is refused
- In the dashboard, `/reclaim` cleans SAFE and CAUTION quarantine items after its own scan. `esc` stops the rest. RISKY items are not part of that run
- Every action comes from a fixed recipe with an exact command list: no shell, no `docker system prune`, no `--volumes`. Retire in the dashboard is the one built-in exception, and it still goes through the same checks ([ADR 0017](docs/adr/0017-retire-deletes-by-program.md))
- Each item is checked again immediately before it is touched. Anything that changed is skipped and recorded
- Folders go to a private quarantine and are deleted through the same checks. `macdoc quarantine restore` puts one back while it is there
- System folders, `~/Documents`, `~/Desktop`, iCloud, Mail, Keychains, `.ssh`, `.git`, `.env*`, and database files are never touched. The one exception is an app bundle directly in `/Applications`, and that has its own confirmation
- Administrator steps run only through the system password prompt, from the system-cleanup list, each with its own confirmation, and never from an assistant
- Every change is in `macdoc log`

The boundaries and the tests that guard them are in [SECURITY.md](SECURITY.md), [docs/SAFETY_MODEL.md](docs/SAFETY_MODEL.md), and [docs/THREAT_MODEL.md](docs/THREAT_MODEL.md).

## Configuration

macdoc runs without a config file. Settings can only make it stricter or change timings. `macdoc config` shows them.

- `macdoc config protect ~/work/client` never suggests or removes anything in that folder
- `macdoc config set plan_minutes 60` keeps an internal plan valid longer (default 30)
- `macdoc config hide <id>` stops listing a kind of suggestion. `macdoc config unhide <recipe id>` brings it back. In the dashboard, `x` on a suggestion does the same

Timeouts and Full Disk Access are in [docs/COMMANDS.md](docs/COMMANDS.md#configuration).

```bash
MACDOC_TIMEOUT=30 macdoc scan
```

## Features in Detail

The pictures are fixture screens. The text examples are shortened output from the same fixtures. What you see on your Mac depends on your disk.

### Reclaim

`macdoc reclaim` lists what a recipe can remove, by risk, with the size and the restore cost. At a real Terminal it then asks which risk types to clean. SAFE starts ticked. RISKY is cleaned only when you name it, and each RISKY item asks on its own, including typing that item's ID. Piped, with `--json`, `--quiet`, or `--dry-run`, it only lists.

`reclaim` does not list an installed app's bundle. That is Retire.

<p align="center">
  <img src="./docs/img/suggestions.png" alt="Suggestions tab from the test fixture: SAFE, RISKY, and ADVICE rows" width="1000" />
</p>

```text
$ macdoc reclaim

 Free & safe ─────────────────────────────────────────────────── 25.2 GB
  O-ab12cd   14.2 GB  Xcode DerivedData · MyApp                     rebuilds on next build
  O-k3m9pq  ~11.0 GB  Docker build cache                            rebuilds on next build

 Needs care ─────────────────────────────────────────── 8.4 GB + unknown
  O-z4n1ty    8.4 GB  Android system image API 29                   re-download ~1.2 GB

 macdoc reclaim (cleans what you choose, after you confirm) · nothing has been changed
```

`--tier safe|caution --yes` cleans that tier with no prompt: quarantine moves only, never RISKY, never a command, never a password. In the dashboard, `/reclaim` does the same SAFE and CAUTION run after its own scan. `esc` stops the rest.

### Retire

`macdoc retire` lists each program and the data folders that belong to it. The printed command does not delete.

In the dashboard, Enter on a program asks once, lists the app bundle and those data folders, and waits for Enter (delete) or Esc (cancel). Apple's apps and Mac App Store apps are never offered. Universal apps that still carry an Intel slice are reported as advice only: macdoc does not remove the slice ([ADR 0010](docs/adr/0010-slimming-universal-apps.md)).

<p align="center">
  <img src="./docs/img/retire.png" alt="Retire page from the test fixture" width="1000" />
</p>

### Explore

`macdoc explore` reads the latest scan. It does not rescan, and a folder argument is only where to look, never a cleanup target. `--growth` shows what grew. `--projects` lists idle projects and rebuildable build folders such as `node_modules` and DerivedData. Projects in protected folders are listed and never touched.

In the dashboard, Enter on the Space tab opens the same scan as a folder tree: `→` or Enter opens a folder, `←` closes it, Backspace goes up, Esc closes the page.

<p align="center">
  <img src="./docs/img/space.png" alt="Space tab from the test fixture, the disk view before the folder tree" width="1000" />
</p>

The picture is the Space tab. The folder tree is a later page of the same scan; this fixture set does not include a still of that page.

### Vitals

`macdoc vitals` is read-only. It scores the Mac from 0 to 100 and prints why the score is lower. A section it could not read is left out, never shown as zero. It lists zombie parents and busy processes and never ends one. `--memory` answers whether memory is what is slowing the Mac. `--watch` repeats the reading.

<p align="center">
  <img src="./docs/img/vitals.png" alt="Vitals page from the test fixture. Only CPU was filled in; the other probes say they could not be read" width="1000" />
</p>

The fixture reading fills in CPU and leaves the other probes unread, which is why the page says they could not be read. On a Mac those lines are the live numbers.

<details>
<summary><strong>JSON</strong></summary>

Every command supports `--json`. The shapes are frozen in [`schema/`](schema/).

- `macdoc vitals --json` is one status snapshot
- `macdoc vitals --watch --interval 2s --json` is newline-delimited JSON
- `macdoc explore --json` reports `complete`, `partial`, or `unavailable`
- `macdoc log --json` includes a `run` ID shared by everything one command did

A section that could not be read is omitted. Unknown is never zero.

</details>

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

## Community

Rules for people are in [CONTRIBUTING.md](CONTRIBUTING.md). AI coding agents should read [AGENTS.md](AGENTS.md) first, because macdoc deletes files on people's Macs.

Thanks to everyone who helped: the [contributors](https://github.com/sagnik26/macdoc/graphs/contributors).

## Support

- If macdoc helped you, give it a star and [share it](https://github.com/sagnik26/macdoc)
- Open an [issue](https://github.com/sagnik26/macdoc/issues) for anything that looks wrong or unsafe
- For a security problem, follow [SECURITY.md](SECURITY.md) instead of opening a public issue
- Design notes, the recipe catalog, and the decision records are under [docs/](docs/ARCHITECTURE.md). The long command write-up is [docs/COMMANDS.md](docs/COMMANDS.md)

## License

macdoc is open source under the MIT license; see [LICENSE](LICENSE).
