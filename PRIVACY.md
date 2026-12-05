# Privacy

macdoc runs on your Mac and is designed to keep your data there.

## What macdoc does not do

- It sends nothing to any server. The macdoc code makes no network calls.
- `macdoc ask` uses Apple's on-device language model through a local helper. The question and the facts about your disk stay on the Mac; no network is used.
- It has no telemetry, analytics, crash reporting or accounts.
- It doesn't read the contents of your files. It records names, sizes and
  dates, and reads a file only where a recipe needs a small known file (for
  example a version number).

## What it stores, and where

macdoc keeps its own state in `~/Library/Application Support/macdoc/`:

- a scan database (sizes and paths of folders, not file contents);
- sealed cleanup plans (made inside each removal, never by an assistant);
- the audit log of every change it made;
- the settings file (`config.json`), which you can edit with `macdoc config`.

Nothing leaves that folder unless you copy it yourself. The `/ask` chat's memory is never written anywhere: it lives in memory and is gone when you quit.

## What you should know

macdoc runs some tools you already have, such as `brew`, `npm`, `docker` or
`xcrun`, to read their state or to clean their caches. Those tools may use the
network for their own purposes, for example to update an index. That is their
behaviour, not macdoc's, and macdoc can't control it.

When you connect macdoc to Claude through `macdoc mcp`, Claude can read the
scan summaries and suggest what to clean. By default it cannot clean or delete
anything; you clean with `macdoc reclaim` in Terminal. If you turn on MCP cleanup
(`macdoc config mcp-write on`), Claude can clean SAFE and CAUTION items, and only
after you approve a dialog that lists each one. The data still stays between macdoc
and the Claude app on your Mac; macdoc sends nothing anywhere itself. What
Claude does with that information is governed by Claude's own terms.
