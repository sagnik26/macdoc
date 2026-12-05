package cli

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/sagnik26/macdoc/internal/config"
)

// This file is the MCP cleanup setting (ADR 0025): macdoc config mcp-write.
// Only a person at a real terminal turns it on; turning it off asks nothing.
// The dashboard's MCP page uses the same texts.

// mcpCleanupAsk is the box shown before MCP cleanup is turned on.
var mcpCleanupAsk = []string{
	"Turn on MCP cleanup?",
	"",
	"Claude can:    Clean SAFE and CAUTION items. You approve each",
	"               cleanup in a dialog.",
	"Claude cannot: Clean RISKY items, apps, system locations,",
	"               .DS_Store files or ADVISE items. Accept a path.",
	"",
	"Warning: You cannot undo commands such as brew cleanup.",
}

// MCPCleanupState is the one-line state of MCP cleanup.
func MCPCleanupState(on bool) string {
	if on {
		return "MCP cleanup: on. Claude can clean after you approve."
	}
	return "MCP cleanup: off. Claude can only read."
}

// SetMCPWrite turns MCP cleanup on or off in the settings file.
func SetMCPWrite(home string, on bool) error {
	c, err := config.Load(home)
	if err != nil {
		return err
	}
	c.MCPWrite = on
	return config.Save(home, c)
}

func newMCPWriteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp-write [on|off]",
		Short: "Show, or turn on or off, MCP cleanup (Claude cleans SAFE and CAUTION items after you approve)",
		Long: `macdoc config mcp-write shows if MCP cleanup is on.

  macdoc config mcp-write on    let Claude clean SAFE and CAUTION items over MCP
  macdoc config mcp-write off   Claude can only read

When MCP cleanup is on, macdoc shows a dialog in the Claude app before each
cleanup, and you approve or cancel. Claude cannot clean RISKY items, apps,
system locations, .DS_Store files or ADVISE items. To turn it on, you must be
at a terminal.`,
		Args:      cobra.MaximumNArgs(1),
		ValidArgs: []string{"on", "off"},
		RunE:      runMCPWrite,
	}
}

func runMCPWrite(cmd *cobra.Command, args []string) error {
	home, err := UserHome()
	if err != nil {
		return err
	}
	c, err := config.Load(home)
	if err != nil {
		return err
	}
	out := cmd.OutOrStdout()
	if len(args) == 0 {
		_, err = fmt.Fprintln(out, MCPCleanupState(c.MCPWrite))
		return err
	}
	switch strings.ToLower(args[0]) {
	case "off":
		if err := SetMCPWrite(home, false); err != nil {
			return err
		}
		_, err = fmt.Fprintln(out, MCPCleanupState(false))
		return err
	case "on":
		return turnOnMCPWrite(cmd, home)
	default:
		return fmt.Errorf("%q: use on or off", args[0])
	}
}

// turnOnMCPWrite asks y/N at a real terminal, then turns MCP cleanup on.
func turnOnMCPWrite(cmd *cobra.Command, home string) error {
	in, out := cmd.InOrStdin(), cmd.OutOrStdout()
	if !RealTTY(in, out) {
		return errors.New("to turn on MCP cleanup, you must be at a terminal; piped or redirected input isn't accepted")
	}
	t := themeFor(out)
	for _, l := range mcpCleanupAsk {
		_, _ = fmt.Fprintln(out, " "+t.text.Render(l))
	}
	_, _ = fmt.Fprint(out, "\n Turn on? [y/N] ")
	ans, err := readLine(bufio.NewReader(in))
	if err != nil {
		return errors.New("no answer; MCP cleanup stays off")
	}
	if a := strings.ToLower(ans); a != "y" && a != "yes" {
		_, err = fmt.Fprintln(out, " MCP cleanup stays off.")
		return err
	}
	if err := SetMCPWrite(home, true); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, " "+t.done(MCPCleanupState(true)))
	return err
}
