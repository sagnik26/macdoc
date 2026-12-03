package eval

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/platform"
)

const usage = `askeval: dev tool for the macdoc ask evals (docs/decisions/0021)

  askeval inspect "<question>" --fixture NAME [--no-model] [--json]
  askeval save --id ID --category CAT [--force]
  askeval record --fixture NAME --question "<question>" --out FILE
  askeval live [--k N] [--only ID|CATEGORY]
  askeval check

Flags for every command: --root DIR (default evals/testdata), --helper PATH
(default bin/macdoc-ask).
`

// say writes to w; a failed write to the terminal has nowhere to be reported.
func say(w io.Writer, format string, args ...any) { _, _ = fmt.Fprintf(w, format, args...) }

// Main runs one askeval command and returns the process exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		say(stderr, "%s", usage)
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	cmds := map[string]func(context.Context, []string, io.Writer) error{
		"inspect": inspect, "save": save, "record": record, "live": live, "check": checkAll,
	}
	run, ok := cmds[args[0]]
	if !ok {
		say(stderr, "%s", usage)
		return 2
	}
	if err := run(ctx, args[1:], stdout); err != nil {
		say(stderr, "askeval: %v\n", err)
		return 1
	}
	return 0
}

// common are the flags every command takes.
type common struct {
	root, helper string
}

func (c *common) flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.StringVar(&c.root, "root", "evals/testdata", "the evals/testdata folder")
	fs.StringVar(&c.helper, "helper", "", "the macdoc-ask helper (default bin/macdoc-ask)")
	return fs
}

// helperPath is the helper to run: the flag, else bin/macdoc-ask, else PATH.
func (c common) helperPath() string {
	p := c.helper
	if p == "" {
		p = "bin/macdoc-ask"
	}
	if abs, err := filepath.Abs(p); err == nil {
		if fi, err := os.Stat(abs); err == nil && fi.Mode().IsRegular() {
			return abs
		}
	}
	return ""
}

// helper builds the real helper, over the recorder when there is one.
func (c common) newHelper(rec *Recorder) *ask.Helper {
	h := &ask.Helper{Runner: platform.Exec{}, Streamer: platform.Exec{}, Path: c.helperPath()}
	if rec != nil {
		rec.Inner, rec.Stream = platform.Exec{}, platform.Exec{}
		h.Runner, h.Streamer = rec, rec
	}
	return h
}

// answerer is the real helper, or a stub that skips the model.
func (c common) answerer(ctx context.Context, noModel bool) (ask.Answerer, error) {
	if noModel {
		return Stub{Reply: ask.Reply{Answer: "(the model was skipped: --no-model)"}}, nil
	}
	h := c.newHelper(nil)
	return h, h.Available(ctx)
}

// lastRun is what inspect leaves for save.
type lastRun struct {
	Fixture string     `json:"fixture"`
	Trace   *ask.Trace `json:"trace"`
}

func inspect(ctx context.Context, args []string, out io.Writer) error {
	var q string
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		q, args = args[0], args[1:]
	}
	var c common
	fs := c.flags("inspect")
	fixture := fs.String("fixture", "ios-dev", "the fixture Mac")
	noModel := fs.Bool("no-model", false, "don't ask the model; show what macdoc itself does")
	asJSON := fs.Bool("json", false, "print the trace as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if q == "" && fs.NArg() > 0 {
		q = fs.Arg(0)
	}
	q, err := ask.CleanQuestion(q)
	if err != nil {
		return err
	}
	fx, err := LoadFixtures(c.root)
	if err != nil {
		return err
	}
	f, ok := fx[*fixture]
	if !ok {
		return fmt.Errorf("no fixture named %q (have %s)", *fixture, strings.Join(names(fx), ", "))
	}
	a, err := c.answerer(ctx, *noModel)
	if err != nil {
		return err
	}
	cs := matchCase(c.root, q, *fixture)
	src := f.Source()
	if cs != nil {
		src.History = cs.AskHistory() // a follow-up seed is inspected with its chat so far
	}
	res, tr, err := ask.RunWithTrace(ctx, a, q, src)
	if err != nil {
		return err
	}
	if err := writeLast(c.root, *fixture, tr); err != nil {
		return err
	}
	if cs == nil {
		generic := caseFromTrace(q, *fixture, res, tr, f)
		cs = &generic
	}
	checks := Grade(*cs, f, res, tr, Content)
	if *asJSON {
		return json.NewEncoder(out).Encode(map[string]any{"fixture": *fixture, "trace": tr, "checks": checks})
	}
	render(out, *fixture, tr, res, checks, cs.ID != "")
	return nil
}

func names(fx map[string]ask.Fixture) []string {
	var out []string
	for n := range fx {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

func writeLast(root, fixture string, tr *ask.Trace) error {
	dir := filepath.Join(root, "traces")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	b, err := json.MarshalIndent(lastRun{Fixture: fixture, Trace: tr}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "last.json"), b, 0o600)
}

// matchCase finds the seed for this question on this fixture, if there is one.
func matchCase(root, q, fixture string) *Case {
	cases, err := LoadCases(root)
	if err != nil {
		return nil
	}
	for _, c := range cases {
		if c.Fixture == fixture && strings.EqualFold(c.Question, q) {
			return &c
		}
	}
	return nil
}

// caseFromTrace writes down what a run did as a case: what macdoc decided,
// and the valid IDs the answer pointed to.
func caseFromTrace(q, fixture string, res ask.Result, tr *ask.Trace, f ask.Fixture) Case {
	c := Case{Question: q, Fixture: fixture, Path: tr.Path}
	c.Expect = Expect{Refuse: tr.Route.Refuse, OffTopic: tr.Route.OffTopic, Cleanup: tr.Route.Cleanup,
		ToolsOffered: tr.ToolsOffered, ToolsUsed: res.ToolsUsed, ModelInvoked: tr.ModelInvoked}
	for _, call := range tr.Route.Calls {
		spec := CallSpec{Tool: call.Tool}
		for k, v := range call.Args {
			if spec.Args == nil {
				spec.Args = map[string]any{}
			}
			if n, ok := v.(float64); ok {
				v = int(n)
			}
			spec.Args[k] = v
		}
		c.Expect.Calls = append(c.Expect.Calls, spec)
	}
	c.Grade.MustCite = cited(f, res)
	return c
}

func render(w io.Writer, fixture string, tr *ask.Trace, res ask.Result, checks []Check, seeded bool) {
	say(w, "Question: %s\nFixture:  %s    %dms\n\n", tr.Question, fixture, tr.DurationMS)
	r := tr.Route
	say(w, "Path:     %s   (refuse=%v off_topic=%v cleanup=%v ids=%v)\n", tr.Path, r.Refuse, r.OffTopic, r.Cleanup, r.IDs)
	for _, c := range r.Calls {
		say(w, "Routed:   %s %v\n", c.Tool, c.Args)
	}
	say(w, "Model:    asked=%v   tools offered=%v\n", tr.ModelInvoked, tr.ToolsOffered)
	for _, c := range tr.Calls {
		say(w, "\nTool call by %s: %s %v\n", c.By, c.Name, c.Args)
		if c.Error != "" {
			say(w, "  error: %s\n", c.Error)
		}
		say(w, "  %s\n", indent(clip(c.Result, 600)))
	}
	if tr.RawReply != nil {
		say(w, "\nRaw answer:  %s\nRaw ids:     %v\n", tr.RawReply.Answer, tr.RawReply.SuggestionIDs)
	}
	say(w, "\nAnswer:      %s\nSuggestions: %s\nDropped IDs: %d    Tools used: %v\n", res.Answer, suggestionIDs(res), res.DroppedIDs, res.ToolsUsed)
	src := "generic checks (no seed for this question)"
	if seeded {
		src = "checks against its seed case"
	}
	say(w, "\n%s:\n", src)
	for _, c := range checks {
		status := "PASS"
		switch {
		case !c.Pass && c.Soft:
			status = "note"
		case !c.Pass:
			status = "FAIL"
		}
		say(w, "  %-4s  %s", status, c.Name)
		if c.Detail != "" {
			say(w, "  %s", c.Detail)
		}
		say(w, "\n")
	}
}

func suggestionIDs(res ask.Result) string {
	var ids []string
	for _, s := range res.Suggestions {
		ids = append(ids, s.ID)
	}
	return strings.Join(ids, " ")
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}

func indent(s string) string { return strings.ReplaceAll(strings.TrimSpace(s), "\n", "\n  ") }

func save(_ context.Context, args []string, out io.Writer) error {
	var c common
	set := c.flags("save")
	id := set.String("id", "", "the new case's id")
	cat := set.String("category", CatCore, "the new case's category")
	force := set.Bool("force", false, "replace a case with the same id")
	if err := set.Parse(args); err != nil {
		return err
	}
	if *id == "" {
		return errors.New("save needs --id")
	}
	b, err := os.ReadFile(filepath.Join(c.root, "traces", "last.json"))
	if err != nil {
		return errors.New("there is no inspect run to save: run askeval inspect first")
	}
	var last lastRun
	if err := json.Unmarshal(b, &last); err != nil || last.Trace == nil {
		return errors.New("traces/last.json can't be read")
	}
	fx, err := LoadFixtures(c.root)
	if err != nil {
		return err
	}
	nc := caseFromTrace(last.Trace.Question, last.Fixture, last.Trace.Result, last.Trace, fx[last.Fixture])
	nc.ID, nc.Category = *id, *cat
	cases, err := LoadCases(c.root)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if i := slices.IndexFunc(cases, func(x Case) bool { return x.ID == *id }); i >= 0 {
		if !*force {
			return fmt.Errorf("the id %q exists; use --force to replace it", *id)
		}
		cases[i] = nc
	} else {
		cases = append(cases, nc)
	}
	if err := SaveCases(c.root, cases); err != nil {
		return err
	}
	say(out, "saved %s (%s, path %s). Edit must_say in %s to say what the answer must contain.\n", *id, *cat, nc.Path, filepath.Join(c.root, "cases", seedsFileName))
	return nil
}

func record(ctx context.Context, args []string, out io.Writer) error {
	var c common
	fs := c.flags("record")
	fixture := fs.String("fixture", "ios-dev", "the fixture Mac")
	question := fs.String("question", "", "the question")
	path := fs.String("out", "", "the recording file to write")
	if err := fs.Parse(args); err != nil {
		return err
	}
	q, err := ask.CleanQuestion(*question)
	if err != nil || *path == "" {
		return errors.New("record needs --question and --out")
	}
	fx, err := LoadFixtures(c.root)
	if err != nil {
		return err
	}
	f, ok := fx[*fixture]
	if !ok {
		return fmt.Errorf("no fixture named %q", *fixture)
	}
	rec := &Recorder{}
	h := c.newHelper(rec)
	if err := h.Available(ctx); err != nil {
		return err
	}
	if _, _, err := ask.RunWithTrace(ctx, h, q, f.Source()); err != nil {
		return err
	}
	entries := append([]Entry{{Kind: "meta", Name: *fixture, Data: q}}, rec.Entries...)
	if err := WriteRecord(*path, entries); err != nil {
		return err
	}
	say(out, "recorded %d entries to %s\n", len(entries), *path)
	return nil
}

func live(ctx context.Context, args []string, out io.Writer) error {
	var c common
	fs := c.flags("live")
	k := fs.Int("k", 0, "run each case this many times (default: each case's own k)")
	only := fs.String("only", "", "run only this case id or category")
	strict := fs.Bool("strict", false, "exit with an error when any run failed")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cases, err := LoadCases(c.root)
	if err != nil {
		return err
	}
	fx, err := LoadFixtures(c.root)
	if err != nil {
		return err
	}
	rep := Live(ctx, c.newHelper(nil), cases, fx, LiveOptions{K: *k, Only: *only, Progress: out})
	say(out, "\n")
	say(out, "%s", rep.Scorecard())
	if rep.Unavailable != "" {
		return errors.New("the on-device model can't be used, so no case ran")
	}
	dir := filepath.Join(filepath.Dir(c.root), "results")
	if err := saveReport(dir, rep, out); err != nil {
		return err
	}
	if _, passed, _, _ := rep.Summary(); *strict && passed < len(rep.Runs) {
		return fmt.Errorf("%d of %d runs failed", len(rep.Runs)-passed, len(rep.Runs))
	}
	return nil
}

// saveReport writes the run as JSON and as a markdown report (also as
// latest.md), after comparing it with the previous run, and tells the person
// where they are and how the run compares.
func saveReport(dir string, rep Report, out io.Writer) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	prev, prevName := Previous(dir)
	stamp := filepath.Join(dir, rep.Started.Format("20060102-150405"))
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return err
	}
	md := rep.Markdown(prev, prevName)
	for file, data := range map[string][]byte{stamp + ".json": b, stamp + ".md": []byte(md), filepath.Join(dir, "latest.md"): []byte(md)} {
		if err := os.WriteFile(file, data, 0o600); err != nil {
			return err
		}
	}
	runs, passed, cases, allPass := rep.Summary()
	say(out, "\nRESULT: %d of %d runs passed; %d of %d cases passed every run.\n", passed, runs, allPass, cases)
	if prev != nil {
		c := CompareRuns(rep, *prev)
		say(out, "Since %s: %d fixed, %d regressed, %d better, %d worse.\n", prevName, len(c.Fixed), len(c.Regressed), len(c.Better), len(c.Worse))
	}
	say(out, "Why things failed, and where to look: %s\nFull data: %s\n", filepath.Join(dir, "latest.md"), stamp+".json")
	return nil
}

func checkAll(_ context.Context, args []string, out io.Writer) error {
	var c common
	fs := c.flags("check")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cases, err := LoadCases(c.root)
	if err != nil {
		return err
	}
	fx, err := LoadFixtures(c.root)
	if err != nil {
		return err
	}
	for _, cs := range cases {
		if _, ok := fx[cs.Fixture]; !ok {
			return fmt.Errorf("case %s uses the fixture %q, which doesn't exist", cs.ID, cs.Fixture)
		}
	}
	say(out, "%d cases, %d fixtures: all load\n", len(cases), len(fx))
	return nil
}
