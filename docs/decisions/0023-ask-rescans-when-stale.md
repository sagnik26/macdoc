# 0023: `macdoc ask` scans again first when the stored scan is over 12 hours old

**Status:** Accepted; point 2 amended by [ADR 0024](0024-ask-routes-first-and-small-talk.md): an off-topic message and small talk need no data, so they no longer trigger the rescan. (Owner decisions: scan whenever the data is stale, whatever the question; on a failed scan show the old data with a visible warning; no escape hatch; the dashboard's stale threshold is 12 hours too). Implemented. Amends point 1 of [ADR 0019](0019-ask-uses-a-swift-helper.md), which said `ask` never starts a scan. **Recorded in:** `internal/engine/overview.go` (`ScanTTL`, `LastScanAge`), `internal/cli/refresh.go`, `internal/cli/ask.go`, `internal/cli/inquiry.go`, `internal/ask/history.go`.

## Context

`ask` answered from the stored scan, however old. A suggestion's size, the project list and the growth figures were as stale as the last scan, and the answer did not warn. Free space and memory were already read live.

## Decision

1. **A scan has a time to live of 12 hours** (`engine.ScanTTL`). The overview's "scan is stale" mark uses the same constant (it was 24 hours).
2. **Before it answers, `ask` checks the newest scan's age.** With no scan, or one older than `ScanTTL`, it runs `engine.Scan` first, at background priority as `macdoc scan` does, and then answers from the fresh scan. The check is plain Go on the scan's age. The model cannot trigger a scan and has no tool for one, so the four-tool rule of [ADR 0020](0020-ask-tools.md) is unchanged. It applies to every question, including a refusal or an off-topic one.
3. **A model that cannot answer never costs a scan.** Availability is checked first.
4. **The person is told.** The one-shot command prints "Your last scan was 14h ago; scanning your Mac first…" and progress on stderr, so stdout and `--json` stay clean. The dashboard chat shows "Scanning your Mac first…" with a count of files; a first esc skips the scan and the question is answered from the older one. A scan takes about a minute on a typical Mac (70 seconds measured), so the wait has to be visible. Every later step shows too, as it happens (`ask.Step`): finding the suggestions, each lookup macdoc or the model makes, and the model's turn, each with a tick and its time when it ends. A step names what is done, never a path.
5. **A failed or skipped scan is never silent.** With an older scan to fall back on, the answer is given from it, with a warning above the answer ("Couldn't refresh the scan (reason), so this answer uses the scan from 14h ago.") and in `--json` as `scan_warning`. With no scan at all, a failed scan is an error. A cancelled question is cancelled.
6. **The result says what happened.** `--json` gains `rescanned` (and `scan_warning` when set), additive, `schema_version` unchanged. The footer says the scan was redone, and that nothing else was changed.
7. **The chat's memory expires with the data.** Each remembered turn carries its time and the scan it used ([ADR 0022](0022-ask-memory.md)); a turn older than `ScanTTL`, or from another scan (including one run in another terminal), is dropped.
8. **Scans do not pile up.** `engine.Scan` already keeps the newest 10 complete scans and one per week for 13 weeks.

## Consequences

- The first question after 12 hours idle waits about a minute, then answers from current data.
- `ask` now writes macdoc's own scan store. It still never changes, moves or deletes anything of yours, never reaches the executor, and every ID it shows is still checked against macdoc's own suggestions.
- A scan needs the same access as `macdoc scan`; without Full Disk Access it may be partial, and the report says so as it does for any scan.
- The evals use fixtures and never scan; the 12-hour rule is tested at the CLI layer with a fake scanner and a movable clock.

## Tests

`internal/cli/tests.TestAskKeepsAScanThatIsYoungEnough`, `internal/cli/tests.TestAskScansFirstWhenTheScanIsOlderThanTwelveHours`, `internal/cli/tests.TestAskUsesTheOldScanWithAWarningWhenTheRefreshFails`, `internal/cli/tests.TestAskFailsWhenThereIsNoScanAndTheScanFails`, `internal/cli/tests.TestAskDoesNotScanWhenTheModelIsUnavailable`, `internal/cli/tests.TestTUIAskShowsAScanBeforeTheAnswerAndEscSkipsIt`, `internal/ask/tests.TestHistoryDropsTurnsOlderThanTheTTLOrFromAnotherScan`, `internal/ask/tests.TestRunForgetsAnExpiredChat`.
