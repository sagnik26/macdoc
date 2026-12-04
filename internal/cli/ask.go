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
	"github.com/sagnik26/macdoc/internal/scanner"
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
// never plans, cleans, moves or deletes (ADR 0003, ADR 0019).
func newAskCmd(g *GlobalFlags) *cobra.Command {
	return &cobra.Command{
		Use:   `ask "<question>"`,
		Short: "Ask in plain English why your Mac is full (on-device model, read-only)",
		Long: `macdoc ask answers a question about your disk in plain English, for example:

  macdoc ask "why is my Mac full"

It reads the latest scan, and scans again first when that scan is more than
12 hours old (progress goes to stderr). It gives the facts to Apple's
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
	errOut := cmd.ErrOrStderr()
	res, warnings, err := answerQuestion(ctx, NewAnswerer(), home, cat, q, nil, cliScanHooks(errOut, home))
	if IsTerminal(errOut) {
		_, _ = fmt.Fprint(errOut, "\r\033[K") // clear the scan's status line
	}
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
func answerQuestion(ctx context.Context, a ask.Answerer, home string, cat *recipes.Catalog, q string, hist ask.History, hooks scanHooks) (ask.Result, []string, error) {
	// Route first: small talk and fixed replies need none of macdoc's data, so
	// they skip the scan, the suggestions and the disk reading (ADR 0024).
	if res, ok := ask.Quick(ctx, a, q, hist, hooks.Step); ok {
		return res, nil, nil
	}
	if ask.Triage(q, hist) == ask.KindRefuse {
		return refuseFromStoredScan(ctx, a, home, cat, q, hist)
	}
	if err := a.Available(ctx); err != nil {
		return ask.Result{}, nil, err // no scan for a model that can't answer
	}
	now := AskNow()
	fresh, err := ensureRecentScan(ctx, home, now, hooks)
	if err != nil {
		return ask.Result{}, nil, err
	}
	scan, _, _ := engine.LastScanAge(home, now)
	const findLabel = "Finding cleanup suggestions"
	hooks.Step.Start("suggestions", findLabel)
	opp, err := engine.Opportunities(ctx, engine.OpportunityOptions{Home: home, Runner: Runner, Catalog: cat})
	if err != nil {
		hooks.Step.End("suggestions", findLabel, "failed", true)
		return ask.Result{}, nil, err
	}
	opp = forReclaim(opp) // the same list `macdoc reclaim` shows: installed apps are left to retire
	hooks.Step.End("suggestions", findLabel, fmt.Sprintf("%d found", len(opp.Opportunities)), false)
	const diskLabel = "Checking the disk"
	hooks.Step.Start("disk", diskLabel)
	health := engine.Doctor(ctx, Runner)
	hooks.Step.End("disk", diskLabel, "", false)
	backend := ask.EngineBackend{Home: home, Runner: Runner, Catalog: cat, Now: time.Now(), Ops: opp.Opportunities}
	res, err := ask.Run(ctx, a, q, ask.Source{Opportunities: opp.Opportunities, Disk: health.Report.Disk, ScanAge: opp.ScanAge, Tools: ask.Tools(backend), History: hist, ScanID: scan.ID, OnStep: hooks.Step})
	res.Rescanned, res.ScanWarning = fresh.Rescanned, fresh.Warning
	return res, opp.Warnings, err
}

// refuseFromStoredScan answers a request to clean or delete ("ok do it",
// "delete everything for me") with the fixed refusal and the safest
// suggestions of the stored scan. It needs no model and no fresh scan, so it
// is instant (ADR 0024); with no scan at all, the refusal lists nothing.
func refuseFromStoredScan(ctx context.Context, a ask.Answerer, home string, cat *recipes.Catalog, q string, hist ask.History) (ask.Result, []string, error) {
	var src ask.Source
	var warnings []string
	if opp, err := engine.Opportunities(ctx, engine.OpportunityOptions{Home: home, Runner: Runner, Catalog: cat}); err == nil {
		opp = forReclaim(opp)
		scan, _, _ := engine.LastScanAge(home, AskNow())
		src = ask.Source{Opportunities: opp.Opportunities, ScanAge: opp.ScanAge, ScanID: scan.ID}
		warnings = opp.Warnings
	}
	src.History = hist
	res, err := ask.Run(ctx, a, q, src)
	return res, warnings, err
}

// cliScanHooks tells the person, on stderr, that macdoc is scanning first, so
// stdout and --json stay clean.
func cliScanHooks(errOut io.Writer, home string) scanHooks {
	expected := ExpectedScanBytes(home)
	tty := IsTerminal(errOut)
	var scanStart time.Time
	return scanHooks{
		Step: cliSteps(errOut),
		Finished: func() {
			if tty {
				t := themeFor(errOut)
				_, _ = fmt.Fprintf(statusOut(errOut), "\r\033[K%s %s %s\n", t.Ok.Render("✓"), "Scanned your Mac", t.muted.Render(fmtDur(time.Since(scanStart))))
			}
		},
		Started: func(age string, _ context.CancelFunc) {
			scanStart = time.Now()
			if age == "" {
				_, _ = fmt.Fprintln(errOut, "There is no scan yet; scanning your Mac first…")
			} else {
				_, _ = fmt.Fprintf(errOut, "Your last scan was %s; scanning your Mac first…\n", age)
			}
			Background(scanner.SetBackgroundPriority, errOut)(engine.StepScan)
		},
		Progress: func(p scanner.Progress) {
			if IsTerminal(errOut) {
				_, _ = fmt.Fprintf(statusOut(errOut), "\r\033[K%s", ScanStatusLine(p, expected, p.CurrentDir))
			}
		},
	}
}

// cliSteps shows each step of an answer on stderr as it happens, at a
// terminal only: the running step on a status line, each finished one on a
// line of its own. Piped stderr and stdout stay as they were.
func cliSteps(errOut io.Writer) ask.StepFunc {
	if !IsTerminal(errOut) {
		return nil
	}
	t := themeFor(errOut)
	started := map[string]time.Time{}
	return func(s ask.Step) {
		w := statusOut(errOut)
		if !s.Done {
			started[s.Key] = time.Now()
			_, _ = fmt.Fprintf(w, "\r\033[K%s %s…", t.muted.Render("·"), display(s.Label))
			return
		}
		if s.Transient {
			_, _ = fmt.Fprint(w, "\r\033[K") // shown only while it ran: clear it
			return
		}
		mark := t.Ok.Render("✓")
		if s.Failed {
			mark = t.warn.Render("✗")
		}
		note := fmtDur(time.Since(started[s.Key]))
		if s.Note != "" {
			note = display(s.Note) + " · " + note
		}
		_, _ = fmt.Fprintf(w, "\r\033[K%s %s %s\n", mark, display(s.Label), t.muted.Render(note))
	}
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
	if res.ScanWarning != "" {
		b.WriteString(t.warn.Render(t.Wrap(res.ScanWarning, 0)) + "\n\n")
	}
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
	s := "Answered on this Mac." // small talk and fixed replies read no scan
	if res.ScanAge != "" {
		s = "From the scan " + res.ScanAge + ", answered on this Mac."
	}
	if len(res.ToolsUsed) > 0 {
		s += " Looked up: " + strings.Join(res.ToolsUsed, ", ") + "."
	}
	if res.Rescanned {
		s += " Scanned again first, because the last scan was over 12 hours old. Nothing else has been changed."
	} else {
		s += " Nothing has been changed."
	}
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
