package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/recipes"
)

// ExitError is a command failure with its own process exit code. Execute
// prints its message and exits with Code.
type ExitError struct {
	Code int
	Msg  string
}

// Error returns the message.
func (e *ExitError) Error() string { return e.Msg }

// NewAnswerer builds the model behind `macdoc ask`. It is a variable so tests
// use a fake instead of the real on-device model.
var NewAnswerer = func() ask.Answerer { return ask.NewHelper(Runner) }

// newAskCmd builds `macdoc ask "<question>"`: why the Mac is full, in plain
// English, from the latest scan, by an on-device model. Read-only advice: it
// never plans, cleans, moves or deletes (ADR 0003, ADR 0018).
func newAskCmd(g *GlobalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   `ask "<question>"`,
		Short: "Ask in plain English why your Mac is full (on-device model, read-only)",
		Long: `macdoc ask answers a question about your disk in plain English, for example:

  macdoc ask "why is my Mac full"

It reads the latest scan (it never starts one) and gives the facts to Apple's
on-device language model through the macdoc-ask helper. Nothing leaves your
Mac. The answer can only point at suggestions macdoc itself found, by their
IDs (O-xxxxxx); any other ID the model names is dropped. ask never cleans
anything: to act on a suggestion, run macdoc reclaim at a Terminal.

It needs macOS 26 or later with Apple Intelligence turned on. When the model
can't be used, ask says why and exits with code 3 (with --json it prints
"available": false first).`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error { return runAsk(cmd, g, args[0]) },
	}
}

func runAsk(cmd *cobra.Command, g *GlobalFlags, question string) error {
	q, err := ask.CleanQuestion(question)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	home, err := UserHome()
	if err != nil {
		return err
	}
	cat, err := LoadCatalog()
	if err != nil {
		return err
	}
	res, warnings, err := answerQuestion(ctx, NewAnswerer(), home, cat, q)
	if err != nil {
		var u *ask.UnavailableError
		if errors.As(err, &u) {
			return unavailable(cmd, g, q, u.Reason)
		}
		return err
	}
	if g.json {
		return writeJSONWarn(cmd.OutOrStdout(), "ask", res, warnings)
	}
	return RenderAsk(cmd.OutOrStdout(), res, g.quiet)
}

// answerQuestion reads the latest scan and asks a about q. It is the part
// `macdoc ask` and the dashboard's /ask share. It is read-only. An
// *ask.UnavailableError means the model can't be used.
func answerQuestion(ctx context.Context, a ask.Answerer, home string, cat *recipes.Catalog, q string) (ask.Result, []string, error) {
	if err := a.Available(ctx); err != nil {
		return ask.Result{}, nil, err
	}
	opp, err := engine.Opportunities(ctx, engine.OpportunityOptions{Home: home, Runner: Runner, Catalog: cat})
	if err != nil {
		return ask.Result{}, nil, err
	}
	opp = forReclaim(opp) // the same list `macdoc reclaim` shows: installed apps are left to retire
	health := engine.Doctor(ctx, Runner)
	backend := ask.EngineBackend{Home: home, Runner: Runner, Catalog: cat, Now: time.Now(), Ops: opp.Opportunities}
	res, err := ask.Run(ctx, a, q, ask.Source{Opportunities: opp.Opportunities, Disk: health.Report.Disk, ScanAge: opp.ScanAge, Tools: ask.Tools(backend)})
	return res, opp.Warnings, err
}

// unavailable reports that the model can't be used and returns the error
// that sets the exit code.
func unavailable(cmd *cobra.Command, g *GlobalFlags, q, reason string) error {
	if g.json {
		res := ask.Result{Question: q, Reason: reason, Suggestions: []ask.Suggestion{}}
		if err := writeJSON(cmd.OutOrStdout(), "ask", res); err != nil {
			return err
		}
	}
	return &ExitError{Code: ask.ExitUnavailable, Msg: "macdoc ask can't use the on-device model: " + reason}
}

// RenderAsk writes an answer in the human format.
func RenderAsk(w io.Writer, res ask.Result, quiet bool) error {
	res = display(res) // the model's words and disk-sourced titles, cleaned for the terminal
	t := themeFor(w)
	var b strings.Builder
	b.WriteString(t.Wrap(res.Answer, 0) + "\n")
	if len(res.Suggestions) > 0 && !quiet {
		fmt.Fprintf(&b, "\n%s\n", t.Title.Render("Suggestions it points to"))
		for _, s := range res.Suggestions {
			fmt.Fprintf(&b, "  %s  %-10s  %s  %s\n", t.ID.Render(s.ID), sizeShort(s.Bytes), s.Title, t.muted.Render(string(s.Risk)))
		}
	}
	if !quiet {
		fmt.Fprintf(&b, "\n%s\n", t.muted.Render(footerAsk(res)))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// footerAsk is the closing line: what to do next, and that nothing changed.
func footerAsk(res ask.Result) string {
	s := "From the scan " + res.ScanAge + ", answered on this Mac."
	if len(res.ToolsUsed) > 0 {
		s += " Looked up: " + strings.Join(res.ToolsUsed, ", ") + "."
	}
	s += " Nothing has been changed."
	if len(res.Suggestions) > 0 {
		s += " To clean, run macdoc reclaim at a Terminal."
	}
	if res.DroppedIDs > 0 {
		s += fmt.Sprintf(" %d ID(s) the model named were not macdoc suggestions and were removed.", res.DroppedIDs)
	}
	return s
}

// sizeShort is a size for a list: unknown is a dash, never 0.
func sizeShort(v model.Bytes) string {
	if v.Source == model.SourceUnknown {
		return "unknown"
	}
	return engine.DecimalBytes(v.Value)
}
