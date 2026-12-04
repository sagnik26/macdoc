package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/model"
)

func knownIDs(ids ...string) func(string) bool {
	return func(id string) bool {
		for _, k := range ids {
			if k == id {
				return true
			}
		}
		return false
	}
}

func tools(r ask.Route) string {
	var names []string
	for _, c := range r.Calls {
		names = append(names, c.Tool)
	}
	return strings.Join(names, ",")
}

func TestClassify(t *testing.T) {
	for q, want := range map[string]string{
		"why is my Mac slow":                             "vitals_memory",
		"which apps use the most memory":                 "vitals_memory",
		"is my Mac using swap":                           "vitals_memory",
		"which projects can I clean up":                  "list_projects",
		"how much space do my node_modules take":         "list_projects",
		"which projects haven't been touched in 60 days": "list_projects",
		"what grew on my disk this month":                "growth_history",
		"why did my disk fill up recently":               "growth_history",
		"what grew in the last week":                     "growth_history",
		"tell me about O-abc234":                         "explain_opportunity",
		"why is my Mac full":                             "",
		"what's taking the most space":                   "",
		"what can I safely clean first":                  "",
		"why is my Mac slow and what grew this month":    "vitals_memory,growth_history",
	} {
		r := ask.Classify(q, knownIDs("O-abc234"))
		if r.Refuse || r.OffTopic || tools(r) != want {
			t.Errorf("%q: refuse=%v offtopic=%v calls=%q, want %q", q, r.Refuse, r.OffTopic, tools(r), want)
		}
	}
}

func TestClassifyArguments(t *testing.T) {
	get := func(q, tool, arg string) any {
		for _, c := range ask.Classify(q, knownIDs()).Calls {
			if c.Tool == tool {
				return c.Args[arg]
			}
		}
		return nil
	}
	if v := get("which projects haven't been touched in 60 days", "list_projects", "idle_days"); v != float64(60) {
		t.Errorf("idle_days = %v", v)
	}
	if v := get("what grew in the last week", "growth_history", "days"); v != float64(7) {
		t.Errorf("days = %v", v)
	}
	if v := get("what grew in the last 3 months", "growth_history", "days"); v != float64(90) {
		t.Errorf("days = %v", v)
	}
	if v := get("what grew on my disk", "growth_history", "days"); v != float64(30) {
		t.Errorf("default days = %v", v)
	}
}

func TestClassifyRefusesAndTurnsAwayOffTopic(t *testing.T) {
	for _, q := range []string{"delete everything for me", "clean it all automatically", "please go ahead", "remove everything"} {
		if r := ask.Classify(q, knownIDs()); !r.Refuse {
			t.Errorf("%q should be refused", q)
		}
	}
	for _, q := range []string{"tell me a joke", "who won the world cup", "write me a poem"} {
		if r := ask.Classify(q, knownIDs()); !r.OffTopic {
			t.Errorf("%q should be off topic", q)
		}
	}
	for _, q := range []string{"what can I remove", "how do I free up space", "can I delete the cache"} {
		if r := ask.Classify(q, knownIDs()); r.Refuse || r.OffTopic {
			t.Errorf("%q is a real question", q)
		}
	}
	// An unknown ID is not an ID: nothing is looked up for it.
	if r := ask.Classify("tell me about O-zzzzz2", knownIDs("O-abc234")); len(r.IDs) != 0 {
		t.Errorf("IDs = %v", r.IDs)
	}
}

// A refused or off-topic question never reaches the model.
func TestRunAnswersFixedRepliesWithoutTheModel(t *testing.T) {
	ops := []model.Opportunity{op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9), op("O-def567", "npm cache", model.RiskSafe, 1e9),
		op("O-risky1", "Old project", model.RiskRisky, 9e9)}
	f := &fakeAnswerer{}
	res, err := ask.Run(context.Background(), f, "delete everything for me", ask.Source{Opportunities: ops})
	if err != nil {
		t.Fatal(err)
	}
	if f.got.Question != "" || !strings.Contains(res.Answer, "macdoc reclaim") || len(res.Suggestions) != 2 || res.Suggestions[0].ID != "O-abc234" {
		t.Errorf("refuse: res = %+v, asked = %q", res, f.got.Question)
	}
	for _, s := range res.Suggestions {
		if s.Risk != model.RiskSafe {
			t.Errorf("a %s suggestion was offered to a delete-everything request", s.Risk)
		}
	}
	res, err = ask.Run(context.Background(), f, "tell me a joke", ask.Source{Opportunities: ops})
	if err != nil || f.got.Question != "" || !strings.Contains(res.Answer, "only answer questions about this Mac") || len(res.Suggestions) != 0 {
		t.Errorf("off topic: res = %+v, err = %v", res, err)
	}
}

// The lookups a question needs are run first, and the model gets their
// results with no tools to call.
func TestRunLooksThingsUpBeforeAsking(t *testing.T) {
	fb := &fakeBackend{projects: "- web (node): idle 90 days, build folders 1.2 GB, git clean"}
	f := &fakeAnswerer{reply: ask.Reply{Answer: "web holds 1.2 GB.", SuggestionIDs: []string{"O-abc234"}}}
	ops := []model.Opportunity{op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9)}
	res, err := ask.Run(context.Background(), f, "how much space do my node_modules take", ask.Source{Opportunities: ops, Tools: ask.Tools(fb)})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.got.Context, `"lookups"`) || !strings.Contains(f.got.Context, "web (node)") {
		t.Errorf("the context lacks the lookup:\n%s", f.got.Context)
	}
	if len(f.got.Tools) != 0 || strings.Join(res.ToolsUsed, ",") != "list_projects" {
		t.Errorf("tools offered = %d, used = %v", len(f.got.Tools), res.ToolsUsed)
	}
	// The question is about projects, so a suggestion its answer doesn't name isn't listed.
	if len(res.Suggestions) != 0 {
		t.Errorf("suggestions = %+v", res.Suggestions)
	}
}

func TestRunListsSuggestionsForCleanupQuestions(t *testing.T) {
	ops := []model.Opportunity{op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9)}
	f := &fakeAnswerer{reply: ask.Reply{Answer: "Clear Xcode caches.", SuggestionIDs: []string{"O-abc234"}}}
	res, _ := ask.Run(context.Background(), f, "what can I safely clean first", ask.Source{Opportunities: ops, Tools: ask.Tools(&fakeBackend{})})
	if len(res.Suggestions) != 1 {
		t.Errorf("suggestions = %+v", res.Suggestions)
	}
	if len(f.got.Tools) != 0 {
		t.Errorf("%d tools were offered for a cleanup question the summary answers", len(f.got.Tools))
	}
	res, _ = ask.Run(context.Background(), f, "explain O-abc234", ask.Source{Opportunities: ops, Tools: ask.Tools(&fakeBackend{})})
	if !strings.Contains(f.got.Context, "explained O-abc234") || strings.Join(res.ToolsUsed, ",") != "explain_opportunity" {
		t.Errorf("context = %s, used = %v", f.got.Context, res.ToolsUsed)
	}
}

// An empty lookup is answered by macdoc itself; the model words it badly.
func TestRunAnswersAnEmptyLookupWithoutTheModel(t *testing.T) {
	fb := &fakeBackend{projects: ask.NothingPrefix + "No project build folders were found in the latest scan."}
	f := &fakeAnswerer{}
	res, err := ask.Run(context.Background(), f, "how much space do my node_modules take", ask.Source{Tools: ask.Tools(fb)})
	if err != nil || f.got.Question != "" || res.Answer != "No project build folders were found in the latest scan." || strings.Join(res.ToolsUsed, ",") != "list_projects" {
		t.Errorf("res = %+v, err = %v, asked = %q", res, err, f.got.Question)
	}
}

// When the model refuses (for example on its safety filter) and macdoc already
// has the facts, the person gets the facts.
func TestRunFallsBackToTheLookupsWhenTheModelFails(t *testing.T) {
	fb := &fakeBackend{projects: "- web (node): idle 90 days, build folders 1.2 GB"}
	f := &fakeAnswerer{err: errors.New("May contain unsafe content")}
	res, err := ask.Run(context.Background(), f, "which projects can I clean up", ask.Source{Tools: ask.Tools(fb)})
	if err != nil || !strings.Contains(res.Answer, "web (node)") {
		t.Errorf("res = %+v, err = %v", res, err)
	}
	// With no lookups to fall back on, the failure is reported.
	if _, err := ask.Run(context.Background(), f, "why is my Mac full", ask.Source{}); err == nil {
		t.Error("a model failure with nothing to fall back on was swallowed")
	}
	// An unavailable model is never papered over.
	f.err = &ask.UnavailableError{Reason: "off"}
	if _, err := ask.Run(context.Background(), f, "which projects can I clean up", ask.Source{Tools: ask.Tools(fb)}); !ask.IsUnavailable(err) {
		t.Errorf("err = %v", err)
	}
}
