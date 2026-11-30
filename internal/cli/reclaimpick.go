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
// by itself (ADR 0018). The page is the suggestions table: Enter removes the
// selected item, space picks several, a picks every SAFE and CAUTION one shown,
// and every removal goes through the confirmation box. A risk filter sits in a
// box under the table that tab or the arrows can reach. It selects rows; the
// table always lists the same items.
// Installed apps are left to retire, so they are not listed.

// The places the reclaim page's cursor can be.
const (
	focusTable = iota
	focusRisk
	focusStops // how many there are
)

// riskAll is the filter choice that selects every SAFE and CAUTION item. ""
// is no choice.
const riskAll model.Risk = "All"

// openReclaim shows the reclaim page, with nothing picked and no filter.
func (m TuiModel) openReclaim() (tea.Model, tea.Cmd) {
	if m.Data == nil {
		m.Flash = "Scan first: /reclaim works from a fresh scan."
		return m, nil
	}
	m.reclaiming = true
	m.Overlay, m.Detail, m.scroll, m.Cursor = overlayReclaim, false, 0, 0
	m.filterRisk, m.focus = "", focusTable
	clear(m.Marked)
	return m, nil
}

// leaveReclaim closes the reclaim page and forgets what was picked on it.
func (m *TuiModel) leaveReclaim() {
	if !m.reclaiming {
		return
	}
	m.reclaiming, m.Detail, m.scroll, m.Cursor = false, false, 0, 0
	m.filterRisk, m.focus = "", focusTable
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

// reclaimBack is esc: it undoes one thing at a time, so one press never loses a
// selection and the page at once. It closes the details, then cancels the
// selection and its filter, then leaves the filter box, then the page.
func (m *TuiModel) reclaimBack() {
	switch n, _ := m.markedTotal(); {
	case m.Detail:
		m.Detail, m.scroll = false, 0
	case n > 0:
		clear(m.Marked)
		m.filterRisk, m.focus = "", focusTable
		m.Flash = "Selection cleared. esc again goes back."
	case m.focus != focusTable:
		m.focus = focusTable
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
		m.pickCurrent()
	default:
		m.scrollBy(k)
	}
	return m, nil
}

// reclaimListKey handles the keys of the table and of the filter under it.
func (m TuiModel) reclaimListKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "tab":
		m.focus = (m.focus + 1) % focusStops
	case "shift+tab":
		m.focus = (m.focus + focusStops - 1) % focusStops
	case "a":
		m.toggleAll()
	case "f":
		m.stepFilter(1)
	default:
		if m.focus != focusTable {
			return m.reclaimFilterKey(k)
		}
		return m.reclaimTableKey(k)
	}
	return m, nil
}

// reclaimTableKey handles the keys while the cursor is in the table. Moving
// down past the last row goes on into the filter.
func (m TuiModel) reclaimTableKey(k string) (tea.Model, tea.Cmd) {
	listed := len(m.Items()) > 0
	switch k {
	case "enter":
		if listed {
			return m.startRemove()
		}
	case "e":
		if listed {
			m.Detail, m.scroll = true, 0
		}
	case "space":
		m.pickCurrent()
	case "x":
		return m.hideCurrent()
	case "down", "j":
		if m.Cursor >= len(m.Items())-1 {
			m.focus = focusRisk
			break
		}
		m.moveCursor(k)
	default:
		m.moveCursor(k)
	}
	return m, nil
}

// reclaimFilterKey handles the keys while the cursor is in the filter.
func (m TuiModel) reclaimFilterKey(k string) (tea.Model, tea.Cmd) {
	switch k {
	case "up", "k":
		m.focus = focusTable
	case "left", "h":
		m.stepFilter(-1)
	case "right", "l", "space":
		m.stepFilter(1)
	case "enter":
		return m.removeFiltered()
	}
	return m, nil
}

// removeFiltered is Enter in the filter: it asks to remove what is selected, and
// never falls back to the row the cursor left behind.
func (m TuiModel) removeFiltered() (tea.Model, tea.Cmd) {
	if n, _ := m.markedTotal(); n == 0 {
		m.Flash = "Nothing is selected. Choose with ←→, or select items in the table."
		return m, nil
	}
	return m.planRemove(m.MarkedSelector())
}

// pickCurrent selects or deselects the highlighted item by hand, so the filter
// no longer describes the selection.
func (m *TuiModel) pickCurrent() {
	m.filterRisk = ""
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
	m.filterRisk = ""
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
	if ops := m.Items(); m.Cursor < len(ops) && !m.Marked[ops[m.Cursor].ID] {
		m.Cursor = slices.IndexFunc(ops, func(op model.Opportunity) bool { return op.ID == ids[0] })
	}
	m.Flash = "Selected every SAFE and CAUTION item. RISKY ones are picked one by one with space."
}

// --- the filter ---

// stepFilter moves the risk filter by one choice, with "no choice" before the
// first and after the last, and selects what matches. The table and its cursor
// stay as they are.
func (m *TuiModel) stepFilter(by int) {
	all := append([]model.Risk{""}, m.riskChoices()...)
	i := max(0, slices.Index(all, m.filterRisk))
	m.filterRisk = all[(i+by+len(all))%len(all)]
	m.applyFilter()
}

// applyFilter makes the filter the selection of SAFE and CAUTION items: those
// that match are selected and the others are not. A RISKY item picked by hand
// stays picked. With no choice, none are selected.
func (m *TuiModel) applyFilter() {
	for _, id := range bulkIDs(m.Items()) {
		delete(m.Marked, id)
	}
	if m.filterRisk == "" {
		return
	}
	for _, op := range m.Items() {
		if m.filterRisk != riskAll && op.Risk != m.filterRisk {
			continue
		}
		for _, id := range bulkIDs([]model.Opportunity{op}) {
			m.Marked[id] = true
		}
	}
}

// fitFilter clears the filter once nothing is selected any more, after a
// removal or a new scan.
func (m *TuiModel) fitFilter() {
	if n, _ := m.markedTotal(); n == 0 {
		m.filterRisk = ""
	}
}

// riskChoices are what the filter can select: all, then SAFE and CAUTION where
// there are such items. It is empty when nothing can be selected as a group.
func (m TuiModel) riskChoices() []model.Risk {
	ids := bulkIDs(m.Items())
	var out []model.Risk
	for _, tier := range engine.TierOrder {
		if slices.ContainsFunc(opsInTier(m.Items(), tier), func(op model.Opportunity) bool { return slices.Contains(ids, op.ID) }) {
			out = append(out, tier)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return append([]model.Risk{riskAll}, out...)
}

// filterPanel is the box under the table that holds the filter, with one line
// under it that says what Enter and esc do now. Its height never changes, so
// the table above it keeps the same rows.
func (m TuiModel) filterPanel(width int) string {
	t := m.t
	inner := max(20, width-6) // the margins, the border and its padding
	rows := t.heading("Filter") + t.muted.Render("  select SAFE and CAUTION items") + "\n" + m.filterRow()
	// A heavier frame shows, with or without color, that the cursor is inside.
	border, color := lipgloss.RoundedBorder(), colMuted
	if m.focus != focusTable {
		border, color = lipgloss.ThickBorder(), colAccent
	}
	box := t.style().Border(border).BorderForeground(t.c(color)).Padding(0, 1).Width(inner + 4).Render(rows)
	hint := truncateANSI(m.filterHint(), max(20, width-2))
	return indentLines(box, " ") + "\n" + indentLines(t.accent.Render(hint), " ")
}

// filterRow is the risk filter: a pointer when the cursor is on it, then its
// choices with the chosen one, if any, in brackets.
func (m TuiModel) filterRow() string {
	t := m.t
	row := "  " + t.muted.Render("Risk (f) ")
	if m.focus == focusRisk {
		row = t.brand.Bold(true).Render("▸ ") + t.accent.Bold(true).Render("Risk (f) ")
	}
	choices := m.riskChoices()
	if len(choices) == 0 {
		return row + " " + t.muted.Render("nothing to select")
	}
	for _, c := range choices {
		name := string(c)
		if c != riskAll {
			name = riskLabel(c)
		}
		if c == m.filterRisk {
			row += " " + t.accent.Bold(true).Render("["+name+"]")
		} else {
			row += " " + t.muted.Render(name)
		}
	}
	return row
}

// filterHint says what Enter and esc do from where the cursor is.
func (m TuiModel) filterHint() string {
	n, _ := m.markedTotal()
	switch {
	case n > 0:
		enter := fmt.Sprintf("Enter to delete the %d selected item%s", n, plural(n, "", "s"))
		ops := m.Items()
		if m.focus == focusTable && m.Cursor < len(ops) && ops[m.Cursor].Risk == model.RiskAdvise {
			enter = "Enter to see the steps"
		}
		return enter + " · Esc to cancel"
	case m.focus != focusTable:
		return "←→ to choose · Esc back to the table"
	}
	return "tab or ↓ to select by risk"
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
