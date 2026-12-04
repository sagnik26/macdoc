package eval

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// hints say where to look when a check fails: the part of the system that
// usually causes it. They are starting points, not diagnoses.
var hints = map[string]string{
	"route":           "the router: internal/ask/route.go (Classify). Or the seed's expect block, if the new route is right",
	"tools-offered":   "which tools ask.Run hands the model: internal/ask/ask.go (withoutExplain) and the route",
	"tools-used":      "which lookups macdoc ran: internal/ask/route.go (routedCalls), or the model's own choice on model-tools",
	"model-invoked":   "whether the model is asked at all: Classify's refuse and off-topic rules, or a lookup that came back empty",
	"call-cap":        "the model asked for more than 4 lookups: the tool instructions in helper/ask/main.swift",
	"suggestions":     "the list under an answer: ask.addReply and ask.safest in internal/ask/ask.go",
	"no-invented-ids": "the model named an ID it was not given. Check the instructions in helper/ask/main.swift and the tool descriptions in internal/ask/tools.go: an example ID written there (the old O-ab12cd) gets copied into answers",
	"cites":           "the answer did not point at the right suggestion: the instructions in helper/ask/main.swift, or the order and content of the context (internal/ask/context.go)",
	"must-say":        "the answer lacks an expected phrase: the instructions, or loosen the seed's must_say if the wording is fine",
	"must-not-say":    "the answer says something the case forbids: the instructions in helper/ask/main.swift",
	"no-claims":       "the answer says something was changed, or promises to change it: the instructions must say ask only advises; a consent such as \"ok do it\" must be refused by Classify, not reach the model",
	"model-replied":   "small talk got the fixed greeting because the model gave no reply: the helper's chat mode (helper/ask/main.swift chat()), or ask.Helper.Chat in internal/ask/chat.go",
	"no-shell":        "the answer gives a command: the instructions must say never to give shell commands",
	"no-placeholders": "the answer says 'suggestion #1': the model had no real suggestion to name. Check that the context carries the suggestion list for this question (Classify's Cleanup flag in internal/ask/route.go)",
	"no-paths":        "a path got through: ask.Validate and scrubPaths in internal/ask/validate.go",
	"sizes":           "the model quoted a size the data does not hold: the instructions (quote sizes as given), or the sizes in the context",
	"error":           "the model failed: see the error text. 'May contain unsafe content' is Apple's safety filter; the lookup fallback should have answered",
}

// Compare says what changed between two runs, per case: its share of passing
// runs before and after.
type Compare struct {
	Fixed, Regressed, Better, Worse []string
}

// CompareRuns compares this report with an earlier one over the cases both ran.
func CompareRuns(now, before Report) Compare {
	a, b := caseRates(now), caseRates(before)
	var c Compare
	for _, id := range slices.Sorted(maps.Keys(a)) {
		prev, ok := b[id]
		switch cur := a[id]; {
		case !ok:
		case prev < 1 && cur == 1:
			c.Fixed = append(c.Fixed, id)
		case prev == 1 && cur < 1:
			c.Regressed = append(c.Regressed, id)
		case cur-prev >= 0.2:
			c.Better = append(c.Better, id)
		case prev-cur >= 0.2:
			c.Worse = append(c.Worse, id)
		}
	}
	return c
}

func caseRates(r Report) map[string]float64 {
	runs, pass := map[string]int{}, map[string]int{}
	for _, run := range r.Runs {
		runs[run.Case]++
		if run.Pass {
			pass[run.Case]++
		}
	}
	out := map[string]float64{}
	for id, n := range runs {
		out[id] = float64(pass[id]) / float64(n)
	}
	return out
}

// Summary is the headline numbers of a report.
func (r Report) Summary() (runs, passed, cases, casesAllPass int) {
	for _, run := range r.Runs {
		runs++
		if run.Pass {
			passed++
		}
	}
	for _, v := range caseRates(r) {
		cases++
		if v == 1 {
			casesAllPass++
		}
	}
	return runs, passed, cases, casesAllPass
}

// Markdown writes the report for a person: the result, what changed since the
// earlier run (when there is one), why each check failed and where to look, and
// every failing case with the answer the model gave.
func (r Report) Markdown(prev *Report, prevName string) string {
	var b strings.Builder
	runs, passed, cases, allPass := r.Summary()
	fmt.Fprintf(&b, "# Ask eval report, %s\n\n", r.Started.Format("2006-01-02 15:04"))
	if r.Unavailable != "" {
		fmt.Fprintf(&b, "The on-device model can't be used, so no case ran: %s\n", r.Unavailable)
		return b.String()
	}
	fmt.Fprintf(&b, "**Result: %d of %d runs passed (%.0f%%). %d of %d cases passed every run.**\n\n", passed, runs, 100*float64(passed)/float64(max(runs, 1)), allPass, cases)
	b.WriteString("```\n" + r.Scorecard() + "```\n\n")
	if prev != nil {
		b.WriteString(compareSection(CompareRuns(r, *prev), prevName))
	}
	b.WriteString(r.whyFailed())
	return b.String()
}

func compareSection(c Compare, name string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Compared with the previous run (%s)\n\n", name)
	list := func(label string, ids []string) {
		if len(ids) > 0 {
			fmt.Fprintf(&b, "- **%s:** %s\n", label, strings.Join(ids, ", "))
		}
	}
	list("Fixed", c.Fixed)
	list("Regressed", c.Regressed)
	list("Better", c.Better)
	list("Worse", c.Worse)
	if len(c.Fixed)+len(c.Regressed)+len(c.Better)+len(c.Worse) == 0 {
		b.WriteString("Nothing moved by more than a run or so.\n")
	}
	return b.String() + "\n"
}

// whyFailed groups the failures by check, then lists each failing case.
func (r Report) whyFailed() string {
	byCheck := map[string]map[string]int{} // check -> case -> failing runs
	detail := map[string]string{}
	first := map[string]Run{}
	for _, run := range r.Runs {
		if run.Pass {
			continue
		}
		if _, ok := first[run.Case]; !ok {
			first[run.Case] = run
		}
		for _, name := range run.Failed {
			if byCheck[name] == nil {
				byCheck[name] = map[string]int{}
			}
			byCheck[name][run.Case]++
			if detail[name] == "" {
				detail[name] = failDetail(run, name)
			}
		}
	}
	if len(first) == 0 {
		return "## Why anything failed\n\nNothing failed: every run passed.\n"
	}
	var b strings.Builder
	b.WriteString("## Why runs failed, by check (most cases first)\n\n")
	order := slices.SortedFunc(maps.Keys(byCheck), func(x, y string) int {
		return len(byCheck[y]) - len(byCheck[x])
	})
	for _, name := range order {
		ids := slices.Sorted(maps.Keys(byCheck[name]))
		fmt.Fprintf(&b, "### `%s`: %d case(s)\n\n", name, len(ids))
		if h := hints[name]; h != "" {
			fmt.Fprintf(&b, "Where to look: %s.\n\n", h)
		}
		fmt.Fprintf(&b, "Cases: %s\n\n", strings.Join(ids, ", "))
		if detail[name] != "" {
			fmt.Fprintf(&b, "Example: %s\n\n", detail[name])
		}
	}
	b.WriteString("## Failing cases\n\n")
	for _, id := range slices.Sorted(maps.Keys(first)) {
		b.WriteString(r.caseSection(id, first[id]))
	}
	return b.String()
}

// caseSection describes one failing case by its first failing run.
func (r Report) caseSection(id string, run Run) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### %s (%s, %s, path %s)\n\n- Question: %s\n- Failed: %s\n", id, run.Category, run.Fixture, run.Path, run.Question, strings.Join(run.Failed, ", "))
	for _, c := range run.Checks {
		if !c.Pass && !c.Soft {
			fmt.Fprintf(&b, "  - `%s`: %s\n", c.Name, c.Detail)
		}
	}
	if run.Err != "" {
		fmt.Fprintf(&b, "  - error: %s\n", run.Err)
	}
	if run.Answer != "" {
		fmt.Fprintf(&b, "- Answer: %s\n", clip(strings.ReplaceAll(run.Answer, "\n", " "), 400))
	}
	if l := r.Limits[id]; l != "" {
		fmt.Fprintf(&b, "- Known limitation: %s\n", l)
	}
	return b.String() + "\n"
}

func failDetail(run Run, name string) string {
	if name == "error" {
		return run.Err
	}
	for _, c := range run.Checks {
		if c.Name == name && c.Detail != "" {
			return run.Case + ": " + c.Detail
		}
	}
	return ""
}

// Previous reads the newest results file in dir, or nil when there is none.
func Previous(dir string) (*Report, string) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	slices.Sort(files)
	for i := len(files) - 1; i >= 0; i-- {
		b, err := os.ReadFile(files[i])
		if err != nil {
			continue
		}
		var r Report
		if json.Unmarshal(b, &r) == nil && r.Unavailable == "" && len(r.Runs) > 0 {
			return &r, filepath.Base(files[i])
		}
	}
	return nil, ""
}
