package tests

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/sagnik26/macdoc/internal/audit"
	"github.com/sagnik26/macdoc/internal/executor"
	"github.com/sagnik26/macdoc/internal/model"
)

// MCP cleanup (ADR 0025): a plan made over MCP runs only with the approval of
// macdoc's dialog. A terminal-style approval, even item by item, isn't it.
func TestMCPPlanNeedsDialogApproval(t *testing.T) {
	e := newEnv(t)
	safe := e.folder(t, "Library/Logs/A")
	p := e.planWithOrigin(t, model.OriginMCP, e.item(t, "O-mcpaaa", "user.logs", model.RiskSafe, safe))
	rep, err := executor.Apply(context.Background(), e.cfg, p, all(p))
	if err != nil || rep.Items[0].Outcome != executor.OutcomeSkipped || !exists(safe) {
		t.Fatalf("an mcp plan ran without the dialog's approval: %v %+v", err, rep.Items)
	}

	caution := e.folder(t, "Library/Logs/B")
	p = e.planWithOrigin(t, model.OriginMCP, e.item(t, "O-mcpbbb", "user.logs", model.RiskCaution, caution))
	e.cfg.Approval = "dialog"
	rep, err = executor.Apply(context.Background(), e.cfg, p, executor.Approvals{"O-mcpbbb": {Dialog: true}})
	if err != nil || rep.Items[0].Outcome != executor.OutcomeDone || exists(caution) {
		t.Fatalf("an approved mcp plan didn't run: %v %+v", err, rep.Items)
	}
	var started *audit.Record
	for _, r := range e.events(t) {
		if r.Event == audit.Started && r.Plan == p.ID {
			started = &r
		}
	}
	if started == nil || started.Origin != string(model.OriginMCP) || started.Approval != "dialog" {
		t.Errorf("the audit log doesn't record the mcp origin and the dialog: %+v", started)
	}
}

// Even with the dialog's approval, an mcp plan never runs a RISKY item or a
// sweep, and never with administrator rights.
func TestMCPPlanRefusesRiskyAndPrivileged(t *testing.T) {
	e := newEnv(t)
	withTools(t, "brew")
	risky := e.folder(t, "Library/Logs/C")
	docs := filepath.Join(e.home, "Documents")
	write(t, filepath.Join(docs, ".DS_Store"))
	native := e.native(t, "O-mcpddd", "brew.cleanup", model.RiskSafe, "brew", "cleanup", "--prune=all")
	// A sweep in an mcp plan: the whole plan is refused before anything runs.
	sweep := e.planWithOrigin(t, model.OriginMCP, e.sweepItem(t, "O-mcpeee", docs))
	if _, err := executor.Apply(context.Background(), e.cfg, sweep, executor.Approvals{"O-mcpeee": {Dialog: true}}); err == nil {
		t.Error("an mcp plan with a sweep was accepted")
	}

	p := e.planWithOrigin(t, model.OriginMCP,
		e.item(t, "O-mcpccc", "user.logs", model.RiskRisky, risky),
		native,
	)
	approved := executor.Approvals{}
	for _, it := range p.Items {
		approved[it.OpportunityID] = executor.Approval{Dialog: true, Individually: true}
	}
	rep, err := executor.Apply(context.Background(), e.cfg, p, approved)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]executor.Outcome{}
	for _, r := range rep.Items {
		got[r.Item.OpportunityID] = r.Outcome
	}
	if got["O-mcpccc"] != executor.OutcomeSkipped {
		t.Errorf("a RISKY item ran from an mcp plan: %v", got)
	}
	if got["O-mcpddd"] != executor.OutcomeDone || len(e.exec.calls) != 1 {
		t.Errorf("an approved SAFE native command didn't run: %v, %d calls", got, len(e.exec.calls))
	}
	if !exists(risky) || !exists(filepath.Join(docs, ".DS_Store")) {
		t.Error("a RISKY folder or a .DS_Store file was removed")
	}
}
