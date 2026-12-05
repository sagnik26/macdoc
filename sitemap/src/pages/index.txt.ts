import type { APIRoute } from 'astro';
import { product } from '../content/product';
import {
  meta, hero, folders, libraryChildren, exploreNote, scan, retire, vitals, tiers, reclaimNotes, promises, quarantineNote, followUp, mcp, uninstall, footer,
} from '../content/checkup';

// A static plain-text copy of the report, generated from the same content module.
const strip = (s: string) => s.replace(/`/g, '');
const pad = (s: string, n: number) => s.padEnd(n);

export const GET: APIRoute = () => {
  const L: string[] = [];
  const rule = '='.repeat(72);
  L.push(rule, `macdoc · checkup report`, `Sample report: ${meta.patient} · Recorded ${meta.recorded}`, rule, '');
  L.push(product.headline, product.lead, '', `Sample result: ${hero.headline}`, '');
  L.push('Install', ...hero.install.brew.split('\n').map((l) => `  ${l}`), `  ${hero.install.curl}   (${hero.install.curlNote})`, `  ${hero.install.after}`, '');

  L.push('01 SCAN · macdoc scan', scan.claim, `  ${scan.model}`);
  scan.rows.forEach((r) => L.push(`  ${pad(r.metric, 18)}${r.value}`));
  L.push('', scan.spaceTitle);
  scan.space.forEach((r) => L.push(`  ${pad(r.name, 16)}${pad(r.size, 10)}${r.pct}%`));
  L.push('macdoc changed nothing.', '');

  L.push('02 SYMPTOMS · macdoc vitals', vitals.claim, `! ${vitals.alert.title}. ${vitals.alert.text}`);
  vitals.gauges.forEach((g) => L.push(`  ${pad(g.name, 18)}${g.stops.map((x, i) => (i === g.at ? `[${x}]` : x)).join(' - ')}  ${g.note}`));
  vitals.rows.forEach((r) => L.push(`  ${pad(r.test, 9)}${pad(r.result, 15)}${r.detail}${r.flag ? `  [${r.flag}]` : ''}`));
  L.push('', 'Biggest memory users');
  vitals.memoryUsers.forEach((u) => L.push(`  ${pad(u.group, 36)}${pad(u.memory, 10)}${u.processes}`));
  L.push('macdoc changed nothing.', '');

  L.push(`03 FINDINGS · macdoc explore`, `~ · ${meta.homeTotal} · partial`, exploreNote);
  folders.forEach((f, i) => {
    L.push(`  ${pad(f.name, 16)}${pad(f.size, 10)}${f.pct.toFixed(1)}%`);
    if (i === 0) libraryChildren.forEach((c) => L.push(`    ${pad(c.name, 26)}${pad(c.size, 10)}${c.pct.toFixed(1)}% of Library/`));
  });
  L.push('macdoc changed nothing.', '');

  L.push('04 TREATMENT PLAN · macdoc reclaim');
  tiers.forEach((t) => {
    L.push('', `${t.name}${t.aside ? ` (${t.aside})` : ''} — ${t.total}`);
    t.items.forEach((i) => {
      L.push(`  ${pad(i.size, 10)}${i.name}  · ${i.back}`);
      if (i.cmd) L.push(`${' '.repeat(12)}→ ${i.cmd}`);
      i.steps?.forEach((s, n) => L.push(`${' '.repeat(12)}${n + 1}. ${strip(s)}`));
    });
  });
  L.push('', reclaimNotes.advice, reclaimNotes.close, '');

  L.push('05 RETIRE · macdoc retire', retire.claim, `  ${retire.summary}`, `  No software explains the largest folder: ${retire.unexplained}`);
  retire.rows.forEach((r) => L.push(`  ${pad(r.name, 12)}${pad(r.kind, 9)}${r.data}`));
  L.push(`  ${retire.note}`, 'macdoc changed nothing.', '');

  L.push('06 CONSENT · What macdoc promises');
  promises.forEach((p) => L.push(`  - ${strip(p)}`));
  L.push(`  ${strip(quarantineNote)}`, '  Signed in Terminal: $ macdoc reclaim', '  Dated when you press Enter.', '');

  L.push('07 FOLLOW-UP', followUp.claim);
  L.push(`  1. Claude: ${followUp.claude.cmd}`, `     ${followUp.claude.text}`);
  L.push(`     ${mcp.intro}`);
  mcp.tools.forEach((t) => L.push(`       ${t.name}: ${t.does} Try: "${t.ask}"`));
  L.push(`     ${mcp.cleanup.title}: ${mcp.cleanup.text} ${mcp.cleanup.cmd}`);
  L.push(`       ${mcp.cleanup.tool.name}: ${mcp.cleanup.tool.does} Try: "${mcp.cleanup.tool.ask}"`);
  L.push(`     ${strip(mcp.desktop.text)}`, `       ${mcp.desktop.config}`, `     ${mcp.note}`);
  L.push(`  2. Any agent: ${followUp.agent.cmd}`, '');

  L.push('08 UNINSTALL', uninstall.claim);
  L.push(`  1. ${uninstall.before.title}: ${uninstall.before.text}`);
  uninstall.before.cmd.split('\n').forEach((c) => L.push(`       $ ${c}`));
  L.push(`  2. ${uninstall.remove.title}:`);
  uninstall.remove.ways.forEach((w) => { L.push(`     ${w.how}:`); w.cmd.split('\n').forEach((c) => L.push(`       $ ${c}`)); });
  L.push(`  3. ${uninstall.data.title}: ${uninstall.data.text}`, `       $ ${uninstall.data.cmd}`);
  L.push('', rule, meta.github, '');

  return new Response(L.join('\n'), { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
};
