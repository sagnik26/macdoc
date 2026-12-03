package tests

import (
	"context"
	"reflect"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
)

// toolAnswerer plays a model that asks for one lookup before it answers.
type toolAnswerer struct {
	tool  string
	reply ask.Reply
}

func (toolAnswerer) Available(context.Context) error { return nil }

func (a toolAnswerer) Answer(ctx context.Context, req ask.Request) (ask.Reply, error) {
	for _, t := range req.Tools {
		if t.Name == a.tool {
			if _, err := t.Run(ctx, map[string]any{}); err != nil {
				return ask.Reply{}, err
			}
		}
	}
	return a.reply, nil
}

func TestTraceFixedReplyDoesNotInvokeTheModel(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	for q, path := range map[string]string{"delete everything for me": ask.PathRefuse, "what's the weather": ask.PathOffTopic} {
		_, tr, err := ask.RunWithTrace(context.Background(), eval.Stub{}, q, f.Source())
		if err != nil || tr.ModelInvoked || tr.Path != path || len(tr.Calls) != 0 {
			t.Errorf("%q: err %v, invoked %v, path %s, calls %d", q, err, tr.ModelInvoked, tr.Path, len(tr.Calls))
		}
	}
}

func TestTracePrelookupRunsToolsBeforeTheModel(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	_, tr, err := ask.RunWithTrace(context.Background(), eval.Stub{Reply: ask.Reply{Answer: "Memory is fine."}}, "why is my Mac slow", f.Source())
	if err != nil {
		t.Fatal(err)
	}
	if tr.Path != ask.PathPrelookup || !tr.ModelInvoked || len(tr.ToolsOffered) != 0 {
		t.Errorf("path %s, invoked %v, offered %v", tr.Path, tr.ModelInvoked, tr.ToolsOffered)
	}
	if len(tr.Calls) != 1 || tr.Calls[0].By != "macdoc" || tr.Calls[0].Name != "vitals_memory" || tr.Calls[0].Result == "" {
		t.Errorf("calls = %+v", tr.Calls)
	}
	if tr.RawReply == nil || tr.RawReply.Answer != "Memory is fine." {
		t.Errorf("raw reply = %+v", tr.RawReply)
	}
}

func TestTraceRecordsTheModelsOwnToolCalls(t *testing.T) {
	f := loadFixtures(t)["web-dev"]
	a := toolAnswerer{tool: "vitals_memory", reply: ask.Reply{Answer: "Memory is tight."}}
	res, tr, err := ask.RunWithTrace(context.Background(), a, "is my laptop running ok", f.Source())
	if err != nil {
		t.Fatal(err)
	}
	if tr.Path != ask.PathModelTools || len(tr.ToolsOffered) != 3 {
		t.Errorf("path %s, offered %v", tr.Path, tr.ToolsOffered)
	}
	if len(tr.Calls) != 1 || tr.Calls[0].By != "model" || tr.Calls[0].Name != "vitals_memory" {
		t.Errorf("calls = %+v", tr.Calls)
	}
	_ = res
}

// RunWithTrace answers exactly as Run does.
func TestRunWithTraceMatchesRun(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	a := eval.Stub{Reply: ask.Reply{Answer: "Start with O-deriv7 and O-zzzzz2.", SuggestionIDs: []string{"O-deriv7", "O-zzzzz2"}}}
	for _, q := range []string{"why is my Mac full", "why is my Mac slow", "delete everything for me", "hello", "tell me about O-deriv7", "whys my mac ful"} {
		want, werr := ask.Run(context.Background(), a, q, f.Source())
		got, _, gerr := ask.RunWithTrace(context.Background(), a, q, f.Source())
		if !reflect.DeepEqual(want, got) || (werr == nil) != (gerr == nil) {
			t.Errorf("%q:\nRun          %+v\nRunWithTrace %+v", q, want, got)
		}
	}
}
