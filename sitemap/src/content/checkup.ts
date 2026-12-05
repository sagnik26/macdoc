/**
 * Recorded output for the macdoc checkup report. Source: PLAN_MACDOC.md section 8
 * (privacy pass applied: home path is `~`, one personal-app memory row is left out). Do not invent sizes, scores or folders.
 * Everything on the page (bar, legend, tables, /index.txt) is generated from
 * this one module.
 */

export const meta = {
  patient: 'MacBook Air (M1)',
  // The recorded commands print "4h ago"; the public page shows the date
  // instead so it never looks stale (plan, open question 4).
  recorded: '4 Dec 2026',
  homeTotal: '61.2 GB',
  volumeTotal: '245 GB',
  github: 'https://github.com/sagnik26/macdoc',
  llms: 'https://raw.githubusercontent.com/sagnik26/macdoc/main/llms.txt',
} as const;

export const hero = {
  headline: 'You can free at least 7.7 GB safely.',
  tagline:
    'Find out why your Mac is full and slow, and get the space back only after you say so.',
  caption: `Home folder: ${meta.homeTotal}. Sizes are minimum values.`,
  install: {
    // Separate lines, not &&: on Homebrew before 7, `brew trust` doesn't exist and
    // would stop a chained line before `brew install`.
    brew: 'brew tap sagnik26/macdoc\nbrew trust sagnik26/macdoc\nbrew install macdoc',
    curl: 'curl -fsSL https://raw.githubusercontent.com/sagnik26/macdoc/main/install.sh | sh',
    curlNote: 'Installs to ~/.local/bin, no sudo.',
    after: 'macdoc cleans only after you confirm in your Terminal.',
  },
} as const;

/* ---------- macdoc explore ---------- */

export interface Folder {
  name: string;
  size: string;
  /** Size in MB (decimal), used only to derive the "14 more" segment. */
  mb: number;
  /** Printed percent of the home folder. */
  pct: number;
}

export const folders: Folder[] = [
  { name: 'Library/', size: '46.7 GB', mb: 46700, pct: 76.3 },
  { name: '.local/', size: '3.7 GB', mb: 3700, pct: 6.1 },
  { name: '.colima/', size: '3.4 GB', mb: 3400, pct: 5.6 },
  { name: 'go/', size: '1.0 GB', mb: 1000, pct: 1.7 },
  { name: '.npm-global/', size: '855 MB', mb: 855, pct: 1.4 },
  { name: 'Downloads/', size: '806 MB', mb: 806, pct: 1.3 },
  { name: '.claude/', size: '712 MB', mb: 712, pct: 1.2 },
  { name: '.nvm/', size: '682 MB', mb: 682, pct: 1.1 },
  { name: '.gluestack/', size: '675 MB', mb: 675, pct: 1.1 },
  { name: '.yarn/', size: '525 MB', mb: 525, pct: 0.9 },
  { name: '.cursor/', size: '383 MB', mb: 383, pct: 0.6 },
  { name: '.m2/', size: '296 MB', mb: 296, pct: 0.5 },
  { name: '.cache/', size: '281 MB', mb: 281, pct: 0.5 },
  { name: '.npm/', size: '277 MB', mb: 277, pct: 0.5 },
  { name: '.android/', size: '238 MB', mb: 238, pct: 0.4 },
  { name: '.cargo/', size: '171 MB', mb: 171, pct: 0.3 },
  { name: 'Desktop/', size: '118 MB', mb: 118, pct: 0.2 },
  { name: '.Trash/', size: '16.4 KB', mb: 0.0164, pct: 0.0 },
  { name: 'smaller items', size: '324 MB', mb: 324, pct: 0.5 },
];

export const rowId = (name: string) => 'row-' + name.toLowerCase().replace(/[^a-z0-9]/g, '');

export interface Segment {
  key: string;
  label: string;
  sub?: string;
  size: string;
  pct: number;
  /** Table row the segment jumps to in 02 Findings. */
  target: string;
  aria: string;
  readout: string;
}

const NAMED = 4; // the four largest folders are their own segments
const rest = folders.slice(NAMED); // 14 named folders + "smaller items"

/*
 * Derived value, the only one on the bar: "14 more".
 * It is the 14 remaining named folders (.npm-global/ through .Trash/) plus
 * "smaller items". Size is their summed MB; share is the sum of their printed
 * percents. Printed shares add to about 100%, so widths follow them directly.
 */
const restMb = rest.reduce((n, f) => n + f.mb, 0);
const restPct = Math.round(rest.reduce((n, f) => n + f.pct, 0) * 10) / 10;
const restGb = `≈ ${(restMb / 1000).toFixed(1)} GB`;

const keyOf = (name: string) => name.toLowerCase().replace(/[^a-z0-9]/g, '');

export const segments: Segment[] = [
  ...folders.slice(0, NAMED).map((f): Segment => ({
    key: keyOf(f.name),
    label: f.name,
    size: f.size,
    pct: f.pct,
    target: rowId(f.name),
    aria: `${f.name}, ${f.size}, ${f.pct} percent of home folder`,
    readout: `${f.name} · ${f.size} · ${f.pct}% of ~`,
  })),
  {
    key: 'more',
    label: '14 more',
    sub: '14 smaller folders and smaller items',
    size: restGb,
    pct: restPct,
    target: rowId(rest[0].name),
    aria: `14 more folders and smaller items, about ${(restMb / 1000).toFixed(1)} GB, ${restPct} percent of home folder`,
    readout: `14 more · ${restGb} · ${restPct}% of ~`,
  },
];

/** Library/ expanded, as `macdoc explore` shows it. Shares are of Library/, not of the home folder. */
export const libraryChildren: { name: string; size: string; pct: number }[] = [
  { name: 'Application Support/', size: '25.3 GB', pct: 54.3 },
  { name: 'Caches/', size: '10.7 GB', pct: 23.0 },
  { name: 'Android/', size: '3.6 GB', pct: 7.6 },
  { name: 'Group Containers/', size: '2.6 GB', pct: 5.6 },
  { name: 'Containers/', size: '1.2 GB', pct: 2.7 },
  { name: 'Developer/', size: '825 MB', pct: 1.8 },
  { name: 'Java/', size: '563 MB', pct: 1.2 },
  { name: 'Daemon Containers/', size: '481 MB', pct: 1.0 },
  { name: 'Metadata/', size: '296 MB', pct: 0.6 },
  { name: 'DuetExpertCenter/', size: '233 MB', pct: 0.5 },
  { name: 'Biome/', size: '169 MB', pct: 0.4 },
  { name: 'HTTPStorages/', size: '79.0 MB', pct: 0.2 },
  { name: 'Logs/', size: '5.9 MB', pct: 0.0 },
  { name: 'WebKit/', size: '3.0 MB', pct: 0.0 },
  { name: 'Saved Application State/', size: '28.7 KB', pct: 0.0 },
  { name: 'smaller items', size: '549 MB', pct: 1.2 },
];

export const exploreNote =
  'The scan is partial. macdoc could not read 1 path. Give macdoc Full Disk Access and scan again. Sizes are minimum values.';

/* ---------- macdoc scan ---------- */

export const scan = {
  claim: '73.3 GB of the 245 GB disk is free.',
  model: 'MacBookAir10,1 · M1',
  rows: [
    { metric: 'Disk', value: '172 GB used of 245 GB · 73.3 GB free (30%) · +5.9 GB purgeable', bar: 70 },
    { metric: 'Memory', value: '8.0 GB · 36% free' },
    { metric: 'Memory pressure', value: 'Elevated' },
    { metric: 'Swap used', value: '5.4 GB' },
    { metric: 'Snapshots', value: '0 local Time Machine snapshot(s)' },
  ],
  spaceTitle: 'Where your space is (Data volume, 115 GB measured)',
  // Five rows as the screen lists them. "Other" is the gray part of the bar: 115 GB measured minus the five rows (derived).
  space: [
    { name: '/Users', size: '61.2 GB', pct: 53, key: 1 },
    { name: '/private', size: '19.5 GB', pct: 17, key: 2 },
    { name: '/System', size: '16.5 GB', pct: 14, key: 3 },
    { name: '/opt', size: '7.1 GB', pct: 6, key: 4 },
    { name: '/Applications', size: '4.9 GB', pct: 4, key: 5 },
    { name: 'Other', size: '5.8 GB', pct: 5, key: 6 },
  ],
} as const;

/* ---------- macdoc retire ---------- */

export const retire = {
  claim: 'Installed software keeps 13.3 GB of data.',
  summary: ['240 apps and system packages · 148 language packages · 4 runtimes · 399 programs on PATH · 13.3 GB in their data folders', 'New since last scan: none', 'Largest folder no software explains: ~/Library/Application Support/Google (4.4 GB)'],
  listTitle: 'Installed software · deletable · 30 of 791',
  // First 8 of the 30 rows on the screen, largest data first. One personal-app row is left out of the public page.
  rows: [
    { name: 'Notion', kind: 'app 7.44.1', data: '5.3 GB' },
    { name: 'colima', kind: 'formula', data: '3.8 GB' },
    { name: 'Discord', kind: 'app 0.0.414', data: '1.0 GB' },
    { name: 'claude', kind: 'tool', data: '712 MB' },
    { name: 'nvm', kind: 'formula', data: '682 MB' },
    { name: 'yarn', kind: 'npm 1.22.22', data: '525 MB' },
    { name: 'Code', kind: 'app 1.147.0', data: '311 MB' },
    { name: 'npm', kind: 'npm 11.19.1', data: '277 MB' },
  ],
  keys: ['f filter', 'enter delete', '↑↓ move', 'esc back', 'q quit'],
} as const;

/* ---------- macdoc vitals ---------- */

export const vitals = {
  claim: 'The Mac uses 5.6 GB of swap. It has 8.0 GB of memory.',
  alert: {
    title: 'Memory is slowing your Mac down',
    text: 'Memory is tight: macOS is compressing memory and using swap, which slows apps down.',
  },
  gauges: [
    { name: 'Memory pressure', stops: ['Normal', 'Warn', 'Critical'], at: 1, tone: 'warn', note: '' },
    { name: 'Swap in use', stops: ['Low', 'Rising', 'High'], at: 2, tone: 'bad', note: '5.6 GB (High from 2.0 GB)' },
    { name: 'Free disk', stops: ['Plenty', 'Getting low', 'Low'], at: 0, tone: 'ok', note: '73.2 GB (Low under 10.0 GB)' },
  ],
  rows: [
    { test: 'CPU', pct: 36.8, result: '36.8%', detail: 'load 7.08 / 9.35 / 6.89 (8 cores)', flag: '' },
    { test: 'Memory', pct: 67, result: '67%', detail: '5.4 GB of 8.0 GB, pressure warn, swap 5.6 GB', flag: 'warn' },
    { test: 'Disk', pct: 70.1, result: '70.1%', detail: '73.2 GB free of 245 GB, 122.4 MB/s', flag: '' },
    { test: 'Network', pct: 0, result: 'down 4.1 KB/s', detail: 'up 3.9 KB/s', flag: '' },
    { test: 'Power', pct: 62, result: '62%', detail: 'on battery, discharging, 3:09 left', flag: '' },
  ],
  memoryUsers: [
    { group: 'Google Chrome', memory: '1.4 GB', processes: 57 },
    { group: 'Visual Studio Code', memory: '217 MB', processes: 15 },
    { group: 'Notion', memory: '183 MB', processes: 5 },
    { group: 'WindowServer', memory: '51.5 MB', processes: 1 },
    { group: 'com.apple.DriverKit-AppleBCMWLAN', memory: '35.8 MB', processes: 1 },
    { group: 'Terminal', memory: '31.9 MB', processes: 1 },
    { group: 'macdoc', memory: '24.0 MB', processes: 2 },
  ],
} as const;

/* ---------- macdoc reclaim --dry-run ---------- */

export interface ReclaimItem {
  id: string;
  size: string;
  name: string;
  back: string;
  cmd?: string;
  steps?: string[];
}
export interface Tier {
  key: 'safe' | 'amber' | 'neutral';
  name: string;
  aside?: string;
  total: string;
  items: ReclaimItem[];
}

export const tiers: Tier[] = [
  {
    key: 'safe',
    name: 'Free & safe',
    total: '7.7 GB + unknown',
    items: [
      { id: '', size: '3.9 GB', name: 'Google Chrome cache', back: 'Downloads again when needed' },
      { id: '', size: '3.7 GB', name: 'Go build cache', back: 'Builds again at the next build' },
      { id: '', size: '29.5 MB', name: 'Ruby Bundler cache', back: 'Downloads again when needed' },
      { id: '', size: '18.3 MB', name: 'VS Code cache · Cache', back: 'Builds again at the next build' },
      { id: '', size: '15.7 MB', name: 'VS Code cache · CachedData', back: 'Builds again at the next build' },
      { id: '', size: '14.9 MB', name: 'Homebrew old versions and downloads', back: 'Downloads again when needed', cmd: 'brew cleanup --prune=all' },
      { id: '', size: '5.8 MB', name: 'VS Code cache · GPUCache', back: 'Builds again at the next build' },
      { id: '', size: '—', name: 'pnpm content store', back: 'Downloads again when needed', cmd: 'pnpm store prune' },
    ],
  },
  {
    key: 'amber',
    name: 'Worth considering',
    total: '69.7 MB',
    items: [
      { id: '', size: '69.7 MB', name: 'npm cache', back: 'Downloads again when needed', cmd: 'npm cache clean --force' },
    ],
  },
  {
    key: 'neutral',
    name: 'Do it yourself',
    aside: 'macdoc cannot clean these',
    total: '8.8 GB',
    items: [
      {
        id: '',
        size: '8.8 GB',
        name: 'Leftover iOS simulator runtime downloads',
        back: 'Download the runtimes again in Xcode › Settings › Components.',
        steps: [
          'Install Xcode from the App Store, if you do not have it.',
          'Select Xcode: `sudo xcode-select -s /Applications/Xcode.app`',
          'Delete the runtimes in Xcode › Settings › Components. Or run `xcrun simctl runtime delete all`.',
          'Press r in macdoc to scan again. If you do not need Xcode, uninstall it.',
        ],
      },
    ],
  },
];

/** The detail panel `macdoc reclaim` shows for the highlighted item (Google Chrome cache). */
export const detail = {
  title: 'Google Chrome cache',
  risk: 'SAFE',
  rows: [
    { k: 'Target', v: '~/Library/Caches/Google/Chrome' },
    { k: 'Size', v: '3.9 GB (measured)' },
    { k: 'Risk', v: 'SAFE' },
    { k: 'Idle', v: '0 days since last change' },
    { k: 'Method', v: 'macdoc deletes it after you confirm. It checks again first.' },
    { k: 'Restore', v: 'Chrome downloads pages and images again when you browse. Pages can load slower at first.' },
    { k: 'Category', v: 'app-caches · system' },
    { k: 'Confidence', v: '100%' },
  ],
  sizeNote: 'macdoc is sure to free this space. The real gain can be less when files share space with copies.',
  what: 'Chrome keeps copies of pages, images and scripts here. Sites load faster. Quit Google Chrome first. Your bookmarks, history, passwords, cookies and open tabs are not here. macdoc does not touch them.',
} as const;

export const reclaimKeys = ['enter remove', 'space tick', 'a select all', 'e explain', 'x hide this kind', '↑↓ move', '/ commands', 'r rescan', '? help', 'esc back', 'q quit'];

export const reclaimNotes = {
  advice: 'macdoc cannot remove ADVICE items. Press Enter on an item to see the steps.',
  close: 'macdoc reclaim cleans only the items you choose, and only after you confirm.',
};

/* ---------- consent (plan section 9; do not strengthen) ---------- */

export const promises: string[] = [
  'macdoc makes no network calls of its own. It sends no telemetry.',
  'macdoc deletes nothing until you confirm at a real Terminal. If you pipe the output, or use `--json`, `--quiet` or `--dry-run`, macdoc only lists.',
  'macdoc asks you to confirm each RISKY item. You must type the ID of the item. One Enter does not approve a RISKY item. `--yes` works only as `reclaim --tier safe|caution --yes`. macdoc refuses a bare `--yes`.',
  'MCP, Claude and other agents can read and suggest. They must not pass `--yes`, drive `/reclaim`, plan, apply or delete. There is no `macdoc apply`. You clean in Terminal.',
  '`macdoc log` shows every change.',
  'macdoc never touches system folders, `~/Documents`, `~/Desktop`, iCloud, Mail, Keychains, `.ssh`, `.git`, `.env*` or database files. There is one exception: an app bundle directly in `/Applications`. That has its own confirmation.',
  'Folders go to a private quarantine first.',
];

export const quarantineNote =
  'Quarantine is for crash recovery. It is not an undo. `macdoc quarantine restore` puts a moved folder back only while the folder is still there.';

/* ---------- follow-up ---------- */

export const followUp = {
  claim: 'Continue the checkup. Or let an assistant read. It cannot act.',
  claude: {
    cmd: 'claude mcp add macdoc -- macdoc mcp',
    text: 'An assistant can read and suggest. It cannot plan, apply or delete. You clean in Terminal.',
  },
  agent: {
    cmd: `Install macdoc for me by reading ${meta.llms}`,
  },
};

/* ---------- MCP tools (internal/mcp; pinned by TestToolList) ---------- */

export const mcp = {
  intro:
    'macdoc mcp gives an assistant nine read-only tools. It answers from your latest scan. No tool takes a path. Cleanup over MCP is off until you turn it on.',
  tools: [
    { name: 'get_system_overview', does: 'Hardware, macOS, free and purgeable space, memory pressure, swap, snapshots, top findings and the scan age.', ask: 'How is my Mac doing?' },
    { name: 'get_storage_breakdown', does: 'Space you can get back, by category and risk, and "System Data" decoded. Can add big items no recipe covers.', ask: 'What is System Data on my Mac?' },
    { name: 'list_opportunities', does: 'Cleanup suggestions ranked by safety, then size. Filter by risk, toolchain, size or idle days.', ask: 'What can I safely clean?' },
    { name: 'explain_opportunity', does: 'One suggestion in detail: what it is, the risk and why, how it comes back. For ADVICE items, the steps to follow by hand.', ask: 'Explain the Go build cache item.' },
    { name: 'list_projects', does: 'Projects with build folders (node_modules, Pods, .venv, DerivedData): idle days, size and git state.', ask: 'Which old projects take the most space?' },
    { name: 'get_growth_history', does: 'What grew since a scan about N days ago, by area and by folder.', ask: 'What grew this month?' },
    { name: 'diagnose_slowness', does: 'Whether memory is slowing the Mac: a verdict, the biggest memory users, swap now and over 7 days.', ask: 'Why is my Mac slow?' },
    { name: 'get_audit_log', does: 'Recent entries of macdoc log: plans, cleanups, skips with the reason, restores.', ask: 'What did macdoc change last week?' },
    { name: 'refresh_scan', does: 'Starts a fresh read-only scan in the background, or reports the one running.', ask: 'Scan my disk again.' },
  ],
  cleanup: {
    title: 'Turn on MCP cleanup',
    text: 'When MCP cleanup is on, Claude can clean SAFE and CAUTION items. Before each cleanup, macdoc shows a dialog in the Claude app. You approve or cancel, and you choose to keep moved items in quarantine or delete them. Claude cannot clean RISKY items, apps or system locations. To clean them, use macdoc reclaim or macdoc retire. To turn it on, open the mcp page in the macdoc dashboard, or run:',
    cmd: 'macdoc config mcp-write on',
    tool: { name: 'clean_opportunities', does: 'Cleans SAFE and CAUTION items after you approve a dialog. Only while MCP cleanup is on.', ask: 'Clean the safe caches.' },
  },
  desktop: {
    text: 'Claude Desktop and other MCP apps: add macdoc to the app\'s MCP config, then restart the app. Use the full path that `which macdoc` prints.',
    config: '{ "mcpServers": { "macdoc": { "command": "/opt/homebrew/bin/macdoc", "args": ["mcp"] } } }',
  },
  note:
    'A scan started from an assistant has that app\'s file permissions and may see less. For the full picture, run macdoc scan in Terminal. Restart the assistant after you upgrade macdoc.',
};

/* ---------- uninstall (same steps as the README) ---------- */

export const uninstall = {
  claim: 'Remove macdoc. Your scans and settings go only if you say so.',
  before: {
    title: 'Before you remove it (optional)',
    text: 'Turn MCP cleanup off and look for anything still held in quarantine. If you added macdoc to Claude, remove it there too.',
    cmd: 'macdoc config mcp-write off\nmacdoc quarantine list\nclaude mcp remove macdoc',
  },
  remove: {
    title: 'Remove macdoc',
    ways: [
      { how: 'Homebrew', cmd: 'brew uninstall macdoc\nbrew untap sagnik26/macdoc' },
      { how: 'The install script', cmd: 'rm -f ~/.local/bin/macdoc ~/.local/bin/macdoc-ask' },
      { how: 'Built from source', cmd: 'make uninstall' },
    ],
  },
  data: {
    title: 'Remove macdoc\'s data (optional)',
    text: 'Uninstalling leaves macdoc\'s own folder: scans, the audit log, settings and the quarantine. To remove it too:',
    cmd: 'rm -rf ~/Library/Application\\ Support/macdoc',
  },
};

export const footer = {
  signoff: 'macdoc · a storage doctor for developer Macs. macdoc recorded the sample report on 4 Dec 2026.',
};
