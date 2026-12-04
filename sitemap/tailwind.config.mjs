// theme.extend — colors read the CSS variables in src/styles/tokens.css.
// One theme (night); there is no theme switch and no dark: variant.
export default {
  theme: {
    extend: {
      colors: {
        page: 'var(--c-bg)', sheet: 'var(--c-sheet)', well: 'var(--c-well)',
        rule: { DEFAULT: 'var(--c-rule)', strong: 'var(--c-rule-strong)' },
        ink: { DEFAULT: 'var(--c-ink)', 2: 'var(--c-ink-2)', 3: 'var(--c-ink-3)', on: 'var(--c-on-ink)' },
        brand: { DEFAULT: 'var(--c-brand)', text: 'var(--c-brand-text)' },
        chip: { DEFAULT: 'var(--c-chip-bg)', fg: 'var(--c-chip-fg)' },
        tier: { safe: 'var(--c-safe)', amber: 'var(--c-amber)', neutral: 'var(--c-neutral)' },
        seg: { 1: 'var(--seg-1)', 2: 'var(--seg-2)', 3: 'var(--seg-3)', 4: 'var(--seg-4)', 5: 'var(--seg-5)', dim: 'var(--seg-dim)' },
      },
      fontFamily: {
        display: ['Newsreader', '"Iowan Old Style"', 'Georgia', 'serif'],
        sans: ['"General Sans"', 'ui-sans-serif', 'system-ui', 'sans-serif'],
        mono: ['"JetBrains Mono"', 'ui-monospace', '"SF Mono"', 'Menlo', 'monospace'],
      },
      fontSize: {
        label: ['0.75rem', { lineHeight: '1.4', letterSpacing: '0.08em' }],
        small: ['0.875rem', { lineHeight: '1.5' }],
        body: ['1.0625rem', { lineHeight: '1.6' }],
        lead: ['1.25rem', { lineHeight: '1.5' }],
        h3: ['1.125rem', { lineHeight: '1.35' }],
        h2: ['clamp(1.75rem, 1.3rem + 1.6vw, 2.5rem)', { lineHeight: '1.2' }],
        display: ['clamp(2.5rem, 1.5rem + 4vw, 4.75rem)', { lineHeight: '1.08', letterSpacing: '-0.02em' }],
        figure: ['clamp(2.5rem, 2rem + 2vw, 3.5rem)', { lineHeight: '1' }],
      },
      maxWidth: { container: '1120px', measure: '65ch' },
      spacing: { tap: '44px', rail: '200px' },
      borderRadius: { sm: '3px', md: '6px' },
      boxShadow: { none: 'none' },
      transitionTimingFunction: { out: 'cubic-bezier(0.23, 1, 0.32, 1)' },
      transitionDuration: { press: '120ms', ui: '160ms', fill: '280ms' },
      scale: { press: '0.97' },
    },
  },
};
