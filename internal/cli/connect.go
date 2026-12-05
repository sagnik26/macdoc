package cli

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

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
		m.mcpAsking = false
		if k == "y" || k == "Y" {
			m.setMCPWrite(true)
		} else {
			m.Flash = "MCP cleanup stays off."
		}
		return m, nil, true
	}
	switch k {
	case "space", " ":
		if m.IntroStatus.MCPWrite {
			m.setMCPWrite(false)
		} else {
			m.mcpAsking = true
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

// mcpBody is the MCP page: the command, the setting and the tools.
func (m TuiModel) mcpBody() string {
	t := m.t
	on := m.IntroStatus.MCPWrite
	var b strings.Builder
	head := func(s string) { fmt.Fprintf(&b, "\n  %s\n", t.heading(s)) }
	line := func(s string) { fmt.Fprintf(&b, "    %s\n", s) }

	head("COMMAND")
	line(t.accent.Render(fmt.Sprintf("%-16s", "Claude Code")) + t.text.Render(claudeCodeCmd))
	line(t.accent.Render(fmt.Sprintf("%-16s", "Claude Desktop")) + t.text.Render(`Add this to claude_desktop_config.json, under "mcpServers":`))
	line(strings.Repeat(" ", 16) + t.text.Render(fmt.Sprintf(`"macdoc": {"command": %q, "args": ["mcp"]}`, display(m.macdocBinary()))))
	line(strings.Repeat(" ", 16) + t.muted.Render("Then restart Claude Desktop."))

	state := t.muted.Render("[ ○ Off ]")
	if on {
		state = t.warn.Render("[ ● On  ]")
	}
	fmt.Fprintf(&b, "\n  %s  %s\n", t.heading("MCP CLEANUP"), state)
	if on {
		line(t.text.Render("Claude can clean SAFE and CAUTION items. You approve each cleanup."))
	} else {
		for _, l := range []string{
			"When MCP cleanup is on, Claude can clean SAFE and CAUTION items.",
			"Before each cleanup, macdoc shows a dialog. You approve or cancel.",
			"Claude cannot clean RISKY items, apps or system locations.",
			"To clean them, use macdoc reclaim or macdoc retire.",
		} {
			line(t.text.Render(l))
		}
	}
	if m.mcpAsking {
		b.WriteString("\n")
		for _, l := range mcpCleanupAsk {
			fmt.Fprintf(&b, "    %s %s\n", t.faint.Render("│"), t.text.Render(l))
		}
		fmt.Fprintf(&b, "    %s %s\n", t.faint.Render("│"), t.warn.Render("Turn on? [y/N]"))
	}

	tools := mcp.ToolList()
	active := len(tools) - 1
	if on {
		active = len(tools)
	}
	fmt.Fprintf(&b, "\n  %s  %s\n", t.heading("TOOLS"), t.muted.Render(fmt.Sprintf("%d of %d on", active, len(tools))))
	for _, tl := range tools {
		name, text := t.accent.Render(fmt.Sprintf("%-23s", tl.Name)), t.text.Render(tl.Text)
		if tl.Writes {
			mark := t.muted.Render("off")
			if on {
				mark = t.warn.Render("on")
			} else {
				name, text = t.faint.Render(fmt.Sprintf("%-23s", tl.Name)), t.faint.Render(tl.Text)
			}
			text += "  " + mark
		}
		line(name + " " + text)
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
	return t.faint.Render("○ ") + t.muted.Render(MCPCleanupState(false))
}
