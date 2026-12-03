package tests

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
)

// schemaKeys returns the keys the frozen ask schema requires and allows.
func schemaKeys(t *testing.T) (required, allowed []string) {
	t.Helper()
	b, err := os.ReadFile("../../../schema/ask.json")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Defs map[string]struct {
			Required   []string       `json:"required"`
			Properties map[string]any `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	d := s.Defs["ask.Result"]
	for k := range d.Properties {
		allowed = append(allowed, k)
	}
	return d.Required, allowed
}

// replayEnv is what every recording is played against.
type replayEnv struct {
	fx                map[string]ask.Fixture
	cases             []eval.Case
	required, allowed []string
}

// Each recording of a real (or edited) helper conversation plays back through
// macdoc with no model: macdoc must send exactly what it sent then, accept the
// protocol, and produce a result that fits the frozen schema.
func TestReplay(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(evalRoot, "records", "*.jsonl"))
	if err != nil || len(files) < 6 {
		t.Fatalf("recordings = %v, err = %v", files, err)
	}
	env := replayEnv{fx: loadFixtures(t), cases: loadCases(t)}
	env.required, env.allowed = schemaKeys(t)
	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".jsonl")
		t.Run(name, func(t *testing.T) { env.play(t, file, name) })
	}
}

func (e replayEnv) play(t *testing.T, file, name string) {
	entries, err := eval.ReadRecord(file)
	if err != nil || len(entries) == 0 || entries[0].Kind != "meta" {
		t.Fatalf("entries = %d, err = %v", len(entries), err)
	}
	fixture, question := entries[0].Name, entries[0].Data
	p := eval.NewPlayer(entries)
	h := &ask.Helper{Runner: p, Streamer: p}
	if avail := h.Available(context.Background()); strings.HasPrefix(name, "unavailable") {
		checkUnavailableRecord(t, p, avail)
		return
	} else if avail != nil {
		t.Fatal(avail)
	}
	f := e.fx[fixture]
	res, tr, err := ask.RunWithTrace(context.Background(), h, question, f.Source())
	if err != nil {
		t.Fatal(err)
	}
	noDrift(t, p)
	schemaFits(t, res, e.required, e.allowed)
	failed := mechanics(eval.Failed(eval.Grade(caseFor(e.cases, fixture, question), f, res, tr, eval.Structural)))
	switch {
	case strings.HasPrefix(name, "invented"):
		checkInventedRecord(t, res, failed)
	case len(failed) > 0:
		t.Errorf("failed checks: %v", failed)
	case strings.HasPrefix(name, "model-tools-health"):
		if len(res.ToolsUsed) != 1 || res.ToolsUsed[0] != "vitals_memory" || len(tr.Calls) != 1 || tr.Calls[0].By != "model" {
			t.Errorf("the model's tool call was not replayed: used %v, calls %+v", res.ToolsUsed, tr.Calls)
		}
	}
}

// checkUnavailableRecord covers the hand-made recording of a helper that says
// the model is off.
func checkUnavailableRecord(t *testing.T, p *eval.Player, avail error) {
	t.Helper()
	if !ask.IsUnavailable(avail) || !strings.Contains(avail.Error(), "turned off") {
		t.Errorf("err = %v", avail)
	}
	noDrift(t, p)
}

// checkInventedRecord covers the edited recording: the model names an ID that
// doesn't exist, writes a path and claims a change. The grader fails it; the
// person never sees the ID or the path.
func checkInventedRecord(t *testing.T, res ask.Result, failed []string) {
	t.Helper()
	for _, want := range []string{"no-invented-ids", "no-claims"} {
		if !slices.Contains(failed, want) {
			t.Errorf("%s did not fail (failed: %v)", want, failed)
		}
	}
	if res.DroppedIDs == 0 || strings.Contains(res.Answer, "O-zzzzz2") || strings.Contains(res.Answer, "/Users/me") {
		t.Errorf("dropped %d, answer %q", res.DroppedIDs, res.Answer)
	}
}

// mechanics keeps the failed checks that are about what macdoc does. What the
// model said (the IDs it cited, the sizes it quoted) is for the live run to
// grade: a recording of a poor answer must still replay.
func mechanics(failed []string) []string {
	var out []string
	for _, f := range failed {
		if !slices.Contains([]string{"cites", "sizes", "must-say", "must-not-say"}, f) {
			out = append(out, f)
		}
	}
	return out
}

func caseFor(cases []eval.Case, fixture, question string) eval.Case {
	for _, c := range cases {
		if c.Fixture == fixture && strings.EqualFold(c.Question, question) {
			return c
		}
	}
	return eval.Case{}
}

// noDrift fails when macdoc did something the recording doesn't have, or
// stopped before the recording ended.
func noDrift(t *testing.T, p *eval.Player) {
	t.Helper()
	for _, m := range p.Mismatches {
		t.Error(m)
	}
	if p.Left() != 0 {
		t.Errorf("%d recorded entries were never used", p.Left())
	}
}

// schemaFits checks the result carries every required key and no other.
func schemaFits(t *testing.T, res ask.Result, required, allowed []string) {
	t.Helper()
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range required {
		if _, ok := m[k]; !ok {
			t.Errorf("the result lacks the required key %q", k)
		}
	}
	for k := range m {
		if !slices.Contains(allowed, k) {
			t.Errorf("the result has a key the schema doesn't: %q", k)
		}
	}
}
