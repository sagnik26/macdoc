# macdoc site v2 — Checkup Report + Disk Bar

Astro + Tailwind build of `PLAN_MACDOC.md`. One static page plus `/index.txt`.

```sh
npm install
npm run dev      # http://localhost:4321
npm run build    # static output in dist/
```

## Before you deploy

1. **General Sans (Fontshare) is not bundled.** The ITF Free Font License says to self-host the
   official files unmodified (no subsetting, converting or renaming). Download General Sans from
   https://www.fontshare.com/fonts/general-sans and put these three files in `public/fonts/`:
   `GeneralSans-Regular.woff2`, `GeneralSans-Medium.woff2`, `GeneralSans-Semibold.woff2`.
   Until then the page falls back to the system sans (and the browser logs three 404s).
   Newsreader and JetBrains Mono are bundled from `@fontsource` (OFL; subsetting allowed).
2. The install commands point at `sagnik26/macdoc`. They only work for visitors once that repo
   (and its v0.1.0+ release, which `install.sh` downloads) is public.
3. Set `site` in `astro.config.mjs` once the production URL is known.

## Where things are

| Path | What |
|---|---|
| `src/content/checkup.ts` | All recorded data (plan section 8) and copy. The bar, legend, tables and `/index.txt` are generated from it. |
| `src/styles/tokens.css` | Paper and night tokens (plan section 7), verbatim. |
| `tailwind.config.mjs` | `theme.extend` from plan section 7. Theme switch is `<html data-theme>`, not `dark:`. |
| `src/styles/global.css` | Component styles. |
| `src/components/` | `DiskBar`, `SectionNav` (sticky mini bar), `Section`, `CommandBlock`. |
| `src/scripts/site.js` | Bar hover/focus/jump, scroll-section highlight, install tabs, copy, theme toggle. |
| `src/pages/index.txt.ts` | Plain-text copy of the report. |

## Rules from the plan that this build keeps

- Only the privacy-passed data in plan section 8. No home path, no dropped memory row, no charging time.
- The "14 more" segment (about 6.3 GB, 10.5%) is the only derived value; see the comment in `checkup.ts`.
- The page never calls macdoc "read-only", and does not mention `macdoc ask`.
- Consent copy is the truth list (plan section 9), not strengthened. The quarantine sentence is
  split between item 7 and the sheet footnote with the plan's wording.
- Exhibits show the recorded date instead of `4h ago` (plan, open question 4).
- Red ink is used only on the Diagnosis label and the "Nothing has been changed" stamps.

## Checked at build time

- `llms.txt` and `install.sh` exist on `main`. Note: `llms.txt` currently documents `macdoc ask`,
  and the site links to it (section 05), so a reader can find `ask` there.
- Paper text contrast pairs recomputed: they match the plan's table (lowest 5.08:1, amber on well).
- 390, 768, 1024 and 1440 wide, paper and night: no horizontal page scroll; every button, tab,
  link, copy control and legend row is at least 44px.

## Colors and type (aligned with the macdoc repo)

Palette comes from `internal/cli/theme.go`: brand #5A56E0 / #7571F9, gradient #5A56E0 → #EE6FF8,
title chip #5F5FD7 on #FFFFD7, mint/yellow for safe/caution. In paper mode the repo's mint and
yellow fail AA for small text, so they are deepened (#097557, #7F6400) at the same hue.
The repo defines no web font (it runs in the terminal), so JetBrains Mono is the nearest match;
Newsreader stays for the headline only.
