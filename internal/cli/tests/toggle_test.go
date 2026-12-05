package tests

import (
	"io"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/cli"
	"github.com/sagnik26/macdoc/internal/config"
)

// MCP cleanup (ADR 0025) is turned on only by a person at a real terminal who
// answers y; turning it off asks nothing.
func TestMCPWriteNeedsATerminal(t *testing.T) {
	home := cliFixture(t)
	on := func() bool {
		c, err := config.Load(home)
		if err != nil {
			t.Fatal(err)
		}
		return c.MCPWrite
	}

	// Piped input is refused, even with a "y" in it.
	if _, err := runWithInput(t, "y\n", "config", "mcp-write", "on"); err == nil || on() {
		t.Fatalf("turned on without a terminal: %v", err)
	}

	tty := cli.RealTTY
	cli.RealTTY = func(io.Reader, io.Writer) bool { return true }
	t.Cleanup(func() { cli.RealTTY = tty })

	out, err := runWithInput(t, "n\n", "config", "mcp-write", "on")
	if err != nil || on() || !strings.Contains(out, "Turn on MCP cleanup?") || !strings.Contains(out, "stays off") {
		t.Fatalf("answer n: %v, on %v\n%s", err, on(), out)
	}
	out, err = runWithInput(t, "y\n", "config", "mcp-write", "on")
	if err != nil || !on() {
		t.Fatalf("answer y: %v, on %v\n%s", err, on(), out)
	}
	out, _ = run(t, "config", "mcp-write")
	mustContain(t, out, cli.MCPCleanupState(true))

	cli.RealTTY = tty
	if _, err := run(t, "config", "mcp-write", "off"); err != nil || on() {
		t.Fatalf("off: %v, on %v", err, on())
	}
	if _, err := run(t, "config", "mcp-write", "maybe"); err == nil {
		t.Error("mcp-write accepted a value other than on or off")
	}
}

// The dashboard's MCP page: space asks before turning MCP cleanup on, n keeps
// it off, y turns it on, and space turns it off again with no question.
func TestTUIMCPPage(t *testing.T) {
	home := t.TempDir()
	m, _ := newIntroTUI(t, 110, 45, cli.IntroStatus{})
	m.Deps.Home, m.Deps.Binary = home, "/opt/homebrew/bin/macdoc"
	next, _ := m.RunCommand("/mcp")
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "COMMAND", "claude mcp add macdoc -- macdoc mcp", "MCP CLEANUP", "[ ○ Off ]",
		"TOOLS", "9 of 10 on", "clean_opportunities")

	isOn := func() bool {
		c, err := config.Load(home)
		if err != nil {
			t.Fatal(err)
		}
		return c.MCPWrite
	}
	m = step(t, m, keys("space")...)
	mustContain(t, m.Screen(), "Turn on MCP cleanup?", "Turn on? [y/N]")
	m = step(t, m, keys("n")...)
	if isOn() || strings.Contains(m.Screen(), "Turn on? [y/N]") {
		t.Fatal("n turned MCP cleanup on")
	}
	m = step(t, m, keys("space", "y")...)
	if !isOn() {
		t.Fatal("y didn't turn MCP cleanup on")
	}
	mustContain(t, m.Screen(), "[ ● On  ]", "10 of 10 on")
	m = step(t, m, keys("space")...)
	if isOn() || strings.Contains(m.Screen(), "Turn on? [y/N]") {
		t.Fatal("space didn't turn MCP cleanup off at once")
	}
}
