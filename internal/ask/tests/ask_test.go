package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os/exec"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/platform"
	"github.com/sagnik26/macdoc/internal/probe"
)

func op(id, title string, risk model.Risk, bytes int64) model.Opportunity {
	return model.Opportunity{
		ID: id, Title: title, Risk: risk, Target: "/Users/someone/Library/Caches/secret-project",
		Bytes: model.Bytes{Value: bytes, Source: model.SourceMeasured}, IdleDays: 12,
		Restore: model.Restore{Kind: model.RestoreRedownload}, Toolchain: "xcode", Category: "Developer",
	}
}

func known(ops ...model.Opportunity) map[string]model.Opportunity {
	m := map[string]model.Opportunity{}
	for _, o := range ops {
		m[o.ID] = o
	}
	return m
}

func TestValidateDropsUnknownIDs(t *testing.T) {
	k := known(op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9), op("O-def567", "npm cache", model.RiskSafe, 1e9))
	reply := ask.Reply{
		Answer:        "Clear O-abc234 first, then O-zzzzz2 and O-DEF567.",
		SuggestionIDs: []string{"O-abc234", "O-qqqqq3", "not an id", "o-abc234", "/Users/me/Library"},
	}
	text, ids, dropped := ask.Validate(reply, k)
	if want := []string{"O-abc234", "O-def567"}; strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if dropped != 2 { // O-qqqqq3 and O-zzzzz2
		t.Errorf("dropped = %d, want 2", dropped)
	}
	if strings.Contains(text, "zzzzz2") || !strings.Contains(text, "[unknown ID removed]") {
		t.Errorf("unknown ID left in text: %q", text)
	}
	if !strings.Contains(text, "O-abc234") || !strings.Contains(text, "O-def567") {
		t.Errorf("known IDs lost from text: %q", text)
	}
}

func TestValidateNoKnownIDsAtAll(t *testing.T) {
	_, ids, dropped := ask.Validate(ask.Reply{Answer: "Try O-abcdef.", SuggestionIDs: []string{"O-abcdef"}}, known())
	if len(ids) != 0 || dropped != 1 {
		t.Errorf("ids=%v dropped=%d, want none and 1", ids, dropped)
	}
}

func TestValidateScrubsPathsAndEscapes(t *testing.T) {
	text, _, _ := ask.Validate(ask.Reply{Answer: "Look in /Users/me/Library/Caches and ~/Downloads (see \"/tmp/x\")\x1b[31m red\x1b[0m.\nTCP/IP is fine."}, known())
	for _, bad := range []string{"/Users", "~/Downloads", "/tmp", "\x1b"} {
		if strings.Contains(text, bad) {
			t.Errorf("%q left in %q", bad, text)
		}
	}
	if !strings.Contains(text, "[path]") || !strings.Contains(text, "TCP/IP") {
		t.Errorf("text = %q", text)
	}
}

func TestContextHasIDsAndNoPaths(t *testing.T) {
	ops := []model.Opportunity{
		op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9),
		{ID: "O-def567", Title: "Odd /Users/me/thing", Risk: model.RiskAdvise, Target: "/Users/me/thing",
			Bytes: model.Bytes{Source: model.SourceUnknown, Reason: "no permission"}, IdleDays: -1},
	}
	disk := probe.Disk{ContainerTotalBytes: 245e9, ContainerFreeBytes: 10e9}
	c := ask.BuildContext(ask.Source{Opportunities: ops, Disk: disk, ScanAge: "2h ago"})
	for _, want := range []string{"O-abc234", "O-def567", "Xcode DerivedData", "2h ago", `"unknown"`, "245 GB"} {
		if !strings.Contains(c, want) {
			t.Errorf("context lacks %q:\n%s", want, c)
		}
	}
	if strings.Contains(c, "/Users") || strings.Contains(c, "secret-project") {
		t.Errorf("context leaks a path:\n%s", c)
	}
	if !json.Valid([]byte(c)) {
		t.Errorf("context isn't JSON: %s", c)
	}
}

// fakeAnswerer is the seam a rule-based answerer would plug into.
type fakeAnswerer struct {
	reply ask.Reply
	err   error
	got   ask.Request
}

func (f *fakeAnswerer) Available(context.Context) error { return nil }
func (f *fakeAnswerer) Answer(_ context.Context, r ask.Request) (ask.Reply, error) {
	f.got = r
	return f.reply, f.err
}

func TestRunReturnsOnlyKnownSuggestions(t *testing.T) {
	ops := []model.Opportunity{op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9)}
	f := &fakeAnswerer{reply: ask.Reply{Answer: "Xcode (O-abc234) is the biggest. O-nope22 too.", SuggestionIDs: []string{"O-abc234", "O-nope22"}}}
	res, err := ask.Run(context.Background(), f, "why is my Mac full", ask.Source{Opportunities: ops, ScanAge: "1h ago"})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Available || res.DroppedIDs != 1 || len(res.Suggestions) != 1 || res.Suggestions[0].ID != "O-abc234" {
		t.Errorf("result = %+v", res)
	}
	if res.Suggestions[0].Title != "Xcode DerivedData" || res.Suggestions[0].Bytes.Value != 8e9 {
		t.Errorf("suggestion fields must come from macdoc's data, got %+v", res.Suggestions[0])
	}
	if f.got.Question != "why is my Mac full" || !strings.Contains(f.got.Context, "O-abc234") {
		t.Errorf("answerer got %+v", f.got)
	}
}

func TestCleanQuestion(t *testing.T) {
	if q, err := ask.CleanQuestion("  why \n is  my Mac full "); err != nil || q != "why is my Mac full" {
		t.Errorf("got %q, %v", q, err)
	}
	if _, err := ask.CleanQuestion("   "); err == nil {
		t.Error("an empty question was accepted")
	}
	if _, err := ask.CleanQuestion(strings.Repeat("x", ask.MaxQuestion+1)); err == nil {
		t.Error("an oversized question was accepted")
	}
}

func helperFake(version string, check platform.Result, checkErr error) *platform.Fake {
	f := &platform.Fake{Responses: map[string]platform.Result{}, Errors: map[string]error{}}
	f.Responses["sw_vers -productVersion"] = platform.Result{Stdout: []byte(version + "\n")}
	if checkErr != nil {
		f.Errors["macdoc-ask check"] = checkErr
	} else {
		f.Responses["macdoc-ask check"] = check
	}
	return f
}

func TestHelperUnavailable(t *testing.T) {
	for name, tc := range map[string]struct {
		fake *platform.Fake
		want string
	}{
		"old macOS":        {helperFake("15.4", platform.Result{}, nil), "macOS 26"},
		"helper missing":   {helperFake("26.1", platform.Result{}, exec.ErrNotFound), "isn't installed"},
		"helper file gone": {helperFake("26.1", platform.Result{}, fs.ErrNotExist), "isn't installed"},
		"model off": {helperFake("26.1", platform.Result{Stdout: []byte(`{"available":false,"reason":"Apple Intelligence is turned off"}`), ExitCode: 2}, nil),
			"Apple Intelligence is turned off"},
		"helper can't start": {helperFake("26.1", platform.Result{Stderr: []byte("dyld: Library not loaded"), ExitCode: 1}, nil), "couldn't start"},
	} {
		t.Run(name, func(t *testing.T) {
			err := (&ask.Helper{Runner: tc.fake}).Available(context.Background())
			if !ask.IsUnavailable(err) || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want unavailable containing %q", err, tc.want)
			}
		})
	}
}

func TestHelperAvailableAndAnswer(t *testing.T) {
	f := helperFake("26.2", platform.Result{Stdout: []byte(`{"available":true,"reason":""}`)}, nil)
	f.Responses["macdoc-ask answer"] = platform.Result{Stdout: []byte(`{"answer":"Caches.","suggestion_ids":["O-abc234"]}`)}
	h := &ask.Helper{Runner: f, Path: "/opt/macdoc/macdoc-ask"}
	if err := h.Available(context.Background()); err != nil {
		t.Fatal(err)
	}
	reply, err := h.Answer(context.Background(), ask.Request{Question: "why", Context: `{"x":1}`})
	if err != nil || reply.Answer != "Caches." || len(reply.SuggestionIDs) != 1 {
		t.Fatalf("reply = %+v, %v", reply, err)
	}
	last := f.Calls[len(f.Calls)-1]
	if last.Path != "/opt/macdoc/macdoc-ask" || len(last.Args) != 1 || last.Args[0] != "answer" {
		t.Errorf("the helper must run with a fixed argv, got %+v", last)
	}
	var in map[string]string
	if err := json.Unmarshal(last.Stdin, &in); err != nil || in["question"] != "why" || in["context"] != `{"x":1}` {
		t.Errorf("stdin = %s (%v)", last.Stdin, err)
	}
}

func TestHelperAnswerFailures(t *testing.T) {
	for name, res := range map[string]platform.Result{
		"unavailable": {ExitCode: 2, Stderr: []byte("Apple Intelligence is turned off\n")},
		"model error": {ExitCode: 4, Stderr: []byte("the model could not answer")},
		"bad json":    {Stdout: []byte("not json")},
	} {
		t.Run(name, func(t *testing.T) {
			f := &platform.Fake{Responses: map[string]platform.Result{"macdoc-ask answer": res}}
			_, err := (&ask.Helper{Runner: f}).Answer(context.Background(), ask.Request{Question: "q"})
			if err == nil {
				t.Fatal("expected an error")
			}
			if (name == "unavailable") != ask.IsUnavailable(err) {
				t.Errorf("IsUnavailable(%v) wrong", err)
			}
		})
	}
	f := &platform.Fake{Errors: map[string]error{"macdoc-ask answer": errors.New("timed out")}}
	if _, err := (&ask.Helper{Runner: f}).Answer(context.Background(), ask.Request{}); err == nil {
		t.Error("a runner error was swallowed")
	}
}
