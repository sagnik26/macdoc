package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
)

func twoIDs() ask.History {
	return ask.History{}.Add(ask.Turn{Question: "why is my Mac full", IDs: []string{"O-deriv7", "O-simios"}, Gist: "Xcode DerivedData first."})
}

func TestResolve(t *testing.T) {
	h := twoIDs()
	for name, tc := range map[string]struct {
		q       string
		history ask.History
		check   func(ask.Resolved) string
	}{
		"no history leaves a question alone": {"why?", nil, func(r ask.Resolved) string {
			return cond(r.Routing == "why?" && r.Question == "why?" && !r.Refuse && r.Reply == "", "changed")
		}},
		"a short why? follows the last question": {"why?", h, func(r ask.Resolved) string {
			return cond(strings.Contains(r.Routing, "why is my Mac full") && r.Question == "why?", r.Routing)
		}},
		"the second one becomes its ID": {"what about the second one?", h, func(r ask.Resolved) string {
			return cond(r.Question == "what about O-simios?" && r.Routing == r.Question, r.Question)
		}},
		"the last one": {"explain THE LAST ONE", h, func(r ask.Resolved) string { return cond(strings.Contains(r.Question, "O-simios"), r.Question) }},
		"the third one when there are two": {"and the third one?", h, func(r ask.Resolved) string {
			return cond(strings.HasPrefix(r.Reply, "My last answer named only 2"), r.Reply)
		}},
		"an ordinal when the last answer named none": {"the first one", ask.History{}.Add(ask.Turn{Question: "q", Gist: "a"}), func(r ask.Resolved) string {
			return cond(strings.Contains(r.Reply, "didn't name any"), r.Reply)
		}},
		"delete it is refused":                        {"delete it", h, func(r ask.Resolved) string { return cond(r.Refuse, "not refused") }},
		"clean those up is refused":                   {"please clean those up", h, func(r ask.Resolved) string { return cond(r.Refuse, "not refused") }},
		"delete the first one is refused":             {"remove the first one", h, func(r ask.Resolved) string { return cond(r.Refuse && r.Reply == "", "not refused") }},
		"asking how to clean it is not an order":      {"how do I clean it up?", h, func(r ask.Resolved) string { return cond(!r.Refuse, "refused") }},
		"a question with its own topic is not merged": {"why is my Mac slow", h, func(r ask.Resolved) string { return cond(r.Routing == "why is my Mac slow", r.Routing) }},
		"an unrelated question is not merged":         {"what's the weather", h, func(r ask.Resolved) string { return cond(r.Routing == "what's the weather", r.Routing) }},
		"a long question is not merged": {"could you please explain that again but in much simpler words", h, func(r ask.Resolved) string {
			return cond(!strings.Contains(r.Routing, "why is my Mac full"), r.Routing)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			if msg := tc.check(ask.Resolve(tc.q, tc.history)); msg != "" {
				t.Error(msg)
			}
		})
	}
}

func cond(ok bool, got string) string {
	if ok {
		return ""
	}
	return "got: " + got
}

// A follow-up routes on the earlier question, and "the second one" runs the
// lookup for that suggestion, with the earlier turn shown to the model as
// background.
func TestRunUsesTheChatToAnswerFollowUps(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	src.History = twoIDs()
	a := &fakeAnswerer{reply: ask.Reply{Answer: "iOS Simulator runtimes (O-simios) are old platforms.", SuggestionIDs: []string{"O-simios"}}}
	res, err := ask.Run(context.Background(), a, "what about the second one?", src)
	if err != nil {
		t.Fatal(err)
	}
	if res.Question != "what about the second one?" {
		t.Errorf("the result's question changed to %q", res.Question)
	}
	if !strings.Contains(a.got.Question, "O-simios") || !strings.Contains(a.got.Context, "earlier_in_this_chat") ||
		!strings.Contains(a.got.Context, "O-simios: iOS Simulator runtimes") || strings.Join(res.ToolsUsed, ",") != "explain_opportunity" {
		t.Errorf("question %q, used %v, context:\n%s", a.got.Question, res.ToolsUsed, a.got.Context)
	}

	// "why?" has nothing of its own: with history it is a space question.
	a = &fakeAnswerer{reply: ask.Reply{Answer: "Xcode DerivedData (O-deriv7) is the largest.", SuggestionIDs: []string{"O-deriv7"}}}
	if _, err := ask.Run(context.Background(), a, "why?", src); err != nil || a.got.Question != "why?" || !strings.Contains(a.got.Context, "largest_suggestion") {
		t.Errorf("err %v, question %q", err, a.got.Question)
	}
}

func TestRunDoesNotAskTheModelForANoSuchOneOrADeleteIt(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	src.History = twoIDs()
	for q, want := range map[string]string{"and the third one?": "named only 2", "delete it": "macdoc reclaim"} {
		a := &fakeAnswerer{}
		res, err := ask.Run(context.Background(), a, q, src)
		if err != nil || a.got.Question != "" || !strings.Contains(res.Answer, want) {
			t.Errorf("%q: err %v, asked %q, answer %q", q, err, a.got.Question, res.Answer)
		}
	}
	// Without history the same words are not special.
	a := &fakeAnswerer{reply: ask.Reply{Answer: "ok"}}
	if _, err := ask.Run(context.Background(), a, "why?", f.Source()); err != nil || a.got.Question != "" {
		t.Errorf("a first 'why?' reached the model: err %v, asked %q", err, a.got.Question)
	}
}

func TestTraceNamesTheNoSuchItemPathAndTheResolvedQuestion(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	src.History = twoIDs()
	_, tr, _ := ask.RunWithTrace(context.Background(), &fakeAnswerer{}, "and the third one?", src)
	if tr.Path != ask.PathNoSuch || tr.ModelInvoked {
		t.Errorf("path %s, invoked %v", tr.Path, tr.ModelInvoked)
	}
	_, tr, _ = ask.RunWithTrace(context.Background(), &fakeAnswerer{reply: ask.Reply{Answer: "ok"}}, "what about the second one?", src)
	if tr.Resolved != "what about O-simios?" || tr.Path != ask.PathPrelookup {
		t.Errorf("resolved %q, path %s", tr.Resolved, tr.Path)
	}
}
