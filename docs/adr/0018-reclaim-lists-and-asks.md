# 0018: The dashboard's `/reclaim` lists what it found and asks before it removes

**Status:** Accepted (owner decision, 2026-11-30); implemented. Replaces the "Dashboard `/reclaim`" paragraph of [ADR 0014](0014-reclaim-system-cleanup.md) §5.

## Context

Since 2026-11-24 the dashboard's `/reclaim` started removing every SAFE and CAUTION suggestion as soon as its scan ended, with no list and no confirmation. Removed items are deleted at once ([ADR 0004](0004-delete-right-after-the-quarantine-move.md)), so the person could not see or choose what went before it was gone.

## Decision

1. After its own fresh scan, `/reclaim` shows a page with the table of suggestions. Nothing is selected and nothing is removed. Installed apps are not listed; they are for `retire`. Advice-only items are listed and can't be selected.
2. **Enter** removes the highlighted item, or the selected ones. **Space** selects or deselects an item. **a** selects every SAFE and CAUTION item, and a second **a** clears them. RISKY items are only selected one by one.
3. Every removal opens the ordinary confirmation box: Enter again for SAFE and CAUTION, and each RISKY item's ID typed.
4. `esc` stops a running removal after the current item. This holds for any removal from the dashboard except a Retire deletion.
5. A scan that is stopped or fails shows no list: `/reclaim` never works from an old scan.

## Consequences

- The dashboard has no way to remove without asking. The only no-prompt path is `macdoc reclaim --tier safe|caution --yes` (ADR 0014 §5).
- The terminal command `macdoc reclaim` is unchanged ([ADR 0013](0013-reclaim-cleans-on-enter.md)).
- Agents still never drive the dashboard.

## Tests

`internal/cli/tests.TestTUIReclaimListsAndRemovesNothing`, `TestTUIReclaimRemovesOneItem`, `TestTUIReclaimRemovesPickedItems`, `TestTUIReclaimSelectAll`, `TestTUIReclaimRiskyItemNeedsItsID`, `TestTUIReclaimEscStopsARemoval`, `TestTUIReclaimStoppedScanShowsNoList`.
