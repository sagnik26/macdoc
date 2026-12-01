# 0018: The dashboard's `/reclaim` lists what it found and asks before it removes

**Status:** Accepted (owner decision, 2026-11-30); implemented. Replaces the "Dashboard `/reclaim`" paragraph of [ADR 0014](0014-reclaim-system-cleanup.md) §5.

## Context

Since 2026-11-24 the dashboard's `/reclaim` started removing every SAFE and CAUTION suggestion as soon as its scan ended, with no list and no confirmation. Removed items are deleted at once ([ADR 0004](0004-delete-right-after-the-quarantine-move.md)), so the person could not see or choose what went before it was gone.

## Decision

1. After its own fresh scan, `/reclaim` shows a page with the table of suggestions. Nothing is selected and nothing is removed. Installed apps are not listed; they are for `retire`. Advice-only items are listed and can't be selected.
2. Each row macdoc can remove has a checkbox; advice rows show **-**. **Space** ticks or unticks the highlighted one. **Enter** removes the ticked items, or the highlighted one when nothing is ticked; it never ticks or unticks. On an advice row **Enter** shows the steps. RISKY items are only ticked one by one.
3. Every removal opens the ordinary confirmation box: Enter again for SAFE and CAUTION, and each RISKY item's ID typed.
4. `esc` stops a running removal after the current item. This holds for any removal from the dashboard except a Retire deletion.
5. A scan that is stopped or fails shows no list: `/reclaim` never works from an old scan.
6. A row above the items, **All SAFE and CAUTION**, ticks or unticks every such item (**a** does the same); its box shows **-** when only some are ticked. It never ticks a RISKY item, and one ticked by hand stays ticked. **Enter** on it removes the ticked items, and with none ticked removes nothing. There is no separate filter by risk or tool (owner decision, 2026-12-01).
7. One line under the table says what **Enter** and **esc** do from the highlighted row. On an unticked row while others are ticked, it says that **Enter** removes the ticked ones, not that one. The table's rows never move when the line changes. Once something is ticked, a summary (count, size, by risk, by restore cost) sits above the highlighted item's details.
8. **esc** undoes one thing at a time: the details, then the ticks, then the page.

The checkboxes, the top row and the line under the table are the same on the scan view's Suggestions tab; there **esc** unticks before it goes home.

## Consequences

- The dashboard has no way to remove without asking. The only no-prompt path is `macdoc reclaim --tier safe|caution --yes` (ADR 0014 §5).
- The terminal command `macdoc reclaim` is unchanged ([ADR 0013](0013-reclaim-cleans-on-enter.md)).
- Agents still never drive the dashboard.

## Tests

`internal/cli/tests.TestTUIReclaimListsAndRemovesNothing`, `TestTUIReclaimRemovesOneItem`, `TestTUIReclaimRemovesPickedItems`, `TestTUIReclaimSelectAll`, `TestTUIReclaimRiskyItemNeedsItsID`, `TestTUIReclaimEscStopsARemoval`, `TestTUIReclaimStoppedScanShowsNoList`, `TestTUIReclaimCheckboxes`, `TestTUIReclaimAllRow`, `TestTUIReclaimEnterFollowsTheTicks`, `TestTUIReclaimTickingKeepsTheTableStill`, `TestTUIReclaimEscUndoesOneThingAtATime`, `TestTUIReclaimNoAllRowForRiskyOnly`, `TestTUIEscUnticksOnSuggestions`.
