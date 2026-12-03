// Package cli implements the macdoc command-line interface. Commands only call
// the engine and render results; they hold no business logic.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/textsafe"
)

// version is set at build time via -ldflags.
var version = "dev"

// GlobalFlags are the flags every command accepts.
type GlobalFlags struct {
	json  bool
	quiet bool
}

// NewRootCmd builds the command tree.
func NewRootCmd() *cobra.Command {
	g := &GlobalFlags{}
	root := &cobra.Command{
		Use:           "macdoc",
		Short:         "Explain why your developer Mac is full and slow, and safely get space back",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.PersistentFlags().BoolVar(&g.json, "json", false, "output JSON")
	root.PersistentFlags().BoolVarP(&g.quiet, "quiet", "q", false, "minimal output")

	root.AddGroup(&cobra.Group{ID: "main", Title: "Commands:"}, &cobra.Group{ID: "more", Title: "More:"})
	root.SetHelpCommandGroupID("more")
	root.SetCompletionCommandGroupID("more")
	for _, c := range []*cobra.Command{newReclaimCmd(g), newRetireCmd(g), newExploreCmd(g), newVitalsCmd(g), newScanCmd(g)} {
		c.GroupID = "main"
		root.AddCommand(c)
	}
	for _, c := range []*cobra.Command{newQuarantineCmd(g), newLogCmd(g), newConfigCmd(g), newMCPCmd(), newScheduleCmd(g), newAskCmd(g), newVersionCmd(g)} {
		c.GroupID = "more"
		root.AddCommand(c)
	}
	// Bare `macdoc` opens the dashboard in an interactive terminal and is
	// the overview summary everywhere else (pipes, --json, --quiet, TERM=dumb).
	root.Args = cobra.NoArgs
	root.RunE = func(cmd *cobra.Command, args []string) error {
		if g.json || g.quiet || !interactive(cmd) {
			return runOverview(cmd, g, overviewMode{})
		}
		home, err := UserHome()
		if err != nil {
			return err
		}
		cat, err := LoadCatalog()
		if err != nil {
			return err
		}
		return runTUI(home, cat)
	}
	return root
}

// interactive reports whether stdin and stdout are a capable terminal.
func interactive(cmd *cobra.Command) bool {
	return IsTerminal(cmd.InOrStdin()) && IsTerminal(cmd.OutOrStdout()) && os.Getenv("TERM") != "dumb"
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "macdoc:", textsafe.Terminal(err.Error()))
		var ee *ExitError
		if errors.As(err, &ee) {
			return ee.Code
		}
		return 1
	}
	return 0
}

func newVersionCmd(g *GlobalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the macdoc version",
		RunE: func(cmd *cobra.Command, _ []string) error {
			if g.json {
				return writeJSON(cmd.OutOrStdout(), "version", map[string]string{"version": version})
			}
			_, err := fmt.Fprintln(cmd.OutOrStdout(), "macdoc", version)
			return err
		},
	}
}

func writeJSON(w io.Writer, command string, data any) error {
	return writeJSONWarn(w, command, data, nil)
}

// writeJSONWarn is writeJSON with the envelope's top-level warnings filled.
func writeJSONWarn(w io.Writer, command string, data any, warnings []string) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(model.Envelope{
		SchemaVersion: model.SchemaVersion,
		Command:       command,
		GeneratedAt:   time.Now().UTC(),
		Data:          data,
		Warnings:      warnings,
	})
}
