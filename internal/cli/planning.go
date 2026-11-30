package cli

import (
	"fmt"
	"time"

	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/planner"
)

// NowFunc is the dashboard's clock (tests fix it).
var NowFunc = time.Now

// toggleMark marks or unmarks the selected suggestion for a plan.
// Advice-only items can't be marked: macdoc takes no action on them.
func (m *TuiModel) toggleMark() {
	ops := m.Items()
	if m.Cursor >= len(ops) {
		return
	}
	op := ops[m.Cursor]
	if op.Method == model.MethodAdvise || op.Risk == model.RiskAdvise {
		m.Flash = "Advice-only items can't go into a plan: macdoc takes no action on them."
		return
	}
	if m.Marked[op.ID] {
		delete(m.Marked, op.ID)
	} else {
		m.Marked[op.ID] = true
	}
	m.moveCursor("down")
}

// MarkedSelector plans the marked suggestions in ranked order, or the
// selected one if none is marked. It returns nil (with a flash) if there is
// nothing to plan.
func (m *TuiModel) MarkedSelector() *planner.Selector {
	var ids []string
	for _, op := range m.Items() {
		if m.Marked[op.ID] {
			ids = append(ids, op.ID)
		}
	}
	if len(ids) == 0 {
		ops := m.Items()
		if m.Cursor >= len(ops) {
			m.Flash = "Nothing to plan."
			return nil
		}
		op := ops[m.Cursor]
		if op.Method == model.MethodAdvise || op.Risk == model.RiskAdvise {
			m.Flash = "That one is advice only. Mark items with space, then press p."
			return nil
		}
		ids = []string{op.ID}
	}
	return &planner.Selector{IDs: ids}
}

// markedTotal is the number of marked items and their known bytes.
func (m TuiModel) markedTotal() (int, int64) {
	n, sum := 0, int64(0)
	for _, op := range m.markedItems() {
		n++
		if op.Bytes.Source != model.SourceUnknown {
			sum += op.Bytes.Value
		}
	}
	return n, sum
}

// markedItems is every marked suggestion, in ranked order.
func (m TuiModel) markedItems() []model.Opportunity {
	var out []model.Opportunity
	for _, op := range m.Items() {
		if m.Marked[op.ID] {
			out = append(out, op)
		}
	}
	return out
}

// markedNote is the list header's marked summary, "" if nothing is marked.
func (m TuiModel) markedNote() string {
	n, sum := m.markedTotal()
	if n == 0 {
		return ""
	}
	return m.t.accent.Render(fmt.Sprintf("✓ %d marked · %s", n, tierTotal(sum, m.markedItems()))) +
		m.t.muted.Render(" · enter remove")
}
