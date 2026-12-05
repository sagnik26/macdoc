// Copy for the product sections. Command descriptions are the ones macdoc prints on its home screen.
export const product = {
  chip: 'A storage doctor for your Mac',
  headline: 'Why is your Mac full and slow?',
  lead: 'macdoc finds out. It shows where the space went, ranks what is safe to clean, and gives the space back only after you say so.',
  shot: {
    src: '/img/macdoc-terminal.webp',
    w: 1600,
    h: 831,
    alt: 'The macdoc home screen in Terminal: a violet-to-pink MACDOC wordmark, the line "Why is my Mac full and slow? macdoc explains it, and helps you get space back without surprises.", the last scan and the MCP cleanup status, and the commands in groups: DIAGNOSE (scan, vitals), BROWSE (explore), ACT (reclaim, retire), ON-DEVICE AI (ask, Beta) and CONNECT (mcp).',
    caption: 'The macdoc home screen, in Terminal. Run macdoc and pick a command.',
  },
  what: {
    claim: 'A terminal app that explains your Mac’s storage, in plain words.',
    body:
      'macdoc is for developer Macs, where caches, build folders, containers and old tools quietly fill the disk. It checks the whole machine, shows you the result, and keeps you in charge of every change.',
    commands: [
      { cmd: 'scan', text: 'Check your whole Mac: health, where space went, ranked suggestions' },
      { cmd: 'explore', text: 'Where the space is, as a folder tree you can open' },
      { cmd: 'reclaim', text: 'See what can be cleaned, pick items and remove them' },
      { cmd: 'retire', text: 'Installed software and its data folders; delete what you don’t need' },
      { cmd: 'vitals', text: 'Live CPU, memory, disk, network and battery' },
    ],
  },
  solves: {
    claim: 'Four things that go wrong when a Mac fills up.',
    items: [
      {
        problem: 'The disk is full and nobody knows why.',
        fix: 'explore draws the home folder as a bar and a folder tree, biggest first, so the culprit is one look away.',
        cmd: 'macdoc explore',
      },
      {
        problem: 'Cleaners delete first and explain later.',
        fix: 'reclaim lists every item with its size and how safe it is, you pick, and nothing is removed until you confirm in your own Terminal. Folders go to a private quarantine first.',
        cmd: 'macdoc reclaim',
      },
      {
        problem: 'Old software left its data behind.',
        fix: 'retire pairs installed software with its data folders, so you can remove the whole thing, not half of it.',
        cmd: 'macdoc retire',
      },
      {
        problem: 'The Mac is slow and you can’t tell what is eating it.',
        fix: 'vitals shows live CPU, memory, disk, network and battery, and flags what is out of range.',
        cmd: 'macdoc vitals',
      },
    ],
  },
  sample: {
    label: 'Sample report',
    claim: 'What a real checkup looks like.',
    body: 'macdoc recorded this report on one MacBook Air (M1). All folders and sizes come from that Mac.',
  },
} as const;
