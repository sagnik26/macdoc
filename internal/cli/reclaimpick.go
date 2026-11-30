package cli

import (
	tea "charm.land/bubbletea/v2"

	"github.com/sagnik26/macdoc/internal/model"
)

// /reclaim in the dashboard shows what a fresh scan found and removes nothing
// by itself (ADR 0018). The page is the suggestions table: Enter removes the
// selected item, space picks several, a picks every SAFE and CAUTION one, and
// every removal goes through the confirmation box. Installed apps are left to
// retire, so they are not listed.

// openReclaim shows the reclaim page, with nothing picked.
func (m TuiModel) openReclaim() (tea.Model, tea.Cmd) {
	if m.Data == nil {
		m.Flash = "Scan first: /reclaim works from a fresh scan."
		return m, nil
	}
	m.reclaiming = true
	m.Overlay, m.Detail, m.scroll, m.Cursor = overlayReclaim, false, 0, 0
	clear(m.Marked)
	return m, nil
}

// leaveReclaim closes the reclaim page and forgets what was picked on it.
func (m *TuiModel) leaveReclaim() {
	if !m.reclaiming {
		return
	}
	m.reclaiming, m.Detail, m.scroll, m.Cursor = false, false, 0, 0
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
		if m.Detail {
			m.Detail, m.scroll = false, 0
			return m, nil
		}
		m.leaveReclaim()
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
		if listed {
			m.Detail, m.scroll = true, 0
		}
	case "space":
		m.toggleMark()
	case "a":
		m.toggleAll()
	case "x":
		return m.hideCurrent()
	default:
		m.moveCursor(k)
	}
	return m, nil
}

// toggleAll picks every SAFE and CAUTION suggestion macdoc can remove, or
// drops them when they are all picked already. A RISKY item is only ever
// picked by name, with space, and installed apps are left to retire.
func (m *TuiModel) toggleAll() {
	var ids []string
	first, picked := -1, 0
	for i, op := range m.Items() {
		group := op.Risk == model.RiskSafe || op.Risk == model.RiskCaution
		if !group || op.Method == model.MethodAdvise || installedAppRecipes[op.RecipeID] {
			continue
		}
		if first < 0 {
			first = i
		}
		if m.Marked[op.ID] {
			picked++
		}
		ids = append(ids, op.ID)
	}
	if len(ids) == 0 {
		m.Flash = "Nothing SAFE or CAUTION to select."
		return
	}
	if picked == len(ids) {
		for _, id := range ids {
			delete(m.Marked, id)
		}
		m.Flash = "Selection cleared."
		return
	}
	for _, id := range ids {
		m.Marked[id] = true
	}
	// Enter on an advice row explains it, so leave the cursor on a picked one.
	if ops := m.Items(); m.Cursor < len(ops) && !m.Marked[ops[m.Cursor].ID] {
		m.Cursor = first
	}
	m.Flash = "Selected every SAFE and CAUTION item. RISKY ones are picked one by one with space."
}
