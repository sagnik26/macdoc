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

## Deploy

The site is live at https://macdoc.space. `.github/workflows/site.yml` builds `sitemap/` and
publishes `dist/` to GitHub Pages on every push to `main` that changes `sitemap/`, and can be run
by hand from the Actions tab. `site` in `astro.config.mjs` is `https://macdoc.space`.
The domain is registered at Hostinger; its DNS points at GitHub Pages (four `A` records for `@`
and a `CNAME` for `www` to `sagnik26.github.io`).

## Where things are

| Path | What |
|---|---|
| `src/content/checkup.ts` | All recorded data (plan section 8) and copy. The bar, legend, tables and `/index.txt` are generated from it. |
| `src/styles/tokens.css` | The night tokens (plan section 7). The site has one theme. |
| `tailwind.config.mjs` | `theme.extend` from plan section 7. One theme; no `dark:` variant. |
| `src/styles/global.css` | Component styles. |
| `src/components/` | `DiskBar`, `SectionNav` (sticky mini bar), `Section`, `CommandBlock`. |
| `src/scripts/site.js` | Bar hover/focus/jump, scroll-section highlight, install tabs, copy. |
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
- Night text contrast pairs recomputed: all pass AA (lowest 4.67:1, brand text on well).
- 390, 768, 1024 and 1440 wide: no horizontal page scroll; every button, tab,
  link, copy control and legend row is at least 44px.

## Colors and type (aligned with the macdoc repo)

The site has one theme, night (dark). Palette comes from `internal/cli/theme.go`: brand #7571F9,
gradient #7571F9 → #EE6FF8, title chip #5F5FD7 on #FFFFD7, mint #5CFFD0 / yellow #FDFF8C for
safe/caution, all used exactly as in the repo.
The repo defines no web font (it runs in the terminal), so JetBrains Mono is the nearest match;
Newsreader stays for the headline only.
