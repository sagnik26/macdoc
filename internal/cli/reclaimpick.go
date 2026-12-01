package cli

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
)

// /reclaim in the dashboard shows what a fresh scan found and removes nothing
// by itself (ADR 0018). The page is the suggestions table: each row it can
// remove has a checkbox that space ticks, a row above them ticks every SAFE and
// CAUTION one, Enter removes what is ticked (or the highlighted item when
// nothing is), and every removal goes through the confirmation box. Installed
// apps are left to retire, so they are not listed.

// openReclaim shows the reclaim page, with nothing ticked.
func (m TuiModel) openReclaim() (tea.Model, tea.Cmd) {
	if m.Data == nil {
		m.Flash = "Scan first: /reclaim works from a fresh scan."
		return m, nil
	}
	m.reclaiming = true
	m.Overlay, m.Detail, m.scroll, m.Cursor = overlayReclaim, false, 0, 0
	m.onAll = false
	clear(m.Marked)
	return m, nil
}

// leaveReclaim closes the reclaim page and forgets what was picked on it.
func (m *TuiModel) leaveReclaim() {
	if !m.reclaiming {
		return
	}
	m.reclaiming, m.Detail, m.scroll, m.Cursor = false, false, 0, 0
	m.onAll = false
	if m.Overlay == overlayReclaim {
		m.Overlay = OverlayNone
	}
	clear(m.Marked)
}

// reclaimKey handles the keys of the reclaim page.
func (m TuiModel) reclaimKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "q":
		return m, tea.Quit
	case "esc":
		m.reclaimBack()
	case "?":
		m.Overlay, m.scroll = overlayHelp, 0
	case "/":
		m.InputMode, m.pick = '/', 0
		m.input.SetValue("")
		m.input.Focus()
	case "r":
		return m.RunCommand("/reclaim")
	default:
		if m.Detail {
			return m.reclaimDetailKey(k)
		}
		return m.reclaimListKey(k)
	}
	return m, nil
}

// reclaimBack is esc: it undoes one thing at a time, so one press never loses
// the ticks and the page at once. It closes the details, then unticks
// everything, then leaves.
func (m *TuiModel) reclaimBack() {
	switch n, _ := m.markedTotal(); {
	case m.Detail:
		m.Detail, m.scroll = false, 0
	case n > 0:
		clear(m.Marked)
		m.Flash = "Selection cleared. esc again goes back."
	default:
		m.leaveReclaim()
	}
}

// reclaimDetailKey handles the keys while one item's details fill the page.
func (m TuiModel) reclaimDetailKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "enter", "e":
		m.Detail, m.scroll = false, 0
	case "space":
		m.toggleMark()
	default:
		m.scrollBy(k)
	}
	return m, nil
}

// reclaimListKey handles the keys of the table itself.
func (m TuiModel) reclaimListKey(k string) (tea.Model, tea.Cmd) {
	listed := len(m.Items()) > 0
	switch k {
	case "enter":
		if listed {
			return m.startRemove()
		}
	case "e":
		if listed && !m.onAll {
			m.Detail, m.scroll = true, 0
		}
	case "space":
		m.tickCurrent()
	case "a":
		m.toggleAll()
	case "x":
		return m.hideCurrent()
	default:
		m.moveCursor(k)
	}
	return m, nil
}

// tickCurrent is space: it ticks or unticks the highlighted row.
func (m *TuiModel) tickCurrent() {
	if m.onAll {
		m.toggleAll()
		return
	}
	m.toggleMark()
}

// bulkIDs are the items that can be taken as a group: SAFE and CAUTION ones
// macdoc can remove. A RISKY item is only ever picked by name, and installed
// apps are left to retire.
func bulkIDs(ops []model.Opportunity) []string {
	var ids []string
	for _, op := range ops {
		group := op.Risk == model.RiskSafe || op.Risk == model.RiskCaution
		if group && op.Method != model.MethodAdvise && !installedAppRecipes[op.RecipeID] {
			ids = append(ids, op.ID)
		}
	}
	return ids
}

// toggleAll picks every SAFE and CAUTION suggestion macdoc can remove, or
// drops them when they are all picked already.
func (m *TuiModel) toggleAll() {
	ids := bulkIDs(m.Items())
	if len(ids) == 0 {
		m.Flash = "Nothing SAFE or CAUTION to select."
		return
	}
	if !slices.ContainsFunc(ids, func(id string) bool { return !m.Marked[id] }) {
		for _, id := range ids {
			delete(m.Marked, id)
		}
		m.Flash = "Cleared the SAFE and CAUTION items."
		return
	}
	for _, id := range ids {
		m.Marked[id] = true
	}
	// Enter on an advice row explains it, so leave the cursor on a picked one.
	if ops := m.Items(); !m.onAll && m.Cursor < len(ops) && !m.Marked[ops[m.Cursor].ID] {
		m.Cursor = slices.IndexFunc(ops, func(op model.Opportunity) bool { return op.ID == ids[0] })
	}
	m.Flash = "Selected every SAFE and CAUTION item. RISKY ones are picked one by one with space."
}

// --- the checkboxes ---

// hasAllRow reports whether the table starts with the row that ticks every
// SAFE and CAUTION item: only when there is such an item.
func (m TuiModel) hasAllRow() bool { return len(bulkIDs(m.Items())) > 0 }

// allBox is that row's checkbox: empty, ticked, or "-" when only some of its
// items are ticked. It is "" when the row is not shown.
func (m TuiModel) allBox() string {
	ids := bulkIDs(m.Items())
	if len(ids) == 0 {
		return ""
	}
	n := 0
	for _, id := range ids {
		if m.Marked[id] {
			n++
		}
	}
	switch n {
	case 0:
		return "[ ]"
	case len(ids):
		return "[x]"
	}
	return "[-]"
}

// tickHint is the line under the table: what space, Enter and esc do from the
// highlighted row. A line too long for width gets a shorter wording, never a
// second line, so the table keeps its rows.
func (m TuiModel) tickHint(width int) string {
	n, _ := m.markedTotal()
	var op model.Opportunity
	if ops := m.Items(); !m.onAll && m.Cursor < len(ops) {
		op = ops[m.Cursor]
	}
	advice := op.Risk == model.RiskAdvise || op.Method == model.MethodAdvise
	ticked := fmt.Sprintf("%d ticked item%s", n, plural(n, "", "s"))
	var long, short string
	switch {
	case advice && n == 0:
		long = "Enter to see the steps"
	case advice:
		long = "Enter to see the steps · Esc to cancel"
	case n == 0 && m.onAll:
		long = "Space to tick all SAFE and CAUTION items"
	case n == 0:
		long = "Space to tick · Enter to delete the highlighted item"
	case !m.onAll && !m.Marked[op.ID]:
		long = "Enter to delete the " + ticked + " (not the highlighted one) · Esc to cancel"
		short = fmt.Sprintf("Enter: delete %d ticked, not this one · Esc: cancel", n)
	default:
		long = "Enter to delete the " + ticked + " · Esc to cancel"
	}
	if short != "" && lipgloss.Width(long) > width {
		long = short
	}
	return truncateANSI(long, width)
}

// allRowDetail stands in for an item's details while the row that ticks every
// SAFE and CAUTION item is highlighted.
func (m TuiModel) allRowDetail() string {
	t := m.t
	ids := bulkIDs(m.Items())
	var ops []model.Opportunity
	for _, op := range m.Items() {
		if slices.Contains(ids, op.ID) {
			ops = append(ops, op)
		}
	}
	return fmt.Sprintf("\n %s\n   %s\n", t.heading("All SAFE and CAUTION"),
		t.muted.Render(fmt.Sprintf("%d item%s · %s. RISKY ones are ticked one by one.", len(ops), plural(len(ops), "", "s"), tierTotal(knownTotal(ops), ops))))
}

// --- the selection ---

// selectionSummary sits above the highlighted item's details once something is
// marked: how much is selected, by risk and by what it costs to get back.
func (m TuiModel) selectionSummary(width int) string {
	ops := m.markedItems()
	if len(ops) == 0 {
		return ""
	}
	t := m.t
	var b strings.Builder
	fmt.Fprintf(&b, "\n %s %s\n", t.heading("Selected"),
		t.size.Render(fmt.Sprintf("%d item%s · %s", len(ops), plural(len(ops), "", "s"), tierTotal(knownTotal(ops), ops))))
	for _, tier := range engine.TierOrder {
		if in := opsInTier(ops, tier); len(in) > 0 {
			fmt.Fprintf(&b, "   %s %s\n", t.riskStyle(tier).Bold(true).Render(fmt.Sprintf("%-8s", riskLabel(tier))),
				t.muted.Render(fmt.Sprintf("%d · %s", len(in), tierTotal(knownTotal(in), in))))
		}
	}
	b.WriteString("   " + t.muted.Render(restoreCosts(ops)) + "\n")
	b.WriteString(" " + t.faint.Render(strings.Repeat("─", max(0, width-2))))
	return b.String()
}

// restoreCosts counts ops by what it takes to get them back.
func restoreCosts(ops []model.Opportunity) string {
	count := map[model.RestoreKind]int{}
	for _, op := range ops {
		count[op.Restore.Kind]++
	}
	rebuild, again := count[model.RestoreRebuild], count[model.RestoreRedownload]
	var parts []string
	if rebuild > 0 {
		parts = append(parts, fmt.Sprintf("Rebuild %d", rebuild))
	}
	if again > 0 {
		parts = append(parts, fmt.Sprintf("Download again %d", again))
	}
	if rest := len(ops) - rebuild - again; rest > 0 {
		parts = append(parts, fmt.Sprintf("Can't be restored %d", rest))
	}
	return strings.Join(parts, " · ")
}
