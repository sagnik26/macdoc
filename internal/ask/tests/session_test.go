package tests

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/platform"
)

// scriptedProcess plays the helper: it hands out the lines it was given, one
// per Recv, and records what macdoc sent.
type scriptedProcess struct {
	lines  []string
	sent   []map[string]any
	exit   int
	stderr string
	killed bool
}

func (p *scriptedProcess) Send(b []byte) error {
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return err
	}
	p.sent = append(p.sent, m)
	return nil
}

func (p *scriptedProcess) Recv() ([]byte, error) {
	if len(p.lines) == 0 {
		return nil, io.EOF
	}
	l := p.lines[0]
	p.lines = p.lines[1:]
	return []byte(l), nil
}

func (p *scriptedProcess) Wait() (platform.Result, error) {
	return platform.Result{ExitCode: p.exit, Stderr: []byte(p.stderr)}, nil
}
func (p *scriptedProcess) Kill() { p.killed = true }

type scriptedStreamer struct {
	proc    *scriptedProcess
	started int
}

func (s *scriptedStreamer) Start(context.Context, platform.Command) (platform.Process, error) {
	s.started++
	return s.proc, nil
}

// fakeBackend answers the four lookups with canned text and records them.
type fakeBackend struct {
	explainErr error
	projects   string
	calls      []string
	days, idle int
}

func (f *fakeBackend) Explain(_ context.Context, id string) (string, error) {
	f.calls = append(f.calls, "explain "+id)
	return "explained " + id, f.explainErr
}
func (f *fakeBackend) Projects(_ context.Context, idle int) (string, error) {
	f.calls = append(f.calls, "projects")
	f.idle = idle
	return f.projects, nil
}
func (f *fakeBackend) Memory(context.Context) (string, error) {
	f.calls = append(f.calls, "memory")
	return "memory is tight", nil
}
func (f *fakeBackend) Growth(_ context.Context, days int) (string, error) {
	f.calls = append(f.calls, "growth")
	f.days = days
	return "grew 1 GB", nil
}

func call(id, name, args string) string {
	return `{"type":"tool_call","id":"` + id + `","name":"` + name + `","args":` + args + `}`
}

const finalAnswer = `{"type":"answer","answer":"Memory is tight.","suggestion_ids":["O-abc234"]}`

func newHelper(proc *scriptedProcess) (*ask.Helper, *scriptedStreamer) {
	st := &scriptedStreamer{proc: proc}
	f := &platform.Fake{Responses: map[string]platform.Result{
		"sw_vers -productVersion": {Stdout: []byte("26.2\n")},
		"macdoc-ask check":        {Stdout: []byte(`{"available":true,"reason":"","protocol":2}`)},
	}}
	return &ask.Helper{Runner: f, Streamer: st}, st
}

func results(p *scriptedProcess) []map[string]any {
	var out []map[string]any
	for _, m := range p.sent {
		if m["type"] == "tool_result" {
			out = append(out, m)
		}
	}
	return out
}

func ready(t *testing.T, h *ask.Helper) {
	t.Helper()
	if err := h.Available(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestToolConversation(t *testing.T) {
	fb := &fakeBackend{projects: "- app: idle 40 days in /Users/me/work/app \x1b[31mred\x1b[0m"}
	proc := &scriptedProcess{lines: []string{call("c1", "list_projects", `{"idle_days":30}`), call("c2", "vitals_memory", `{}`), finalAnswer}}
	h, st := newHelper(proc)
	ready(t, h)
	reply, err := h.Answer(context.Background(), ask.Request{Question: "why slow", Context: "{}", Tools: ask.Tools(fb)})
	if err != nil {
		t.Fatal(err)
	}
	if reply.Answer != "Memory is tight." || strings.Join(reply.ToolsUsed, ",") != "list_projects,vitals_memory" {
		t.Errorf("reply = %+v", reply)
	}
	first := proc.sent[0]
	if first["type"] != "ask" || len(first["tools"].([]any)) != 4 {
		t.Errorf("the first message = %v", first)
	}
	rs := results(proc)
	if len(rs) != 2 || rs[0]["ok"] != true {
		t.Fatalf("results = %v", rs)
	}
	got := rs[0]["content"].(string)
	if strings.Contains(got, "/Users") || strings.Contains(got, "\x1b") || !strings.Contains(got, "[path]") {
		t.Errorf("a tool result wasn't cleaned: %q", got)
	}
	if fb.idle != 30 || st.started != 1 {
		t.Errorf("idle = %d, started = %d", fb.idle, st.started)
	}
}

func TestToolArgumentsAreChecked(t *testing.T) {
	fb := &fakeBackend{explainErr: ask.ErrNoSuggestion}
	proc := &scriptedProcess{lines: []string{
		call("c1", "explain_opportunity", `{"id":"/etc/passwd"}`),
		call("c2", "explain_opportunity", `{"id":"O-zzzzz2"}`),
		call("c3", "delete_everything", `{}`),
		call("c4", "growth_history", `{"days":99999}`),
		finalAnswer,
	}}
	h, _ := newHelper(proc)
	ready(t, h)
	reply, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(fb)})
	if err != nil {
		t.Fatal(err)
	}
	rs := results(proc)
	if len(rs) != 4 {
		t.Fatalf("results = %v", rs)
	}
	for i, wantErr := range []string{"not a suggestion ID", "no suggestion with that ID", "no tool named", ""} {
		if wantErr == "" {
			if rs[i]["ok"] != true {
				t.Errorf("result %d = %v", i, rs[i])
			}
			continue
		}
		if rs[i]["ok"] == true || !strings.Contains(rs[i]["error"].(string), wantErr) {
			t.Errorf("result %d = %v, want an error with %q", i, rs[i], wantErr)
		}
	}
	for _, c := range fb.calls {
		if strings.Contains(c, "passwd") {
			t.Errorf("a path reached the backend: %q", c)
		}
	}
	if fb.days != 365 {
		t.Errorf("days = %d, want it clamped to 365", fb.days)
	}
	if strings.Join(reply.ToolsUsed, ",") != "growth_history" {
		t.Errorf("only the call that worked counts: %v", reply.ToolsUsed)
	}
}

func TestToolCallCap(t *testing.T) {
	lines := []string{}
	for i := 1; i <= ask.MaxToolCalls+2; i++ {
		lines = append(lines, call("c"+string(rune('0'+i)), "vitals_memory", `{}`))
	}
	proc := &scriptedProcess{lines: append(lines, finalAnswer)}
	fb := &fakeBackend{}
	h, _ := newHelper(proc)
	ready(t, h)
	if _, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(fb)}); err != nil {
		t.Fatal(err)
	}
	if len(fb.calls) != ask.MaxToolCalls {
		t.Errorf("%d lookups ran, want %d", len(fb.calls), ask.MaxToolCalls)
	}
	rs := results(proc)
	if last := rs[len(rs)-1]; last["ok"] == true || !strings.Contains(last["error"].(string), "no more lookups") {
		t.Errorf("the call over the cap = %v", last)
	}
}

func TestToolResultIsCapped(t *testing.T) {
	fb := &fakeBackend{projects: strings.Repeat("a long line about a project. ", 400)}
	proc := &scriptedProcess{lines: []string{call("c1", "list_projects", `{}`), finalAnswer}}
	h, _ := newHelper(proc)
	ready(t, h)
	if _, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(fb)}); err != nil {
		t.Fatal(err)
	}
	if n := len([]rune(results(proc)[0]["content"].(string))); n > 2100 {
		t.Errorf("a result of %d characters reached the model", n)
	}
}

// A helper that can't run tools (protocol 1) is talked to the old way, even
// when tools are offered and a streamer exists.
func TestOldHelperGetsNoTools(t *testing.T) {
	proc := &scriptedProcess{}
	st := &scriptedStreamer{proc: proc}
	f := &platform.Fake{Responses: map[string]platform.Result{
		"sw_vers -productVersion": {Stdout: []byte("26.2\n")},
		"macdoc-ask check":        {Stdout: []byte(`{"available":true,"reason":""}`)},
		"macdoc-ask answer":       {Stdout: []byte(`{"answer":"Caches.","suggestion_ids":[]}`)},
	}}
	h := &ask.Helper{Runner: f, Streamer: st}
	ready(t, h)
	reply, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(&fakeBackend{})})
	if err != nil || reply.Answer != "Caches." || st.started != 0 || len(reply.ToolsUsed) != 0 {
		t.Errorf("reply = %+v, err = %v, started = %d", reply, err, st.started)
	}
}

func TestToolConversationFailures(t *testing.T) {
	t.Run("model unavailable", func(t *testing.T) {
		h, _ := newHelper(&scriptedProcess{exit: 2, stderr: "Apple Intelligence is turned off\n"})
		ready(t, h)
		_, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(&fakeBackend{})})
		if !ask.IsUnavailable(err) || !strings.Contains(err.Error(), "turned off") {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("helper failed", func(t *testing.T) {
		h, _ := newHelper(&scriptedProcess{exit: 4, stderr: "the model could not answer"})
		ready(t, h)
		if _, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(&fakeBackend{})}); err == nil || ask.IsUnavailable(err) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("garbage", func(t *testing.T) {
		h, _ := newHelper(&scriptedProcess{lines: []string{"not json"}})
		ready(t, h)
		if _, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(&fakeBackend{})}); err == nil {
			t.Error("garbage was accepted")
		}
	})
	t.Run("a failing lookup is told to the model, which still answers", func(t *testing.T) {
		fb := &fakeBackend{explainErr: errors.New("store is busy at /Users/me/x")}
		proc := &scriptedProcess{lines: []string{call("c1", "explain_opportunity", `{"id":"O-abc234"}`), finalAnswer}}
		h, _ := newHelper(proc)
		ready(t, h)
		reply, err := h.Answer(context.Background(), ask.Request{Question: "q", Tools: ask.Tools(fb)})
		rs := results(proc)
		if err != nil || reply.Answer == "" || rs[0]["ok"] == true || strings.Contains(rs[0]["error"].(string), "/Users") {
			t.Errorf("err = %v, results = %v", err, rs)
		}
	})
}

// The tools are exactly the four read-only lookups, and none takes a path.
func TestToolsAreTheFourReadOnlyLookups(t *testing.T) {
	var names []string
	for _, tool := range ask.Tools(&fakeBackend{}) {
		names = append(names, tool.Name)
		for _, p := range tool.Params {
			if p.Type != "string" && p.Type != "integer" {
				t.Errorf("%s.%s has type %q", tool.Name, p.Name, p.Type)
			}
			if strings.Contains(strings.ToLower(p.Name), "path") || strings.Contains(strings.ToLower(p.Name), "file") || strings.Contains(strings.ToLower(p.Name), "command") {
				t.Errorf("%s takes %q: tools take IDs and numbers, never paths or commands (ADR 0002)", tool.Name, p.Name)
			}
		}
	}
	if want := "explain_opportunity,list_projects,vitals_memory,growth_history"; strings.Join(names, ",") != want {
		t.Errorf("tools = %v, want %s", names, want)
	}
}

func TestRunReportsToolsUsedAndStillDropsUnknownIDs(t *testing.T) {
	ops := []model.Opportunity{op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9)}
	f := &fakeAnswerer{reply: ask.Reply{Answer: "See O-abc234 and O-nope22.", SuggestionIDs: []string{"O-abc234", "O-nope22"}, ToolsUsed: []string{"vitals_memory"}}}
	res, err := ask.Run(context.Background(), f, "is my Mac doing ok", ask.Source{Opportunities: ops, Tools: ask.Tools(&fakeBackend{})})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Suggestions) != 1 || res.DroppedIDs != 1 || strings.Join(res.ToolsUsed, ",") != "vitals_memory" || len(f.got.Tools) != 3 {
		t.Errorf("res = %+v, tools offered = %d", res, len(f.got.Tools))
	}
}

func TestEngineBackendExplainHasNoPath(t *testing.T) {
	o := op("O-abc234", "Xcode DerivedData", model.RiskSafe, 8e9)
	o.Explain = "Build products Xcode keeps for faster builds."
	o.Steps = []string{"Open Xcode"}
	b := ask.EngineBackend{Ops: []model.Opportunity{o}}
	text, err := b.Explain(context.Background(), "O-abc234")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"O-abc234", "Risk: SAFE", "8.0 GB", "redownload", "Open Xcode"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "secret-project") || strings.Contains(text, "Target") {
		t.Errorf("the target path leaked:\n%s", text)
	}
	if _, err := b.Explain(context.Background(), "O-zzzzz2"); !errors.Is(err, ask.ErrNoSuggestion) {
		t.Errorf("err = %v", err)
	}
}

// With no scan history the lookups say so plainly instead of failing.
func TestEngineBackendWithNoHistory(t *testing.T) {
	b := ask.EngineBackend{Home: t.TempDir()}
	text, err := b.Growth(context.Background(), 30)
	if err != nil || !strings.Contains(text, "not enough scan history") {
		t.Errorf("text = %q, err = %v", text, err)
	}
}
