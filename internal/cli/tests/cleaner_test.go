package tests

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/cli"
	"github.com/sagnik26/macdoc/internal/mcp"
	"github.com/sagnik26/macdoc/internal/model"
)

// The real MCP cleaner (ADR 0025), in the sandbox: it runs only an mcp plan
// that matches what the person approved, only while MCP cleanup is on, and
// keeps moved items in quarantine when asked to.
func TestMCPCleanerRunsOnlyTheApprovedPlan(t *testing.T) {
	e := newApplyEnv(t)
	cl := &cli.MCPCleaner{Home: e.Home, Catalog: e.cat, Now: func() time.Time { return applyNow.Add(time.Minute) }}
	ctx := context.Background()
	logs := e.folder(t, "Library/Logs/Acme")
	p := e.Plan(t, model.OriginMCP, e.item(t, "O-mcpcl1", "user.logs", model.RiskSafe, logs))
	approved := mcp.CleanPlan{ID: p.ID, Items: []mcp.CleanItem{{ID: "O-mcpcl1"}}}

	// MCP cleanup off: nothing runs.
	if _, err := cl.Clean(ctx, approved, true); err == nil || !exists(logs) {
		t.Fatalf("cleaned with MCP cleanup off: %v", err)
	}
	if err := cli.SetMCPWrite(e.Home, true); err != nil {
		t.Fatal(err)
	}

	// Not what the person approved: nothing runs.
	if _, err := cl.Clean(ctx, mcp.CleanPlan{ID: p.ID, Items: []mcp.CleanItem{{ID: "O-other1"}}}, true); err == nil || !exists(logs) {
		t.Fatalf("cleaned a plan that doesn't match the approval: %v", err)
	}
	// A plan made at the command line: nothing runs.
	other := e.folder(t, "Library/Logs/Other")
	cliPlan := e.Plan(t, model.OriginCLI, e.item(t, "O-mcpcl2", "user.logs", model.RiskSafe, other))
	if _, err := cl.Clean(ctx, mcp.CleanPlan{ID: cliPlan.ID, Items: []mcp.CleanItem{{ID: "O-mcpcl2"}}}, true); err == nil || !exists(other) {
		t.Fatalf("cleaned a plan that wasn't made over MCP: %v", err)
	}

	rep, err := cl.Clean(ctx, approved, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Cleaned) != 1 || rep.Cleaned[0].QuarantineID == "" || rep.Cleaned[0].Deleted || exists(logs) {
		t.Fatalf("approved keep: %+v, folder still there %v", rep, exists(logs))
	}
	// The same plan again: it was used.
	if _, err := cl.Clean(ctx, approved, true); err == nil {
		t.Error("an mcp plan ran twice")
	}
}

func exists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}
