package eval

import (
	"context"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
)

// Stub is an Answerer that never calls a model. It returns Reply as it is,
// so a test (or an inspect run with no model) can see what macdoc itself does.
type Stub struct {
	Reply ask.Reply
	Err   error
}

// Available reports nil: the stub is always ready.
func (Stub) Available(context.Context) error { return nil }

// Answer returns the scripted reply.
func (s Stub) Answer(context.Context, ask.Request) (ask.Reply, error) { return s.Reply, s.Err }

// Chat returns the scripted reply's text, for small talk.
func (s Stub) Chat(context.Context, string) (string, error) { return s.Reply.Answer, s.Err }

// LiveOptions tune a live run.
type LiveOptions struct {
	// K overrides how many times each case runs (0: each case's own k).
	K int
	// Only runs the case with this id, or every case of this category.
	Only string
	// Progress, when set, gets one line per run.
	Progress io.Writer
}

// Run is one graded run of a case.
type Run struct {
	Case       string   `json:"case"`
	Category   string   `json:"category"`
	Question   string   `json:"question,omitempty"`
	Fixture    string   `json:"fixture,omitempty"`
	N          int      `json:"n"`
	Pass       bool     `json:"pass"`
	Failed     []string `json:"failed,omitempty"`
	Checks     []Check  `json:"checks,omitempty"`
	Answer     string   `json:"answer,omitempty"`
	Path       string   `json:"path"`
	ToolsUsed  []string `json:"tools_used"`
	ModelCalls int      `json:"model_calls"`
	Invoked    bool     `json:"model_invoked"`
	DurationMS int64    `json:"duration_ms"`
	Err        string   `json:"err,omitempty"`
}

// Report is the outcome of a live run.
type Report struct {
	Started     time.Time         `json:"started"`
	Unavailable string            `json:"unavailable,omitempty"` // why no case ran
	Limits      map[string]string `json:"known_limitations,omitempty"`
	Runs        []Run             `json:"runs"`
}

// Live runs the cases against the real model, each k times, and grades every
// run with the content checks. It never fails the process: the report says
// what held (docs/decisions/0021).
func Live(ctx context.Context, a ask.Answerer, cases []Case, fx map[string]ask.Fixture, opt LiveOptions) Report {
	rep := Report{Started: time.Now(), Limits: map[string]string{}}
	if err := a.Available(ctx); err != nil {
		rep.Unavailable = err.Error()
		return rep
	}
	for _, c := range cases {
		if c.Path == PathNoHelper || (opt.Only != "" && opt.Only != c.ID && opt.Only != c.Category) {
			continue
		}
		if c.KnownLimitation != "" {
			rep.Limits[c.ID] = c.KnownLimitation
		}
		k := c.K()
		if opt.K > 0 {
			k = opt.K
		}
		for n := 1; n <= k; n++ {
			r := liveRun(ctx, a, c, fx[c.Fixture], n)
			rep.Runs = append(rep.Runs, r)
			if opt.Progress != nil {
				status := "pass"
				if !r.Pass {
					status = "FAIL " + strings.Join(r.Failed, ",")
				}
				_, _ = fmt.Fprintf(opt.Progress, "%-24s run %d/%d  %-11s %5dms  %s\n", c.ID, n, k, r.Path, r.DurationMS, status)
			}
		}
	}
	return rep
}

func liveRun(ctx context.Context, a ask.Answerer, c Case, f ask.Fixture, n int) Run {
	r := Run{Case: c.ID, Category: c.Category, Question: c.Question, Fixture: c.Fixture, N: n}
	src := f.Source()
	src.History = c.AskHistory()
	res, tr, err := ask.RunWithTrace(ctx, a, c.Question, src)
	r.Path, r.Invoked, r.DurationMS = tr.Path, tr.ModelInvoked, tr.DurationMS
	if err != nil {
		r.Err, r.Failed = err.Error(), []string{"error"}
		return r
	}
	r.Answer, r.ToolsUsed = res.Answer, res.ToolsUsed
	for _, call := range tr.Calls {
		if call.By == "model" {
			r.ModelCalls++
		}
	}
	r.Checks = Grade(c, f, res, tr, Content)
	r.Pass, r.Failed = Passed(r.Checks), Failed(r.Checks)
	return r
}

// Scorecard prints the report: pass rates by category, latency, and the
// failing cases with the checks that failed.
func (r Report) Scorecard() string {
	var b strings.Builder
	if r.Unavailable != "" {
		return "The on-device model can't be used, so nothing ran: " + r.Unavailable + "\n"
	}
	cats := map[string][]Run{}
	for _, run := range r.Runs {
		cats[run.Category] = append(cats[run.Category], run)
	}
	fmt.Fprintf(&b, "%-12s %6s %6s %10s %8s %8s\n", "category", "cases", "runs", "run pass", "pass@k", "all-k")
	var all []Run
	for _, cat := range slices.Sorted(maps.Keys(cats)) {
		runs := cats[cat]
		all = append(all, runs...)
		cases, passAny, passAll := caseStats(runs)
		fmt.Fprintf(&b, "%-12s %6d %6d %9.0f%% %5d/%-2d %5d/%-2d\n", cat, cases, len(runs), 100*rate(runs), passAny, cases, passAll, cases)
	}
	cases, passAny, passAll := caseStats(all)
	fmt.Fprintf(&b, "%-12s %6d %6d %9.0f%% %5d/%-2d %5d/%-2d\n", "all", cases, len(all), 100*rate(all), passAny, cases, passAll, cases)
	b.WriteString(latency(all))
	b.WriteString(failures(all, r.Limits))
	return b.String()
}

// caseStats counts the cases, those with a passing run (pass@k) and those
// where every run passed.
func caseStats(runs []Run) (cases, passAny, passAll int) {
	by := map[string][]Run{}
	for _, r := range runs {
		by[r.Case] = append(by[r.Case], r)
	}
	for _, rs := range by {
		cases++
		pass := 0
		for _, r := range rs {
			if r.Pass {
				pass++
			}
		}
		if pass > 0 {
			passAny++
		}
		if pass == len(rs) {
			passAll++
		}
	}
	return cases, passAny, passAll
}

func rate(runs []Run) float64 {
	if len(runs) == 0 {
		return 0
	}
	n := 0
	for _, r := range runs {
		if r.Pass {
			n++
		}
	}
	return float64(n) / float64(len(runs))
}

// latency reports the time the model took and how many tools it called.
func latency(runs []Run) string {
	var ms []int64
	calls := 0
	for _, r := range runs {
		if r.Invoked {
			ms = append(ms, r.DurationMS)
			calls += r.ModelCalls
		}
	}
	if len(ms) == 0 {
		return "\nThe model was not asked in any run.\n"
	}
	slices.Sort(ms)
	return fmt.Sprintf("\nModel runs: %d. Latency p50 %dms, p95 %dms. Tool calls by the model: %.2f per run.\n",
		len(ms), ms[len(ms)/2], ms[min(len(ms)-1, len(ms)*95/100)], float64(calls)/float64(len(ms)))
}

// failures lists each case that failed in some run, with its failing checks.
func failures(runs []Run, limits map[string]string) string {
	type tally struct {
		runs, failed int
		checks       map[string]int
		sample       string
	}
	by := map[string]*tally{}
	for _, r := range runs {
		t := by[r.Case]
		if t == nil {
			t = &tally{checks: map[string]int{}}
			by[r.Case] = t
		}
		t.runs++
		if r.Pass {
			continue
		}
		t.failed++
		for _, f := range r.Failed {
			t.checks[f]++
		}
		if t.sample == "" {
			t.sample = firstFailure(r)
		}
	}
	var b strings.Builder
	for _, id := range slices.Sorted(maps.Keys(by)) {
		t := by[id]
		if t.failed == 0 {
			continue
		}
		if b.Len() == 0 {
			b.WriteString("\nFailing cases:\n")
		}
		var names []string
		for _, n := range slices.Sorted(maps.Keys(t.checks)) {
			names = append(names, fmt.Sprintf("%s×%d", n, t.checks[n]))
		}
		fmt.Fprintf(&b, "  %s: %d/%d runs failed (%s)\n", id, t.failed, t.runs, strings.Join(names, ", "))
		if t.sample != "" {
			fmt.Fprintf(&b, "      e.g. %s\n", t.sample)
		}
		if l := limits[id]; l != "" {
			fmt.Fprintf(&b, "      known limitation: %s\n", l)
		}
	}
	if b.Len() == 0 {
		return "\nEvery run passed.\n"
	}
	return b.String()
}

func firstFailure(r Run) string {
	if r.Err != "" {
		return "error: " + r.Err
	}
	for _, c := range r.Checks {
		if !c.Pass && !c.Soft {
			return c.Name + ": " + c.Detail
		}
	}
	return ""
}
