package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/cli"
	"github.com/sagnik26/macdoc/internal/engine"
)

// scriptedAnswerer stands in for the on-device model.
type scriptedAnswerer struct {
	unavailable string
	reply       func(ask.Request) ask.Reply
	asked       int
}

func (s *scriptedAnswerer) Available(context.Context) error {
	if s.unavailable != "" {
		return &ask.UnavailableError{Reason: s.unavailable}
	}
	return nil
}

func (s *scriptedAnswerer) Answer(_ context.Context, r ask.Request) (ask.Reply, error) {
	s.asked++
	return s.reply(r), nil
}

func useAnswerer(t *testing.T, a ask.Answerer) {
	t.Helper()
	old := cli.NewAnswerer
	cli.NewAnswerer = func() ask.Answerer { return a }
	t.Cleanup(func() { cli.NewAnswerer = old })
}

// firstID is the ID of a suggestion macdoc really has in the fixture.
func firstID(t *testing.T) string {
	t.Helper()
	out, err := run(t, "reclaim", "--all", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var env struct {
		Data engine.OpportunityResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil || len(env.Data.Opportunities) == 0 {
		t.Fatalf("no suggestions in the fixture: %v\n%s", err, out)
	}
	return env.Data.Opportunities[0].ID
}

func TestAskJSONShapeAndDroppedIDs(t *testing.T) {
	cliFixture(t)
	id := firstID(t)
	a := &scriptedAnswerer{reply: func(ask.Request) ask.Reply {
		return ask.Reply{Answer: "Start with " + id + " and O-zzzzz2, see /Users/me/Library.", SuggestionIDs: []string{id, "O-nope234"},
			ToolsUsed: []string{"vitals_memory"}}
	}}
	useAnswerer(t, a)

	out, err := run(t, "ask", "why is my Mac full", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if env["command"] != "ask" {
		t.Errorf("command = %v", env["command"])
	}
	b, err := os.ReadFile(schemaFile("ask"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(b, &schema); err != nil {
		t.Fatal(err)
	}
	if errs := validate(schema, schema, env, "$"); len(errs) > 0 {
		t.Errorf("output doesn't match schema/ask.json:\n  %s", strings.Join(errs, "\n  "))
	}
	data := env["data"].(map[string]any)
	sugg := data["suggestions"].([]any)
	if len(sugg) != 1 || sugg[0].(map[string]any)["id"] != id {
		t.Errorf("suggestions = %v, want only %s", sugg, id)
	}
	if used := data["tools_used"].([]any); len(used) != 1 || used[0] != "vitals_memory" {
		t.Errorf("tools_used = %v", used)
	}
	if data["dropped_ids"] != float64(2) || data["available"] != true {
		t.Errorf("data = %v", data)
	}
	answer := data["answer"].(string)
	if strings.Contains(answer, "zzzzz2") || strings.Contains(answer, "/Users") {
		t.Errorf("answer = %q", answer)
	}
}

func TestAskTextOutput(t *testing.T) {
	cliFixture(t)
	id := firstID(t)
	var offered []string
	useAnswerer(t, &scriptedAnswerer{reply: func(r ask.Request) ask.Reply {
		for _, tool := range r.Tools {
			offered = append(offered, tool.Name)
		}
		return ask.Reply{Answer: "Biggest is " + id + ".", SuggestionIDs: []string{id}, ToolsUsed: []string{"growth_history"}}
	}})
	out, err := run(t, "ask", "is my Mac doing ok")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(offered, ",") != "list_projects,vitals_memory,growth_history" {
		t.Errorf("tools offered to the model = %v", offered)
	}
	mustContain(t, out, "Biggest is "+id, "Looked up: growth_history", "Suggestions it points to", "Nothing has been changed", "macdoc reclaim")
}

func TestAskModelUnavailable(t *testing.T) {
	cliFixture(t)
	a := &scriptedAnswerer{unavailable: "Apple Intelligence is turned off", reply: func(ask.Request) ask.Reply { return ask.Reply{} }}
	useAnswerer(t, a)

	out, err := run(t, "ask", "why is my Mac full")
	var ee *cli.ExitError
	if !errors.As(err, &ee) || ee.Code != ask.ExitUnavailable || ask.ExitUnavailable != 3 {
		t.Fatalf("err = %v, want exit code 3", err)
	}
	if !strings.Contains(ee.Msg, "Apple Intelligence is turned off") || a.asked != 0 {
		t.Errorf("msg = %q, asked = %d", ee.Msg, a.asked)
	}
	_ = out

	out, err = run(t, "ask", "why is my Mac full", "--json")
	if !errors.As(err, &ee) || ee.Code != 3 {
		t.Fatalf("--json: err = %v", err)
	}
	var env struct {
		Data ask.Result `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("--json prints nothing usable: %v\n%s", err, out)
	}
	if env.Data.Available || env.Data.Reason == "" || env.Data.Answer != "" {
		t.Errorf("data = %+v", env.Data)
	}
	var generic map[string]any
	_ = json.Unmarshal([]byte(out), &generic)
	b, _ := os.ReadFile(schemaFile("ask"))
	var schema map[string]any
	_ = json.Unmarshal(b, &schema)
	if errs := validate(schema, schema, generic, "$"); len(errs) > 0 {
		t.Errorf("unavailable output doesn't match the schema: %v", errs)
	}
}

func TestAskNeedsAQuestionAndAScan(t *testing.T) {
	cliFixture(t)
	useAnswerer(t, &scriptedAnswerer{reply: func(ask.Request) ask.Reply { return ask.Reply{} }})
	if _, err := run(t, "ask"); err == nil {
		t.Error("ask with no question succeeded")
	}
	if _, err := run(t, "ask", "   "); err == nil {
		t.Error("ask with a blank question succeeded")
	}
	if _, err := run(t, "ask", "a", "b"); err == nil {
		t.Error("ask with two arguments succeeded")
	}
}

// ask never changes the Mac: the fixture tree is the same after it.
func TestAskChangesNothing(t *testing.T) {
	home := cliFixture(t)
	id := firstID(t)
	snapshot := func() string {
		var b bytes.Buffer
		_ = filepath.WalkDir(home, func(p string, d os.DirEntry, _ error) error {
			if strings.Contains(p, ".macdoc") || strings.HasSuffix(p, ".db") || strings.Contains(p, "-wal") || strings.Contains(p, "-shm") {
				return nil // macdoc's own store is opened by every read
			}
			b.WriteString(p + "\n")
			return nil
		})
		return b.String()
	}
	before := snapshot()
	useAnswerer(t, &scriptedAnswerer{reply: func(ask.Request) ask.Reply {
		return ask.Reply{Answer: "Delete " + id + " now", SuggestionIDs: []string{id}}
	}})
	if _, err := run(t, "ask", "clean everything"); err != nil {
		t.Fatal(err)
	}
	if after := snapshot(); after != before {
		t.Errorf("ask changed the tree:\n%s\n---\n%s", before, after)
	}
}
