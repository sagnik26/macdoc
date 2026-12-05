package tests

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sagnik26/macdoc/internal/mcp"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/platform"
)

// MCP cleanup (ADR 0025). These tests use a fake cleaner: this package never
// reaches the executor. internal/cli/tests and internal/executor/tests cover
// the real path.

// fakeCleaner records what the server asked it to do.
type fakeCleaner struct {
	mu      sync.Mutex
	on      bool
	planned [][]string
	cleaned []bool // keep, per Clean call
}

func (c *fakeCleaner) set(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.on = on
}

func (c *fakeCleaner) Enabled() (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.on, nil
}

func (c *fakeCleaner) Plan(_ context.Context, ids []string) (mcp.CleanPlan, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.planned = append(c.planned, ids)
	p := mcp.CleanPlan{ID: "P-TEST"}
	for _, id := range ids {
		p.Items = append(p.Items, mcp.CleanItem{ID: id, Title: "item " + id, Risk: model.RiskSafe,
			Bytes: model.Bytes{Value: gb, Source: model.SourceMeasured}})
	}
	return p, nil
}

func (c *fakeCleaner) Clean(_ context.Context, p mcp.CleanPlan, keep bool) (mcp.CleanReport, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cleaned = append(c.cleaned, keep)
	rep := mcp.CleanReport{}
	for _, it := range p.Items {
		rep.Cleaned = append(rep.Cleaned, mcp.Cleaned{ID: it.ID, Title: it.Title, Freed: it.Bytes, QuarantineID: "Q-TEST"})
	}
	return rep, nil
}

func (c *fakeCleaner) calls() (plans, cleans int, keeps []bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.planned), len(c.cleaned), slices.Clone(c.cleaned)
}

// dialog is a fake client dialog: it answers with action and, on accept,
// the after choice, and keeps the message it was shown.
type dialog struct {
	mu     sync.Mutex
	action string
	after  string
	shown  []string
	delay  time.Duration // answer this late
}

func (d *dialog) handle(ctx context.Context, req *sdk.ElicitRequest) (*sdk.ElicitResult, error) {
	d.mu.Lock()
	d.shown = append(d.shown, req.Params.Message)
	d.mu.Unlock()
	select {
	case <-time.After(d.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	res := &sdk.ElicitResult{Action: d.action}
	if d.action == "accept" {
		res.Content = map[string]any{"after": d.after}
	}
	return res, nil
}

func (d *dialog) messages() []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.shown)
}

// connectClean serves home with a cleaner to a client that shows dlg (nil:
// a client without dialog support).
func connectClean(t *testing.T, home string, cl *fakeCleaner, dlg *dialog) *fixture {
	t.Helper()
	srv := mcp.New(mcp.Options{Home: home, Runner: &platform.Fake{}, Catalog: testCatalog(), Version: "test",
		ScanRoot: filepath.Join(home, "code"), Cleaner: cl, CleanPoll: 10 * time.Millisecond, DialogWait: 200 * time.Millisecond})
	ct, st := sdk.NewInMemoryTransports()
	ctx := context.Background()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	opts := &sdk.ClientOptions{}
	if dlg != nil {
		opts.ElicitationHandler = dlg.handle
	}
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "test", Version: "1"}, opts).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	return &fixture{home: home, cs: cs}
}

func toolNames(t *testing.T, f *fixture) []string {
	t.Helper()
	res, err := f.cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	return names
}

// opportunityIDs maps each test suggestion's recipe to its ID.
func opportunityIDs(t *testing.T, f *fixture) map[string]string {
	t.Helper()
	out, errText := f.call(t, "list_opportunities", nil)
	if errText != "" {
		t.Fatal(errText)
	}
	ids := map[string]string{}
	for _, o := range asSlice(out["data"].(map[string]any)["opportunities"]) {
		op := o.(map[string]any)
		ids[op["recipe_id"].(string)] = op["id"].(string)
	}
	return ids
}

func notAllowedReasons(out map[string]any) map[string]string {
	got := map[string]string{}
	for _, n := range asSlice(out["data"].(map[string]any)["not_allowed_over_mcp"]) {
		m := n.(map[string]any)
		got[m["id"].(string)] = m["reason"].(string)
	}
	return got
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for range 200 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timed out")
}

// With MCP cleanup on, the list is the read-only tools plus
// clean_opportunities; the tool comes and goes with the setting.
func TestToolListWithMCPCleanup(t *testing.T) {
	base := newFixture(t)
	readOnly := toolNames(t, base)
	if slices.Contains(readOnly, mcp.CleanToolName) {
		t.Fatal("without a cleaner the server must only read")
	}
	cl := &fakeCleaner{on: true}
	f := connectClean(t, base.home, cl, &dialog{action: "accept", after: "keep"})
	want := slices.Sorted(slices.Values(append(slices.Clone(readOnly), mcp.CleanToolName)))
	if got := toolNames(t, f); !slices.Equal(got, want) {
		t.Fatalf("tools with MCP cleanup on: %v, want %v", got, want)
	}
	var names []string
	for _, ti := range mcp.ToolList() {
		names = append(names, ti.Name)
	}
	if slices.Sort(names); !slices.Equal(names, want) {
		t.Errorf("mcp.ToolList %v doesn't match the server's tools %v", names, want)
	}

	cl.set(false)
	waitFor(t, func() bool { return !slices.Contains(toolNames(t, f), mcp.CleanToolName) })
	cl.set(true)
	waitFor(t, func() bool { return slices.Contains(toolNames(t, f), mcp.CleanToolName) })
}

// Every kind Claude can't clean is refused with the ADR's reason, and none
// of it reaches the cleaner.
func TestCleanRefusals(t *testing.T) {
	for _, c := range []struct {
		op   model.Opportunity
		want mcp.Refusal
	}{
		{model.Opportunity{Risk: model.RiskRisky, Method: model.MethodQuarantine, RecipeID: "xcode.archives"}, mcp.RefuseRisky},
		{model.Opportunity{Risk: model.RiskRisky, Method: model.MethodQuarantine, RecipeID: "apps.system_bundle"}, mcp.RefuseApp},
		{model.Opportunity{Risk: model.RiskSafe, Method: model.MethodQuarantine, RecipeID: "retire.program"}, mcp.RefuseApp},
		{model.Opportunity{Risk: model.RiskAdvise, Method: model.MethodAdvise}, mcp.RefuseAdvise},
		{model.Opportunity{Risk: model.RiskCaution, Method: model.MethodSystem, RecipeID: "system.caches"}, mcp.RefuseSystem},
		{model.Opportunity{Risk: model.RiskCaution, Method: model.MethodSweep, RecipeID: "system.ds_store"}, mcp.RefuseSweep},
	} {
		if got, no := mcp.WhyNot(c.op); !no || got != c.want {
			t.Errorf("%+v: got %v (%v), want %v", c.op, got, no, c.want)
		}
	}
	for _, ok := range []model.Opportunity{
		{Risk: model.RiskSafe, Method: model.MethodQuarantine},
		{Risk: model.RiskCaution, Method: model.MethodNative},
	} {
		if r, no := mcp.WhyNot(ok); no {
			t.Errorf("%+v should be allowed, got %v", ok, r)
		}
	}

	base := newFixture(t)
	cl := &fakeCleaner{on: true}
	f := connectClean(t, base.home, cl, &dialog{action: "accept", after: "keep"})
	ids := opportunityIDs(t, f)
	out, errText := f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{ids["ios.backup"], "O-zzzzzz", "~/code/app"}})
	if errText != "" {
		t.Fatal(errText)
	}
	got := notAllowedReasons(out)
	if got[ids["ios.backup"]] != mcp.RefuseAdvise.Reason || got["O-zzzzzz"] != mcp.RefuseUnknown.Reason || got["~/code/app"] != mcp.RefusePath.Reason {
		t.Errorf("refusals: %v", got)
	}
	if plans, cleans, _ := cl.calls(); plans != 0 || cleans != 0 {
		t.Errorf("refused items reached the cleaner: %d plans, %d cleans", plans, cleans)
	}

	cl.set(false)
	out, _ = f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{ids["npm.cache"]}})
	if got := notAllowedReasons(out); got[ids["npm.cache"]] != mcp.RefuseOff.Reason {
		t.Errorf("with MCP cleanup off: %v", got)
	}
	if _, cleans, _ := cl.calls(); cleans != 0 {
		t.Error("MCP cleanup off, but the cleaner ran")
	}
}

// Nothing is cleaned without the person's answer in macdoc's dialog.
func TestCleanNeedsTheDialog(t *testing.T) {
	base := newFixture(t)

	// A client that can't show the dialog: refused.
	cl := &fakeCleaner{on: true}
	f := connectClean(t, base.home, cl, nil)
	ids := opportunityIDs(t, f)
	safe := ids["npm.cache"]
	out, _ := f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{safe}})
	if got := notAllowedReasons(out); got[safe] != mcp.RefuseNoDialog.Reason {
		t.Errorf("no dialog: %v", got)
	}

	// Cancel, then the same IDs again at once: not asked again.
	dlg := &dialog{action: "decline"}
	f = connectClean(t, base.home, cl, dlg)
	out, _ = f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{safe}})
	if got := notAllowedReasons(out); got[safe] != mcp.RefuseCancelled.Reason {
		t.Errorf("canceled: %v", got)
	}
	out, _ = f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{safe}})
	note, _ := out["data"].(map[string]any)["note"].(string)
	if !strings.Contains(note, "canceled") || len(dlg.messages()) != 1 {
		t.Errorf("asked again right after a cancel: %d dialogs, note %q", len(dlg.messages()), note)
	}

	// An answer that comes too late changes nothing.
	f = connectClean(t, base.home, cl, &dialog{action: "accept", after: "keep", delay: 300 * time.Millisecond})
	if _, errText := f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{ids["node.nm"]}}); !strings.Contains(errText, "no longer valid") {
		t.Errorf("late answer: %q", errText)
	}
	if _, cleans, _ := cl.calls(); cleans != 0 {
		t.Fatalf("cleaned without approval: %d", cleans)
	}

	// Clean, delete now: the cleaner runs once, with keep false, and the
	// dialog showed the item and the refused one.
	dlg = &dialog{action: "accept", after: "delete"}
	f = connectClean(t, base.home, cl, dlg)
	out, errText := f.call(t, mcp.CleanToolName, map[string]any{"ids": []string{ids["node.nm"], ids["ios.backup"]}})
	if errText != "" {
		t.Fatal(errText)
	}
	if _, cleans, keeps := cl.calls(); cleans != 1 || keeps[0] {
		t.Errorf("approved delete: %d cleans, keep %v", cleans, keeps)
	}
	if n := len(asSlice(out["data"].(map[string]any)["cleaned"])); n != 1 {
		t.Errorf("cleaned %d items, want 1", n)
	}
	msg := dlg.messages()[0]
	for _, want := range []string{"Clean 1 item", "Not cleaned here", mcp.RefuseAdvise.Reason, "keep moved items in quarantine"} {
		if !strings.Contains(msg, want) {
			t.Errorf("dialog text lacks %q:\n%s", want, msg)
		}
	}
	if strings.ContainsRune(msg, '\x1b') || strings.ContainsRune(msg, '\u202e') {
		t.Errorf("dialog text carries escape or bidi characters:\n%q", msg)
	}
}

// list_opportunities says, per item, if Claude can clean it over MCP.
func TestListShowsMCPCleanup(t *testing.T) {
	base := newFixture(t)
	f := connectClean(t, base.home, &fakeCleaner{on: true}, &dialog{action: "accept"})
	out, _ := f.call(t, "list_opportunities", nil)
	for _, o := range asSlice(out["data"].(map[string]any)["opportunities"]) {
		op := o.(map[string]any)
		advise := op["risk"] == string(model.RiskAdvise)
		if op["mcp_clean"] == advise {
			t.Errorf("%s: mcp_clean %v", op["recipe_id"], op["mcp_clean"])
		}
		if advise && op["how_to_clean"] != mcp.RefuseAdvise.WhatToDo {
			t.Errorf("%s: how_to_clean %v", op["recipe_id"], op["how_to_clean"])
		}
	}
	out, _ = base.call(t, "list_opportunities", nil)
	for _, o := range asSlice(out["data"].(map[string]any)["opportunities"]) {
		if op := o.(map[string]any); op["mcp_clean"] != false {
			t.Errorf("without MCP cleanup, %s says mcp_clean %v", op["recipe_id"], op["mcp_clean"])
		}
	}
}

// A call with a made-up approval token, or an answer with no dialog behind
// it, changes nothing.
func TestCleanRefusesForgedApproval(t *testing.T) {
	base := newFixture(t)
	cl := &fakeCleaner{on: true}
	f := connectClean(t, base.home, cl, &dialog{action: "accept", after: "keep"})
	ids := opportunityIDs(t, f)
	res, err := f.cs.CallTool(context.Background(), &sdk.CallToolParams{Name: mcp.CleanToolName,
		Arguments:      map[string]any{"ids": []string{ids["npm.cache"]}},
		RequestState:   "0123456789abcdef0123456789abcdef",
		InputResponses: sdk.InputResponseMap{"approve": &sdk.ElicitResult{Action: "accept", Content: map[string]any{"after": "delete"}}}})
	if err != nil {
		t.Fatal(err)
	}
	if !res.IsError {
		t.Error("a forged approval token was accepted")
	}
	if plans, cleans, _ := cl.calls(); plans != 0 || cleans != 0 {
		t.Errorf("forged approval reached the cleaner: %d plans, %d cleans", plans, cleans)
	}
}
