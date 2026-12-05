# 0025: Claude can clean SAFE and CAUTION items over MCP when the person turns MCP cleanup on and approves each cleanup

**Status:** Accepted (owner decision, 2026-12-05). Implemented. Amends [ADR 0001](0001-terminal-only-approval.md) (only a person at a real terminal approves a removal) and §3 of [ADR 0015](0015-no-refresh-plan-apply-mcp-plans.md) (no MCP plan tools). **Recorded in:** `internal/mcp`, `internal/cli`, `internal/config`, `internal/executor`, `AGENTS.md`, `docs/safety/safety-model.md`, `docs/safety/threat-model.md`, the website's MCP section.

## Context

`macdoc mcp` diagnoses and suggests. It cannot clean (ADR 0015). To get space back, the person leaves the chat, runs `macdoc reclaim` or opens the dashboard, and selects again what they asked for. The owner wants an option that lets Claude clean. A person must still approve each removal.

## Terms

- **MCP cleanup:** the setting that lets Claude clean over MCP. It is on or off.
- **Clean:** move an item to quarantine, delete it, or run its recipe's command.
- **Approve:** the person selects Clean in the macdoc dialog. This document does not use "confirm" for this action.

## Decision

1. **MCP cleanup is off by default. Only the person turns it on.** The person uses the dashboard's MCP page or `macdoc config mcp-write on|off`. To turn it on, macdoc needs a real terminal (it refuses piped or redirected input), shows what Claude can and cannot do, and asks y/N. To turn it off, macdoc asks nothing and the change applies at once. The setting stays as the person set it. It has no time limit. No MCP tool can change it.
2. **One new tool, present only while MCP cleanup is on:** `clean_opportunities(ids)`. When the setting changes, the server adds or removes the tool and tells the client (`tools/list_changed`). Each call reads the setting again and refuses if it is off. The tool accepts opportunity IDs only, never a path ([ADR 0002](0002-ids-not-paths.md)).
3. **Claude can clean:** SAFE and CAUTION items, by a quarantine move or by the recipe's own native command (its fixed argv, no shell).
4. **Claude cannot clean:** RISKY items, app bundles and `retire` items, `system` items and all that need `sudo`, the `.DS_Store` sweep, ADVISE items, and items that no recipe covers. The result gives each refused item with a reason and what to do (table below). `list_opportunities` and `explain_opportunity` show for each item if Claude can clean it, and if not, why.
5. **The server asks the person, not Claude.** Before a change, the server shows a dialog in the client (MCP form elicitation, in go-sdk v1.8.0). On protocol 2026-07-28 a server can't send a request while it serves a tool call, so the first call returns the dialog as an input request (multi round-trip, SEP-2322) with a one-time token; the client shows it and calls again with the answer. The SDK asks older clients directly. A token works once and expires after a few minutes. The dialog lists each item with its size and risk. It marks the commands that the person cannot undo. It lists the items that it does not clean. It asks to keep moved items in quarantine (the default) or to delete them now. Only Clean approves. Cancel, a closed dialog, or no answer in a few minutes changes nothing, and the result says that the person canceled. After a cancel, the server does not ask again about the same IDs for a short time.
6. **No dialog, no cleanup.** If the client cannot show the dialog, the tool refuses and tells the person to use `macdoc reclaim` in Terminal. Claude never answers the dialog.
7. **Plans are sealed and checked again, as always.** A plan made over MCP has origin `mcp`. It is single-use, expires in about 15 minutes, and must match the IDs of the call. The executor accepts an `mcp` plan only with the dialog's approval, and only SAFE or CAUTION quarantine moves and native commands. The planner refuses `system` and sweep items, as for a Claude plan. The executor checks each item again just before it acts; on a mismatch it skips the item and writes an audit record ([ADR 0003](0003-executor-is-the-only-mutator.md), safety model §4). The audit record gives the origin, the dialog approval, and the choice to keep or delete.
8. **The plan store accepts origin `mcp`** (store migration 8). **`internal/mcp` still never imports `internal/executor`.** `internal/cli` gives the server a small cleaner when it starts the server. The import guard and the forbidden-call guard do not change.
9. **Where the setting is kept, and how the server reads it.** The setting is `mcp_write` in macdoc's settings file, `~/Library/Application Support/macdoc/config.json` (`config.Config.MCPWrite`). When it is off, the key is not in the file. `macdoc config mcp-write` and the dashboard's MCP page change it through `cli.SetMCPWrite`, which loads the file, sets the field, validates, and writes the file again (owner-only, 0600, synced). The server does not read the file itself: `macdoc mcp` gives it a cleaner (`cli.MCPCleaner`) whose `Enabled()` calls `config.Load`. The server reads it at start and again every 2 seconds (`watchCleanup`, `cleanPollWait`), and adds or removes `clean_opportunities` when the value changes. The cached value only decides the tool list and what `list_opportunities` and `explain_opportunity` say. `clean_opportunities` calls `Enabled()` again before it makes the plan and again after the dialog, before the cleaner runs, so a change takes effect at once. A settings file that cannot be read or is invalid (unknown fields are refused) means off.
10. **The setting is always visible.** The welcome screen, the dashboard's MCP page, the scan view's header, `macdoc config` and `macdoc mcp --help` show it. The server's instructions change with it: when it is on, they say what Claude can clean and that the person does all other cleanups; when it is off, they say how the person turns it on.

## Layout and wording

The text follows ASD-STE100 for about 80%: short sentences, active voice, one term for one meaning, and instructions that start with a verb. Product names, risk tiers and commands stay as they are. The layouts are the target; the final widths follow the terminal.

### Welcome screen (bare `macdoc`)

A second status line shows the setting. A new `mcp` row opens the MCP page. The other rows keep their current text (owner decision); the rows below show the target style for a later change.

```
   A storage doctor for developer Macs. It shows where your disk space
   went. It helps you get space back safely.

   ● Last scan 11h ago · 116 GB in 1.2M files
   ○ MCP cleanup: off.

     scan      Scan your Mac. See health, space and suggestions.
     reclaim   Select items and clean them.
     retire    See installed software. Delete what you do not use.
     explore   See the space as a folder tree.
     vitals    See live CPU, memory, disk, network and battery.
     ask       Ask why your Mac is full. Answers stay on your Mac. (Beta)
   › mcp       Connect Claude. Turn MCP cleanup on or off.

 ↑↓ move · enter open · q quit
```

Later, the welcome menu was put in groups, and `mcp` sits on its own under **CONNECT**; the current layout is in [cli-ux.md §1a](../product/cli-ux.md).

When MCP cleanup is on, the status line is amber: `● MCP cleanup: on. Claude can clean after you approve.`

### MCP page, MCP cleanup off

Three sections. The setting comes first, in a framed card, because it is the one control on the page; then the command and the tools. The switch shows both positions, with the knob at the active end and that label bold, and the key that changes it on the same line, drawn as a keycap (`Press [ space ] to turn on`), so it reads as a toggle with or without color. The frame is grey when off and amber when on. The tool list comes from the server's own list (the one `TestToolList` pins), so the page shows what Claude gets; each tool's TYPE says whether it only reads (`read`, green) or can change the disk (`write`, amber). The command section gives each Claude app its own block, with the steps indented under its name. The Claude Desktop line shows the real path of the running `macdoc`. `c` copies the Claude Code command.

```
 ◆ macdoc  ›  MCP

  ╭─ MCP CLEANUP ────────────────────────────────────────────────────────╮
  │ ▸ OFF  ●━━━━━○  ON                        Press [ space ] to turn on │
  │                                                                      │
  │ When it is on, Claude can clean SAFE and CAUTION items.              │
  │ Before each cleanup, macdoc shows a dialog. You approve or cancel.   │
  │ Claude cannot clean RISKY items, apps or system locations.           │
  │ To clean them, use macdoc reclaim or macdoc retire.                  │
  ╰──────────────────────────────────────────────────────────────────────╯

  COMMAND
    Claude Code  run in Terminal · c copies it
      $ claude mcp add macdoc -- macdoc mcp

    Claude Desktop
      1. In claude_desktop_config.json, under "mcpServers", add:
         "macdoc": {"command": "/opt/homebrew/bin/macdoc", "args": ["mcp"]}
      2. Restart Claude Desktop.

  TOOLS  9 of 10 on
    NAME                    TYPE   WHAT IT DOES
    get_system_overview     read   Shows hardware, disk, memory and findings.
    …
    clean_opportunities     write  Cleans SAFE and CAUTION items after you approve.  off

 space turn MCP cleanup on • c copy command • ↑↓ move • esc back • q quit
```

The `clean_opportunities` row is dim while MCP cleanup is off.

### Turning MCP cleanup on

Space opens a dialog under the card: a thick amber frame, a warning title, what Claude can and cannot do, and two buttons. Keep off comes first and is selected at the start, so Enter alone changes nothing. ←→ or Tab moves between the buttons and Enter confirms; y turns it on and n or esc keeps it off. Other keys do nothing, so a stray key never answers. The selected button has a thick frame and a ▸, so it shows with no color too. Turning it off asks nothing.

```
  ╭─ MCP CLEANUP ────────────────────────────────────────────────────────╮
  │ ▸ OFF  ●━━━━━○  ON                                                   │
  ╰──────────────────────────────────────────────────────────────────────╯
    ┏━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┓
    ┃ ⚠  Turn on MCP cleanup?                                          ┃
    ┃                                                                  ┃
    ┃ Claude can:    Clean SAFE and CAUTION items. You approve each    ┃
    ┃                cleanup in a dialog.                              ┃
    ┃ Claude cannot: Clean RISKY items, apps, system locations,        ┃
    ┃                .DS_Store files or ADVISE items. Accept a path.   ┃
    ┃                                                                  ┃
    ┃ Warning: You cannot undo commands such as brew cleanup.          ┃
    ┃                                                                  ┃
    ┃                                ┏━━━━━━━━━━━━━━┓  ╭─────────────╮ ┃
    ┃                                ┃  ▸ Keep off  ┃  │    Turn on  │ ┃
    ┃                                ┗━━━━━━━━━━━━━━┛  ╰─────────────╯ ┃
    ┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┛

 ←→ choose • enter confirm • y turn on • n/esc keep off
```

### MCP page, MCP cleanup on

On is amber, a caution color, not red.

```
  ╭─ MCP CLEANUP ────────────────────────────────────────────────────────╮
  │ ▸ OFF  ○━━━━━●  ON                       Press [ space ] to turn off │
  │   Claude can clean SAFE and CAUTION items after you approve.         │
  │                                                                      │
  │ Before each cleanup, macdoc shows a dialog in the Claude app.        │
  │ Claude cannot clean RISKY items, apps or system locations.           │
  ╰──────────────────────────────────────────────────────────────────────╯
  …
  TOOLS  10 of 10 on
    NAME                    TYPE   WHAT IT DOES
    …
    clean_opportunities     write  Cleans SAFE and CAUTION items after you approve.  on
```

### Other places that show the setting

```
Welcome screen:   ● MCP cleanup: on. Claude can clean after you approve.
Scan view header: … Space                                  MCP cleanup · on
macdoc config:    mcp_write   on    Claude can clean SAFE and CAUTION items.
```

### The dialog in the chat client

The client draws the dialog, so its look depends on the client. macdoc gives the fields and the text. Names come from the user's disk and are cleaned like any tool result.

```
┌─ macdoc: Clean 4 items (8.2 GB)? ───────────────────────────────┐
│ Move to quarantine or delete                                    │
│   Go build cache              4.1 GB  SAFE                      │
│   Google Chrome cache         3.9 GB  SAFE  Quit Chrome first.  │
│ Run a command. You cannot undo this.                            │
│   brew cleanup --prune=all     29 MB  SAFE                      │
│   npm cache clean --force     115 MB  CAUTION                   │
│ Not cleaned here                                                │
│   Google Chrome (app)  RISKY. Use macdoc retire.                │
│                                                                 │
│ After cleaning:  (•) Keep in quarantine   ( ) Delete now        │
│                                         [Cancel]   [Clean]      │
└─────────────────────────────────────────────────────────────────┘
```

### Refusals in the tool result

Each item that Claude cannot clean comes back with these texts. Claude gives them to the person.

| Kind | Reason | What to do |
|---|---|---|
| RISKY | You must approve this at a terminal. | Run `macdoc reclaim` in Terminal. |
| App | Claude cannot remove apps. | Run `macdoc retire` in Terminal. |
| ADVISE | macdoc cannot remove this item. | Do the steps from `explain_opportunity`. |
| System | This item needs your admin password. | Run `macdoc reclaim` in Terminal. |
| `.DS_Store` | Claude cannot run this sweep. | Run `macdoc reclaim` in Terminal. |
| MCP cleanup off | MCP cleanup is off. | Turn it on in the macdoc dashboard or with `macdoc config mcp-write on`. |
| No dialog | This app cannot show the macdoc dialog. | Run `macdoc reclaim` in Terminal. |
| Cancelled | You canceled the cleanup. Nothing changed. | None. |
| Unknown ID | This ID is not in the last scan. | Call `list_opportunities` again. |

The result has three lists: `cleaned` (with the space freed and the quarantine ID), `skipped` (the item changed after the scan; with the reason and what to do), and `not_allowed_over_mcp` (the table above).

## Consequences

- The person can clean SAFE and CAUTION items from the chat. They approve in a dialog and do not go to Terminal.
- For this one path, approval moves from the terminal to the client's dialog. It is as trustworthy as the client that shows it. A client that cannot show the dialog gets no cleanup.
- `mcp-write` is the first setting that makes macdoc less strict. `macdoc config` says "settings can only make macdoc stricter"; that text and the safety model must change.
- The setting has no time limit, so it can stay on for a long time. The welcome screen, the MCP page and the scan view's header show it so that the person sees it.
- An agent with a shell can edit the settings file directly. The threat model records this.
- The person cannot undo native commands. The dialog says this for each one.
- After an upgrade, MCP cleanup is off for all users. Clients without dialog support work as before.

## Tests

- `internal/mcp/tests.TestToolList` pins the read-only list; `internal/mcp/tests.TestToolListWithMCPCleanup` pins the list with MCP cleanup on, checks `mcp.ToolList` against it, and that the tool comes and goes with the setting.
- `internal/mcp/tests.TestCleanRefusals`: every refused kind (RISKY, app, ADVISE, system, sweep, unknown ID, path, setting off) is refused with the texts above and never reaches the cleaner.
- `internal/mcp/tests.TestCleanNeedsTheDialog`: no dialog support, a cancel, a repeat after a cancel and a late answer change nothing; Clean with "delete now" runs once; the dialog text is cleaned.
- `internal/mcp/tests.TestCleanRefusesForgedApproval`: a made-up token with an "accept" answer changes nothing.
- `internal/mcp/tests.TestListShowsMCPCleanup`: `list_opportunities` gives `mcp_clean`, `mcp_clean_why_not` and `how_to_clean`.
- `internal/executor/tests.TestMCPPlanNeedsDialogApproval` and `internal/executor/tests.TestMCPPlanRefusesRiskyAndPrivileged`, under `MACDOC_SANDBOX`: an `mcp` plan runs only with the dialog's approval, never a RISKY item, and a sweep refuses the whole plan.
- `internal/cli/tests.TestMCPCleanerRunsOnlyTheApprovedPlan`, under `MACDOC_SANDBOX`: the real cleaner refuses with the setting off, a mismatched plan, a plan not made over MCP, and a plan used twice.
- `internal/cli/tests.TestMCPWriteNeedsATerminal` and `internal/cli/tests.TestTUIMCPPage`: turning MCP cleanup on needs a real terminal and y; off asks nothing.
- Golden files `*-mcp-off`, `*-mcp-on` and `*-mcp-asking` for the MCP page, and the welcome screen with its MCP status line and `mcp` row. Nothing drives the dashboard with keys or a pseudo-terminal.
