// macdoc site: small, dependency-free interactions.
// Everything works without this file except the install tabs, copy, theme toggle and bar highlight.

const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ---------- Disk bars: hover / focus / tap, click to jump ---------- */
let lastPointer = 'mouse';
document.addEventListener('pointerdown', (e) => { lastPointer = e.pointerType || 'mouse'; document.documentElement.dataset.input = 'pointer'; }, true);
document.addEventListener('pointermove', (e) => { if (e.pointerType !== 'touch') document.documentElement.dataset.input = 'pointer'; }, true);
document.addEventListener('keydown', () => { document.documentElement.dataset.input = 'key'; }, true);

document.querySelectorAll('[data-diskbar]').forEach((fig) => {
  const bar = fig.querySelector('[data-bar]');
  const readout = fig.querySelector('[data-readout-line]');
  const idle = readout ? readout.dataset.idle : '';
  const segs = [...fig.querySelectorAll('[data-seg]')];
  const rows = [...fig.querySelectorAll('[data-legend-row]')];

  function show(key) {
    if (!key) {
      bar.removeAttribute('data-focus');
      segs.forEach((s) => s.removeAttribute('data-active'));
      rows.forEach((r) => r.removeAttribute('data-active'));
      if (readout) readout.textContent = idle;
      return;
    }
    bar.setAttribute('data-focus', key);
    let text = '';
    segs.forEach((s) => {
      const on = s.dataset.seg === key;
      s.toggleAttribute('data-active', on);
      if (on) text = s.dataset.readout;
    });
    rows.forEach((r) => r.toggleAttribute('data-active', r.dataset.legendRow === key));
    if (readout) readout.textContent = text;
  }

  const keyOf = (el) => {
    const t = el.closest('[data-seg],[data-legend-row]');
    return t ? t.dataset.seg || t.dataset.legendRow : null;
  };

  fig.addEventListener('pointerover', (e) => { if (e.pointerType === 'touch') return; const k = keyOf(e.target); if (k) show(k); });
  fig.addEventListener('pointerleave', () => { if (!fig.contains(document.activeElement)) show(null); });
  fig.addEventListener('focusin', (e) => { const k = keyOf(e.target); if (k) show(k); });
  fig.addEventListener('focusout', (e) => { if (!fig.contains(e.relatedTarget)) show(null); });

  // On touch, the first tap on a bar part reads it; a second tap jumps to its row.
  fig.addEventListener('click', (e) => {
    const seg = e.target.closest('[data-seg]');
    if (seg && lastPointer === 'touch' && !seg.hasAttribute('data-active')) {
      e.preventDefault();
      show(seg.dataset.seg);
    }
  });
});

/* Jump to a findings row and move focus to it (the anchor alone scrolls; this also focuses). */
document.addEventListener('click', (e) => {
  if (e.defaultPrevented) return;
  const a = e.target.closest('a[href^="#row-"]');
  if (!a) return;
  const row = document.getElementById(a.getAttribute('href').slice(1));
  if (!row) return;
  e.preventDefault();
  row.scrollIntoView({ block: 'center', behavior: reduceMotion ? 'auto' : 'smooth' });
  row.focus({ preventScroll: true });
  row.setAttribute('data-flash', '');
  setTimeout(() => row.removeAttribute('data-flash'), 1600);
  history.replaceState(null, '', '#' + row.id);
});

/* ---------- Sticky mini bar: highlight what the section in view talks about ---------- */
const mini = document.querySelector('[data-minibar]');
const miniCaption = document.querySelector('[data-minibar-caption]');
const spySections = [...document.querySelectorAll('[data-spy]')];
const navLinks = [...document.querySelectorAll('[data-nav]')];

function applySection(sec) {
  if (!mini) return;
  const focus = sec.dataset.focus || '';
  if (focus) mini.setAttribute('data-focus', focus); else mini.removeAttribute('data-focus');
  mini.querySelectorAll('.mseg').forEach((m) => m.toggleAttribute('data-active', !!focus && m.dataset.key === focus));
  if (miniCaption) miniCaption.textContent = sec.dataset.caption || '';
  navLinks.forEach((l) => {
    if (l.dataset.nav === sec.id) l.setAttribute('aria-current', 'true'); else l.removeAttribute('aria-current');
  });
}

if (spySections.length && 'IntersectionObserver' in window) {
  const io = new IntersectionObserver(
    (entries) => entries.forEach((en) => { if (en.isIntersecting) applySection(en.target); }),
    { rootMargin: '-30% 0px -65% 0px' },
  );
  spySections.forEach((s) => io.observe(s));
}

/* ---------- Copy buttons ---------- */
const live = document.querySelector('[data-live]');
document.addEventListener('click', async (e) => {
  const btn = e.target.closest('[data-copy]');
  if (!btn) return;
  const code = document.getElementById(btn.dataset.copy);
  if (!code) return;
  const text = code.textContent.trim();
  let ok = false;
  try { await navigator.clipboard.writeText(text); ok = true; } catch (_) {
    // Fallback: select the text so it can be copied by hand.
    const r = document.createRange(); r.selectNodeContents(code);
    const sel = window.getSelection(); sel.removeAllRanges(); sel.addRange(r);
  }
  const label = btn.querySelector('[data-copy-label]');
  if (label) {
    const old = label.textContent;
    label.textContent = ok ? 'Copied' : 'Press ⌘C';
    btn.toggleAttribute('data-copied', ok);
    setTimeout(() => { label.textContent = old; btn.removeAttribute('data-copied'); }, 1600);
  }
  if (live) {
    live.textContent = '';
    setTimeout(() => { live.textContent = ok ? 'Copied to clipboard' : 'Selected. Press Command C to copy'; }, 30);
  }
});

/* ---------- Install tabs (ARIA tablist, arrow keys) ---------- */
document.querySelectorAll('[data-install]').forEach((root) => {
  const tabs = [...root.querySelectorAll('[role="tab"]')];
  function select(tab, focus) {
    tabs.forEach((t) => {
      const on = t === tab;
      t.setAttribute('aria-selected', String(on));
      t.tabIndex = on ? 0 : -1;
      const panel = document.getElementById(t.getAttribute('aria-controls'));
      if (panel) panel.hidden = !on;
    });
    if (focus) tab.focus();
  }
  tabs.forEach((t, i) => {
    t.addEventListener('click', () => select(t, false));
    t.addEventListener('keydown', (e) => {
      let n = null;
      if (e.key === 'ArrowRight') n = tabs[(i + 1) % tabs.length];
      else if (e.key === 'ArrowLeft') n = tabs[(i - 1 + tabs.length) % tabs.length];
      else if (e.key === 'Home') n = tabs[0];
      else if (e.key === 'End') n = tabs[tabs.length - 1];
      if (n) { e.preventDefault(); select(n, true); }
    });
  });
});

/* ---------- Theme toggle: paper (default) / night, remembered ---------- */
const toggle = document.querySelector('[data-theme-toggle]');
function syncToggle() {
  if (!toggle) return;
  const night = document.documentElement.getAttribute('data-theme') === 'night';
  toggle.textContent = night ? 'Paper theme' : 'Night theme';
}
if (toggle) {
  syncToggle();
  toggle.addEventListener('click', () => {
    const next = document.documentElement.getAttribute('data-theme') === 'night' ? 'paper' : 'night';
    document.documentElement.setAttribute('data-theme', next);
    try { localStorage.setItem('macdoc-theme', next); } catch (_) { /* storage can be blocked */ }
    syncToggle();
  });
}

// Show the nav's bottom rule only while it is stuck to the top of the viewport.
{
  const snav = document.querySelector('.snav');
  if (snav) {
    const check = () => { if (snav.getBoundingClientRect().top <= 0) snav.setAttribute('data-stuck', ''); else snav.removeAttribute('data-stuck'); };
    addEventListener('scroll', check, { passive: true });
    check();
  }
}
