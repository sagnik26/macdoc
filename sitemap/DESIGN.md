# DESIGN.md: macdoc site design system

The macdoc site is a "checkup report": a calm, printed medical-chart look for a tool that diagnoses a Mac before it cleans anything. Source of truth in code: `src/styles/tokens.css` (values), `src/styles/global.css` (components), `tailwind.config.mjs` (Tailwind mapping). If this file and the code disagree, the code wins.

## 1. Visual theme and atmosphere

- **Mood:** quiet, factual, trustworthy. A warm paper page with ink text, thin rules and one purple accent, like a lab report. It is not a "cleaner app": no bright badges, no scare colors, no stock illustrations.
- **Two themes:** `paper` (default, light) and `night` (opt-in). Set with `<html data-theme="paper|night">`; the choice is stored in `localStorage` key `macdoc-theme`. Tailwind's `dark:` variant is not used.
- **Brand link to the CLI:** the accent, gradient, title chip and status colors come from the macdoc repo (`internal/cli/theme.go`, `docs/DESIGN_SYSTEM.md`). The Terminal panels on the page always look like the real app, in both themes.
- **Density:** generous space between sections, tight inside a group. One idea per section. Squint test: the biggest things on screen should be the headline, the install box and the screenshot.
- **Depth:** flat. No shadows (`box-shadow: none`). Structure comes from 1px rules, background steps (`bg` to `sheet` to `well`) and one strong ink rule above each report section.

## 2. Color palette and roles

All colors are CSS variables. Use the variable, never the hex.

### Surfaces, ink and rules
| Role | Variable | Paper | Night |
|---|---|---|---|
| Page background | `--c-bg` | #F6F2EA | #15140F |
| Raised sheet (cards, inputs) | `--c-sheet` | #FBF8F2 | #1C1A15 |
| Inset well (code, tracks) | `--c-well` | #EEE9DE | #24221C |
| Hairline rule | `--c-rule` | #DCD5C7 | #353128 |
| Strong rule (borders that must be seen) | `--c-rule-strong` | #8A8374 | #77705F |
| Ink (primary text) | `--c-ink` | #1C1A16 | #EDE8DD |
| Ink 2 (secondary text) | `--c-ink-2` | #4A453D | #BDB6A7 |
| Ink 3 (labels, notes) | `--c-ink-3` | #655F54 | #A29B8C |
| Text on ink fills | `--c-on-ink` | #FBF8F2 | #15140F |
| Focus ring | `--c-focus` | #1C1A16 | #EDE8DD |

### Brand and status
| Role | Variable | Paper | Night |
|---|---|---|---|
| Brand fill / links in graphics | `--c-brand` | #5A56E0 | #7571F9 |
| Brand text (AA on paper) | `--c-brand-text` | #5854DC | #807CF9 |
| Title chip | `--c-chip-bg` / `--c-chip-fg` | #5F5FD7 on #FFFFD7 | same |
| Gradient | `--c-grad-from` to `--c-grad-to` | #5A56E0 to #EE6FF8 | #7571F9 to #EE6FF8 |
| Safe (mint) | `--c-safe` | #097557 | #5CFFD0 |
| Caution (yellow) | `--c-amber` | #7F6400 | #FDFF8C |
| Neutral / advice | `--c-neutral` | #5B574F | #BDB7AA |

Paper-theme mint and yellow are the repo hues deepened so small text passes AA contrast. Night uses the repo colors exactly.

### Bar and chart colors
- Disk-bar parts `--seg-1..5` sample the repo's progress gradient at 0, 25, 50, 75, 100%; `--seg-dim` is the unfilled part.
- Chart colors `--ch-1..6` (brand, mint, yellow, orange, blue, gray) are used only for the Scan space chart. Always pair color with a text label and a percentage; never carry meaning by color alone.

### Terminal panel colors (`.tui`, always dark)
Background #1C1C1C, text #ECECEC, muted #9A9A9A, border/dim #626262, brand #7571F9, mint #5CFFD0, yellow #FDFF8C, blue #8FB3FF, pink #EE6FF8, selected row #5F00FF, alert coral #FF7A7A (vitals only).

### Rules of use
- Red is not part of the palette on the public page. Do not use scare colors for risk.
- Use the gradient only for: the thin rule at the top of the page and inside Terminal panels, bar fills and the disk bar.
- Text contrast target: AA (4.5:1) for body and labels, 3:1 for large text and graphics.

## 3. Typography

| Role | Family | Notes |
|---|---|---|
| Display and headlines | Newsreader (serif, 400/500) | `--f-display`; H1 uses `--t-display`, H2 uses `--t-h2` |
| Body and UI text | General Sans (400/500/600) | `--f-text`; must be added by hand from Fontshare into `public/fonts/` (do not subset or rename) |
| Labels, commands, numbers | JetBrains Mono (400/500/700) | `--f-mono`; ligatures off; tabular numbers |

| Token | Value |
|---|---|
| `--t-label` | 0.75rem, uppercase, letter-spacing 0.08em, mono |
| `--t-small` | 0.875rem |
| `--t-body` | 1.0625rem, line-height 1.6 |
| `--t-lead` | 1.25rem |
| `--t-h3` | 1.125rem (also the "macdoc" brand mark size) |
| `--t-h2` | clamp(1.75rem, 1.3rem + 1.6vw, 2.5rem), line-height 1.2, max 28ch |
| `--t-display` | clamp(2.5rem, 1.5rem + 4vw, 4.75rem), line-height 1.08, tracking -0.02em, max 18ch |
| `--t-figure` | clamp(2.5rem, 2rem + 2vw, 3.5rem) for large numbers |

- Measure: 65ch for paragraphs (`--measure`). Use `text-wrap: balance` for headings and `pretty` for paragraphs.
- Every number, size and command is mono with `font-variant-numeric: tabular-nums`.
- Commands appear in mono and are never split across lines in a way that breaks copy and paste.

## 4. Layout and spacing

- **Spacing scale (4px base):** 4, 8, 12, 16, 20, 24, 32, 40, 48, 64, 96, 128 as `--s-1` to `--s-32`. Do not use values outside the scale.
- **Rhythm:** `--gap-tight` 12px (inside a group), `--gap-group` 32px, `--gap-block` 48px, `--gap-section` 96px (64px on phones). Space grows with how unrelated two things are.
- **Container:** `--container` 1120px max, `--gutter` 32px (20px on phones).
- **Report sections:** two columns from 960px up. A 200px rail (`--rail`) holds the section number, label and the command; the body takes the rest. On smaller screens the rail stacks above the body. Each section starts with one strong ink rule (except `01 Scan`, which continues the report intro).
- **Order in the DOM equals visual order,** with one deliberate exception: in the hero, the screenshot comes first from 960px up and the install box comes first below that (CSS `order`, `#top`).
- **Tap targets:** at least 44px (`--tap`) on touch.
- **Radius:** 3px (`--r-sm`) and 6px (`--r-md`). Borders are 1px.

## 5. Components

### Masthead and top links
Thin gradient rule across the top, then a row: `◆ macdoc` mark (mono, `--t-h3`) and text links (What it is, What it solves, Sample report, GitHub). Links are 44px tall tap targets and wrap on phones.

### Hero
Chip ("A STORAGE DOCTOR FOR YOUR MAC", `.diagnosis`), display H1, lead paragraph (46ch), terminal screenshot in a window frame (`.shot`, dark title bar with three dots; on phones it scrolls sideways at 640px wide), then the install box. No caption under the screenshot.

### Install box (`.install`, `data-install`)
Tabs `brew` and `curl` (arrow keys move between tabs), one command block per tab, then a label "After install, run" and a second command block with `macdoc`. No extra notes under the commands.

### Command block
Mono command in a `--c-well` box with a copy button. The button gives a visible "Copied" state and an `aria-live` status message. Press feedback: scale 0.97 over 120ms.

### Section shell (`Section.astro`)
Props: number, id, label, command, claim. Renders the rail (number, label, `macdoc <command>` chip) and the body (H2 claim, optional caption). Each section has `data-spy` for the sticky nav.

### Sticky section nav (`.snav`)
Seven items (01 Scan to 07 Follow-up) with a mini bar. Names show from 960px; numbers only below. Bottom border appears only when stuck (`data-stuck`). The active item uses ink text and an ink underline (white would vanish on paper). Scroll-spy via IntersectionObserver.

### Tables (`.tbl`)
Hairline rules, mono cells for names and numbers, right-aligned numeric columns. On phones rows become stacked cards using `data-label`. Child rows (`tr.child`) are indented with a left rule; summed rows (`tr.more`) are italic and muted. Rows can be jump targets from the disk bar (`id="row-<name>"`).

### Disk bar (`DiskBar.astro`)
Segmented bar of the home folder from the `folders` data: first four folders plus a derived "more" segment. Hover, focus and click on a segment jump to the matching table row. 44px tall on phones.

### Scan chart (`.chbar`, `.chlist`)
One segmented bar plus a legend list (swatch, label, size, percent) using `--ch-1..6`. A derived gray "Other" segment closes the total.

### Terminal panels (`.tui`)
Always-dark, mono, 13px, 1.6 line height. Header `◆ macdoc › <Screen>` with a chip, a gradient rule, then the screen. Used for Reclaim, Retire and Vitals. Parts:
- `tui-tbl` boxed table with a 1px dim border; selected row filled `#5F00FF` with white bold text;
- tier labels SAFE (mint), CAUTION (yellow), ADVICE (blue);
- hint line (brand), warning line (pink), key legend (muted);
- detail pane as a dt/dd list.

### Vitals (`.tui-vitals`)
- Alert box: 1.5px coral border, coral bold title with ▲.
- Step gauges (`.vg`): name, steps joined by thin lines, the current step bold and colored (mint ok, yellow warn, coral bad), a ▲ marker under it in brand color, and a note. Uses an ordered list with `aria-current`.
- "Now" rows (`.vn`): name, gradient bar on a dotted track, percent, detail. Network is text only.
- "Biggest memory users": boxed table, scrolls sideways on phones.

### Consent card (`.consent`)
Sheet background, strong border, a list of "—" promises, a quarantine note and a signature line (`$ macdoc reclaim`). Full width of the body column, like the Terminal panels.

### Stamp (`.stamp`)
Text "macdoc changed nothing" with a ✓ in `--c-safe`. Sits under report sections that only read.

### Footer
Links (GitHub, llms.txt, Report as text) and a theme toggle button ("Night theme" / "Paper theme"). No sign-off text.

## 6. Motion

- Easing: `--ease-out` cubic-bezier(0.23, 1, 0.32, 1) for everything.
- Durations: press 120ms, UI 160ms, fills 280ms (`--d-press`, `--d-ui`, `--d-fill`). Nothing longer than 300ms.
- Press: scale 0.97.
- Never `transition: all`; list the properties.
- Hover effects only under `(hover: hover) and (pointer: fine)`.
- Changes caused by the keyboard are not animated (`html[data-input="key"]` sets transitions to none).
- `prefers-reduced-motion: reduce` sets all durations to 0 and press scale to 1.

## 7. Accessibility

- One H1; sections use `aria-labelledby`; skip link to `#main`.
- Visible focus ring (2px, offset 3px) on every control.
- Tabs follow the ARIA tab pattern; gauges, bars and charts have text equivalents (`aria-label`, `sr-only` "(current)").
- Color never carries meaning alone: every status has a word (SAFE, CAUTION, Warn, High, Plenty).
- Checked at 320, 390, 768, 1024 and 1440px in both themes: no horizontal page overflow, tap targets at least 44px.
- Print styles hide the nav and toggle.

## 8. Voice and copy rules

- Plain, short sentences in the style of ASD-STE100 (about 80%): one idea per sentence, active voice, no scare words, say what is known and what it costs to restore.
- One command per section. Do not explain another command inside a section.
- Do not show `macdoc ask` (beta) in the sample report or the commands table.
- Never write "read-only" on the page.
- Say "macdoc changed nothing" for report sections, and "macdoc cleans only after you confirm in your Terminal" for consent.
- Sizes in the sample are minimum values from one real Mac (a MacBook Air M1). No usernames, paths with usernames, scan IDs or personal app names appear on the public page.
- Content lives in `src/content/checkup.ts` and `src/content/product.ts`. The same data builds `/index.txt`, so change copy there, not in the markup.

## 9. Do and don't

Do
- Use the variables and the spacing scale.
- Keep Terminal panels dark in both themes.
- Keep one accent (purple) and let status words carry risk.
- Keep tables, bars and gauges generated from the content data.

Don't
- Add shadows, glassmorphism, emoji icons, stock illustrations or gradients on text.
- Add red or other alarm colors on the public page.
- Use `transition: all`, hover-only effects without the media gate, or animation over 300ms.
- Put personal data in the sample report.

## 10. Prompt guide for agents

When you build a new section or page:
1. Start from a `.sec` section with the rail and an H2 claim of one short sentence.
2. Put data in `src/content` first; render with existing components.
3. For a Terminal-style view, copy the `.tui` pattern and use the `--t*` colors, not the page variables.
4. Check both themes and widths 320 to 1440 before you call it done.

Example prompt: "Add a section 'Follow-up' in the macdoc site style. Paper theme, Newsreader H2, mono commands in command blocks, 4px spacing scale, one strong rule above, no shadows, STE copy."
