package cli

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sagnik26/macdoc/internal/config"
	"github.com/sagnik26/macdoc/internal/mcp"
)

// This file is the dashboard's MCP page (ADR 0025): how to connect Claude,
// the MCP cleanup setting, and the tools Claude gets. Space turns MCP cleanup
// on (after a y/N) or off (at once). The dashboard runs at a real terminal, so
// the person here is the one who approves turning it on.

const claudeCodeCmd = "claude mcp add macdoc -- macdoc mcp"

// loadMCPWrite reads the MCP cleanup setting; an unreadable file means off.
func loadMCPWrite(home string) bool {
	c, err := config.Load(home)
	return err == nil && c.MCPWrite
}

// openMCP is /mcp: the MCP page.
func (m TuiModel) openMCP() (tea.Model, tea.Cmd) {
	m.Overlay, m.scroll, m.mcpAsking = overlayMCP, 0, false
	if m.Deps != nil {
		m.IntroStatus.MCPWrite = loadMCPWrite(m.Deps.Home)
	}
	return m, nil
}

// mcpKey handles the MCP page's keys.
func (m TuiModel) mcpKey(k string) (tea.Model, tea.Cmd, bool) {
	if m.mcpAsking {
		return m.mcpDialogKey(k)
	}
	switch k {
	case "space", " ":
		if m.IntroStatus.MCPWrite {
			m.setMCPWrite(false)
		} else {
			m.mcpAsking, m.mcpYes = true, false
		}
	case "c":
		m.Flash = "Copied: " + claudeCodeCmd
		return m, tea.SetClipboard(claudeCodeCmd), true
	case "esc", "q", "enter":
		m.Overlay, m.scroll = OverlayNone, 0
	default:
		m.scrollBy(k)
	}
	return m, nil, true
}

// mcpDialogKey handles the "Turn on MCP cleanup?" dialog. Only y, or Enter
// on the Turn on button, turns it on; n, esc and Enter on Keep off close it.
// Other keys do nothing, so a stray key never answers for the person.
func (m TuiModel) mcpDialogKey(k string) (tea.Model, tea.Cmd, bool) {
	yes, answered := false, true
	switch k {
	case "y", "Y":
		yes = true
	case "n", "N", "esc", "q":
	case "enter":
		yes = m.mcpYes
	case "left", "right", "tab", "shift+tab", "h", "l":
		m.mcpYes, answered = !m.mcpYes, false
	default:
		answered = false
	}
	if !answered {
		return m, nil, true
	}
	m.mcpAsking, m.mcpYes = false, false
	if yes {
		m.setMCPWrite(true)
	} else {
		m.Flash = "MCP cleanup stays off."
	}
	return m, nil, true
}

// setMCPWrite saves the setting and says what changed.
func (m *TuiModel) setMCPWrite(on bool) {
	if m.Deps == nil {
		return
	}
	if err := SetMCPWrite(m.Deps.Home, on); err != nil {
		m.Flash = "Couldn't save the setting: " + err.Error()
		return
	}
	m.IntroStatus.MCPWrite = on
	m.Flash = MCPCleanupState(on)
}

// macdocBinary is the path the Claude Desktop config needs.
func (m TuiModel) macdocBinary() string {
	if m.Deps != nil && m.Deps.Binary != "" {
		return m.Deps.Binary
	}
	if p, err := os.Executable(); err == nil {
		return p
	}
	return "/full/path/to/macdoc"
}

// mcpBody is the MCP page: the setting first, then the command and the tools.
func (m TuiModel) mcpBody() string {
	var b strings.Builder
	b.WriteString("\n" + m.mcpCard())
	b.WriteString(m.mcpCommands())
	b.WriteString(m.mcpTools())
	return b.String()
}

// mcpCommands is the COMMAND section: one block per Claude app, the app's
// name on its own line and what to do indented below it, with a blank line
// between the two so they don't run together.
func (m TuiModel) mcpCommands() string {
	t := m.t
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s\n", t.heading("COMMAND"))
	fmt.Fprintf(&b, "    %s  %s\n", t.accent.Bold(true).Render("Claude Code"), t.muted.Render("run in Terminal · c copies it"))
	fmt.Fprintf(&b, "      %s %s\n\n", t.faint.Render("$"), t.text.Render(claudeCodeCmd))
	fmt.Fprintf(&b, "    %s\n", t.accent.Bold(true).Render("Claude Desktop"))
	fmt.Fprintf(&b, "      %s %s\n", t.muted.Render("1."), t.text.Render(`In claude_desktop_config.json, under "mcpServers", add:`))
	fmt.Fprintf(&b, "         %s\n", t.text.Render(fmt.Sprintf(`"macdoc": {"command": %q, "args": ["mcp"]}`, display(m.macdocBinary()))))
	fmt.Fprintf(&b, "      %s %s\n", t.muted.Render("2."), t.text.Render("Restart Claude Desktop."))
	return b.String()
}

// mcpTools is the TOOLS table: each tool's name, whether it only reads or
// can change the disk, and what it does. The write tool is grey and marked
// off while MCP cleanup is off.
func (m TuiModel) mcpTools() string {
	t, on := m.t, m.IntroStatus.MCPWrite
	tools := mcp.ToolList()
	active := len(tools) - 1
	if on {
		active = len(tools)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n  %s  %s\n", t.heading("TOOLS"), t.muted.Render(fmt.Sprintf("%d of %d on", active, len(tools))))
	fmt.Fprintf(&b, "    %s %s %s\n", t.muted.Render(fmt.Sprintf("%-23s", "NAME")), t.muted.Render(fmt.Sprintf("%-6s", "TYPE")), t.muted.Render("WHAT IT DOES"))
	for _, tl := range tools {
		name, kind, text := t.accent.Render(fmt.Sprintf("%-23s", tl.Name)), t.Ok.Render(fmt.Sprintf("%-6s", "read")), t.text.Render(tl.Text)
		if tl.Writes {
			kind, text = t.warn.Bold(true).Render(fmt.Sprintf("%-6s", "write")), text+"  "+t.warn.Render("on")
			if !on {
				name = t.faint.Render(fmt.Sprintf("%-23s", tl.Name))
				kind = t.faint.Render(fmt.Sprintf("%-6s", "write"))
				text = t.faint.Render(tl.Text) + "  " + t.muted.Render("off")
			}
		}
		fmt.Fprintf(&b, "    %s %s %s\n", name, kind, text)
	}
	return b.String()
}

// mcpCard is the MCP cleanup switch: a framed card with a sliding knob, the
// state in bold, what it means and the key that changes it. The frame is grey
// when off and amber when on, and the knob and word differ too, so the state
// reads the same with no color.
func (m TuiModel) mcpCard() string {
	t, on := m.t, m.IntroStatus.MCPWrite
	inner := min(68, max(40, m.w-10))
	// The switch: both positions labeled, the knob at the active end and that
	// label bold, so it reads as a toggle with or without color.
	frame, state := t.faint, ""
	sw := t.text.Bold(true).Render("OFF") + "  " + t.muted.Render("●━━━━━○") + "  " + t.faint.Render("ON")
	hint := "turn on"
	if on {
		frame, state, hint = t.warn, "Claude can clean SAFE and CAUTION items after you approve.", "turn off"
		sw = t.faint.Render("OFF") + "  " + t.warn.Render("○━━━━━●") + "  " + t.warn.Bold(true).Render("ON")
	}
	// The key that flips the switch, as a keycap on a tinted background and
	// in brackets, so it reads as a key to press with or without color,
	// pushed to the card's right edge.
	keycap := t.style().Background(t.c(colSelect)).Foreground(t.c(colAccent)).Bold(true).Render("[ space ]")
	h := t.muted.Render("Press ") + keycap + t.text.Render(" to "+hint)
	lead := t.accent.Render("▸ ") + sw
	top := lead + strings.Repeat(" ", max(1, inner-lipgloss.Width(lead)-lipgloss.Width(h))) + h
	if m.mcpAsking {
		top = t.accent.Render("▸ ") + sw // the answer keys are below
	}
	rows := []string{top}
	if state != "" {
		rows = append(rows, "  "+t.text.Render(state))
	}
	switch {
	case m.mcpAsking:
		// the dialog below says the rest
	case on:
		rows = append(rows, "", t.muted.Render("Before each cleanup, macdoc shows a dialog in the Claude app."),
			t.muted.Render("Claude cannot clean RISKY items, apps or system locations."))
	default:
		rows = append(rows, "")
		for _, l := range []string{
			"When it is on, Claude can clean SAFE and CAUTION items.",
			"Before each cleanup, macdoc shows a dialog. You approve or cancel.",
			"Claude cannot clean RISKY items, apps or system locations.",
			"To clean them, use macdoc reclaim or macdoc retire.",
		} {
			rows = append(rows, t.muted.Render(l))
		}
	}
	var b strings.Builder
	title := " MCP CLEANUP "
	fmt.Fprintf(&b, "  %s%s%s\n", frame.Render("╭─"), t.heading(title), frame.Render(strings.Repeat("─", inner+2-1-len(title))+"╮"))
	for _, r := range rows {
		r = truncateANSI(r, inner)
		fmt.Fprintf(&b, "  %s %s%s %s\n", frame.Render("│"), r, strings.Repeat(" ", max(0, inner-lipgloss.Width(r))), frame.Render("│"))
	}
	fmt.Fprintf(&b, "  %s\n", frame.Render("╰"+strings.Repeat("─", inner+2)+"╯"))
	if m.mcpAsking {
		b.WriteString(m.mcpDialog(inner))
	}
	return b.String()
}

// mcpDialog is the question before MCP cleanup goes on: a box with a thick
// amber frame, a warning title, and two buttons. Keep off comes first and is
// selected at the start, so Enter alone changes nothing. The selected button
// has a thick frame and a ▸, so it shows with no color too.
func (m TuiModel) mcpDialog(inner int) string {
	t := m.t
	w := inner - 4
	pad := func(s string) string { return s + strings.Repeat(" ", max(0, w-lipgloss.Width(s))) }
	lines := []string{pad(t.warn.Bold(true).Render("⚠  " + mcpCleanupAsk[0])), pad("")}
	for _, l := range mcpCleanupAsk[2:] {
		st := t.text
		if strings.HasPrefix(l, "Warning:") {
			st = t.warn
		}
		lines = append(lines, pad(st.Render(truncateANSI(l, w))))
	}
	button := func(label string, selected bool) string {
		st := t.style().Border(lipgloss.RoundedBorder()).BorderForeground(t.c(colFaint)).Foreground(t.c(colMuted)).Padding(0, 2)
		if selected {
			st = st.Border(lipgloss.ThickBorder()).BorderForeground(t.c(colYellow)).Foreground(t.c(colYellow)).Bold(true)
			label = "▸ " + label
		} else {
			label = "  " + label
		}
		return st.Render(label)
	}
	row := lipgloss.JoinHorizontal(lipgloss.Top, button("Keep off", !m.mcpYes), "  ", button("Turn on", m.mcpYes))
	lines = append(lines, pad(""))
	for _, l := range strings.Split(row, "\n") {
		lines = append(lines, pad(strings.Repeat(" ", max(0, w-lipgloss.Width(row)))+l))
	}
	box := t.style().Border(lipgloss.ThickBorder()).BorderForeground(t.c(colYellow)).Padding(0, 1).Render(strings.Join(lines, "\n"))
	var b strings.Builder
	for _, l := range strings.Split(box, "\n") {
		fmt.Fprintf(&b, "    %s\n", l)
	}
	return b.String()
}

// mcpChip is the scan view's reminder that MCP cleanup is on; "" when off.
func (m TuiModel) mcpChip() string {
	if !m.IntroStatus.MCPWrite {
		return ""
	}
	return m.t.warn.Render("MCP cleanup · on")
}

// mcpStatusLine is the welcome screen's second status line.
func (m TuiModel) mcpStatusLine() string {
	t := m.t
	if m.IntroStatus.MCPWrite {
		return t.warn.Render("● ") + t.muted.Render(MCPCleanupState(true))
	}
	return t.faint.Render("○ ") + t.muted.Render("MCP cleanup: off.")
}
