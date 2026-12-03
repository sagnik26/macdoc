package tests

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/ask/eval"
)

func run(id string, n int, pass bool, failed ...string) eval.Run {
	r := eval.Run{Case: id, Category: "core-space", Question: "why is my Mac full", Fixture: "ios-dev", N: n, Pass: pass, Path: "cleanup", Invoked: true, DurationMS: 1000}
	if !pass {
		r.Failed = failed
		r.Answer = "Your Mac is slow."
		for _, f := range failed {
			r.Checks = append(r.Checks, eval.Check{Name: f, Detail: "the answer lacks [DerivedData]"})
		}
	}
	return r
}

func TestReportCompareFindsWhatChanged(t *testing.T) {
	before := eval.Report{Runs: []eval.Run{run("a", 1, false, "cites"), run("b", 1, true), run("c", 1, true), run("c", 2, true), run("d", 1, true), run("d", 2, true)}}
	now := eval.Report{Runs: []eval.Run{run("a", 1, true), run("b", 1, false, "sizes"), run("c", 1, true), run("c", 2, false, "sizes"), run("d", 1, true), run("d", 2, true)}}
	c := eval.CompareRuns(now, before)
	if !slices.Equal(c.Fixed, []string{"a"}) || !slices.Equal(c.Regressed, []string{"b", "c"}) {
		t.Errorf("compare = %+v", c)
	}
}

func TestReportMarkdownSaysWhatFailedAndWhere(t *testing.T) {
	rep := eval.Report{Started: time.Date(2026, 12, 2, 14, 0, 0, 0, time.UTC), Limits: map[string]string{"x": "typo"},
		Runs: []eval.Run{run("x", 1, false, "no-invented-ids", "cites"), run("y", 1, true)}}
	md := rep.Markdown(&eval.Report{Runs: []eval.Run{run("x", 1, true), run("y", 1, true)}}, "old.json")
	for _, want := range []string{
		"1 of 2 runs passed", "1 of 2 cases passed every run", "Compared with the previous run (old.json)", "**Regressed:** x",
		"### `no-invented-ids`", "Where to look:", "an example ID", "### x (core-space, ios-dev, path cleanup)", "Question: why is my Mac full",
		"Answer: Your Mac is slow.", "Known limitation: typo",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("the report lacks %q:\n%s", want, md)
		}
	}
	all := eval.Report{Runs: []eval.Run{run("y", 1, true)}}.Markdown(nil, "")
	if !strings.Contains(all, "Nothing failed") {
		t.Errorf("a clean report:\n%s", all)
	}
}
