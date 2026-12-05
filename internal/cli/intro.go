package cli

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/sagnik26/macdoc/internal/engine"
)

// The welcome screen: what macdoc is, how to start, and what it promises.
// Nothing runs until the user picks an action.

// IntroStatus is what the welcome screen knows without running anything:
// the latest scan, read from macdoc's own store.
type IntroStatus struct {
	HasScan bool
	Age     string // "2h ago"
	Bytes   int64
	Files   int64
	// MCPWrite is MCP cleanup (ADR 0025), read from the settings file.
	MCPWrite bool
}

func loadIntroStatus(home string) IntroStatus {
	mcpWrite := loadMCPWrite(home)
	info, age, err := engine.LastScan(home, time.Now())
	if err != nil {
		return IntroStatus{MCPWrite: mcpWrite}
	}
	return IntroStatus{HasScan: true, Age: age, Bytes: info.TotalBytes, Files: info.TotalFiles, MCPWrite: mcpWrite}
}

type introAction struct {
	cmd, desc string
	tag       string // shown beside the command name, such as "(Beta)"; empty for most
	group     string // the heading the command sits under
}

// introLabelWidth is the width of the command column: the longest name and
// its tag, so every description starts in the same column.
func introLabelWidth(actions []introAction) int {
	w := 0
	for _, a := range actions {
		n := len(a.cmd)
		if a.tag != "" {
			n += 1 + len(a.tag)
		}
		w = max(w, n)
	}
	return w
}

// introActions are the commands the welcome screen offers, each with what it
// does in a few words, in groups under a heading: what checks the Mac and
// shows where the space is, what changes the disk, the on-device AI,
// connecting Claude, and the live health page. Enter runs the highlighted one; the headings can't be chosen.
func (m TuiModel) introActions() []introAction {
	scan := "Check your whole Mac: Where space went, ranked suggestions, cleanup"
	if !m.IntroStatus.HasScan {
		scan = "First run: scans your disk once (1–2 min), then shows everything"
	}
	return []introAction{
		{cmd: "scan", desc: scan, group: "DIAGNOSE"},
		{cmd: "explore", desc: "Where the space is, as a folder tree you can open", group: "DIAGNOSE"},
		{cmd: "reclaim", desc: "See what can be cleaned, pick items and remove them", group: "ACT"},
		{cmd: "retire", desc: "Installed software and its data folders; delete what you don't need", group: "ACT"},
		{cmd: "ask", desc: "Ask in plain English why your Mac is full (on-device, read-only)", tag: "(Beta)", group: "ON-DEVICE AI"},
		{cmd: "mcp", desc: "Connect Claude. Turn MCP cleanup on or off.", group: "CONNECT"},
		{cmd: "vitals", desc: "Live CPU, memory, disk, network and battery", group: "HEALTH"},
	}
}

// macdocLogo is "macdoc" in the ANSI Shadow figlet style, built from glyphs.
func macdocLogo() []string {
	glyphs := map[rune][]string{
		'm': {"███╗   ███╗", "████╗ ████║", "██╔████╔██║", "██║╚██╔╝██║", "██║ ╚═╝ ██║", "╚═╝     ╚═╝"},
		'a': {" █████╗ ", "██╔══██╗", "███████║", "██╔══██║", "██║  ██║", "╚═╝  ╚═╝"},
		'c': {" ██████╗", "██╔════╝", "██║     ", "██║     ", "╚██████╗", " ╚═════╝"},
		'd': {"██████╗ ", "██╔══██╗", "██║  ██║", "██║  ██║", "██████╔╝", "╚═════╝ "},
		'o': {" ██████╗ ", "██╔═══██╗", "██║   ██║", "██║   ██║", "╚██████╔╝", " ╚═════╝ "},
	}
	rows := make([]string, 6)
	for _, r := range "macdoc" {
		for i := range rows {
			rows[i] += glyphs[r][i]
		}
	}
	return rows
}

// logoShades are the logo's six rows, top to bottom, along the gradient.
func logoShades() []duo {
	var out []duo
	for _, h := range gradient(6) {
		out = append(out, duo{h, h})
	}
	return out
}

func (m TuiModel) introView() string {
	t := m.t
	var blocks []string

	// Logo (or a compact title on small screens).
	logo := macdocLogo()
	if m.w >= lipgloss.Width(logo[0])+4 && m.h >= 34 {
		var lb strings.Builder
		shades := logoShades()
		for i, l := range logo {
			lb.WriteString(t.fg(shades[i]).Bold(true).Render(l) + "\n")
		}
		blocks = append(blocks, strings.TrimRight(lb.String(), "\n"))
	} else {
		blocks = append(blocks, t.brand.Render("◆ macdoc"))
	}
	blocks = append(blocks, t.text.Render("Why is my Mac full and slow? macdoc explains it,")+"\n"+
		t.text.Render("and helps you get space back without surprises."))

	descW := m.introDescWidth()

	// What macdoc already knows.
	st := m.IntroStatus
	status := t.warn.Render("● ") + t.muted.Render("No scan yet. Your first check scans the disk once.")
	if st.HasScan {
		status = t.Ok.Render("● ") + t.muted.Render(fmt.Sprintf("Last scan %s · %s in %s files", st.Age,
			engine.DecimalBytes(st.Bytes), groupDigits(st.Files)))
	}
	blocks = append(blocks, status+"\n"+m.mcpStatusLine())

	// Commands in groups, each under its heading; ↑↓ choose (the headings
	// are skipped) and Enter runs one. Nothing is written under the box. On a
	// short terminal the groups lose the blank lines between them, then
	// their headings, so every command still shows.
	layout := menuGrouped
	for ; layout < menuFlat; layout++ {
		all := append(append([]string{}, blocks...), m.introMenu(descW, layout))
		if strings.Count(strings.Join(all, "\n\n"), "\n")+1 <= m.introHeight() {
			break
		}
	}
	blocks = append(blocks, m.introMenu(descW, layout))

	// Center the Column of blocks horizontally.
	// Airier when there is room: two blank lines between the blocks, not one.
	body := strings.Join(blocks, "\n\n")
	if airy := strings.Join(blocks, "\n\n\n"); strings.Count(airy, "\n")+1 <= m.introHeight() {
		body = airy
	}
	width := 0
	for _, l := range strings.Split(body, "\n") {
		width = max(width, lipgloss.Width(l))
	}
	pad := strings.Repeat(" ", max(1, (m.w-width)/2))
	top := max(0, (m.introHeight()-strings.Count(body, "\n")-1)/2)
	return strings.Repeat("\n", top) + indentLines(body, pad)
}

// introMinDesc is the narrowest a command's explanation is shown on the
// welcome screen; below it the menu shows the names only.
const introMinDesc = 30

// introDescWidth is how wide the explanations beside the welcome menu's
// commands can be: the longest one when the window has room, cut with "…"
// when it is a little narrow, and 0 (names only) when it is too narrow.
func (m TuiModel) introDescWidth() int {
	items := m.introActions()
	longest := 0
	for _, a := range items {
		longest = max(longest, lipgloss.Width(a.desc))
	}
	// Two columns of margin each side, the card's border and padding (4),
	// the cursor (2), the names and the gap before the explanation (2).
	room := m.w - 4 - 4 - 2 - max(9, introLabelWidth(items)) - 2
	if room < introMinDesc {
		return 0
	}
	return min(longest, room)
}

// The welcome menu's layouts, from the roomiest to the most compact.
const (
	menuGrouped = iota // headings, a blank line between groups
	menuTight          // headings, no blank lines
	menuFlat           // no headings: the commands only
)

// introMenu is the welcome screen's box of commands, in the given layout,
// each with a short explanation cut to descW columns (none when descW is 0).
func (m TuiModel) introMenu(descW, layout int) string {
	t := m.t
	items := m.introActions()
	labelW := max(9, introLabelWidth(items))
	var rows []string
	if layout == menuGrouped {
		rows = append(rows, "")
	}
	for i, a := range items {
		if layout != menuFlat && (i == 0 || a.group != items[i-1].group) {
			if i > 0 && layout == menuGrouped {
				rows = append(rows, "")
			}
			rows = append(rows, t.fg(colMirror).Bold(true).Render(a.group)) // the logo gradient's pink
		}
		label := len(a.cmd)
		tag := ""
		if a.tag != "" {
			tag = " " + t.muted.Render(a.tag)
			label += 1 + len(a.tag)
		}
		gap := strings.Repeat(" ", labelW-label)
		desc := ""
		if descW > 0 {
			desc = "  " + truncateANSI(a.desc, descW)
		}
		if i == m.introPick {
			rows = append(rows, fmt.Sprintf("%s %s%s%s%s", t.brand.Render("▶"), t.Title.Render(a.cmd), tag, gap, t.text.Render(desc)))
		} else {
			rows = append(rows, fmt.Sprintf("  %s%s%s%s", t.accent.Render(a.cmd), tag, gap, t.muted.Render(desc)))
		}
	}
	if layout == menuGrouped {
		rows = append(rows, "")
	}
	return strings.TrimRight(t.Card(rows...), "\n")
}

// introHeight is the space above the footer on the welcome screen.
func (m TuiModel) introHeight() int {
	h := m.h - 1
	if m.InputMode != 0 {
		start, end := m.paletteWindow()
		h -= paletteChrome + end - start
	} else if m.Flash != "" {
		h--
	}
	return max(3, h)
}

func (m TuiModel) updateIntroKey(k string) (tea.Model, tea.Cmd) {
	n := len(m.introActions())
	switch k {
	case "up", "k", "shift+tab":
		m.introPick = (m.introPick + n - 1) % n
	case "down", "j", "tab":
		m.introPick = (m.introPick + 1) % n
	case "enter", " ":
		return m.RunCommand(m.introActions()[m.introPick].cmd)
	case "?":
		m.Overlay, m.scroll = overlayHelp, 0
	case "/":
		m.InputMode, m.pick = '/', 0
		m.input.SetValue("")
		m.input.Focus()
	}
	return m, nil
}

// leaveIntro starts the dashboard: load the latest scan (scanning only if
// there is none), or rescan first.
func (m *TuiModel) leaveIntro(rescan bool) tea.Cmd {
	m.Intro = false
	return m.StartLoad(rescan)
}

// goHome returns from the scan view to the welcome screen, with its last-scan
// line brought up to date. Esc does this from any tab.
func (m TuiModel) goHome() (tea.Model, tea.Cmd) {
	m.Intro, m.Overlay, m.Detail, m.scroll, m.InputMode = true, OverlayNone, false, 0, 0
	m.IntroStatus = loadIntroStatus(m.Deps.Home)
	return m, nil
}

func (m TuiModel) introFooter() string {
	keys := [][2]string{{"enter", "run"}, {"↑↓", "choose"}, {"/", "commands"}, {"q", "quit"}}
	var parts []string
	for _, k := range keys {
		parts = append(parts, m.t.accent.Render(k[0])+" "+m.t.muted.Render(k[1]))
	}
	return " " + strings.Join(parts, m.t.faint.Render(" • "))
}
