package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/sagnik26/macdoc/internal/config"
	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/executor"
	"github.com/sagnik26/macdoc/internal/mcp"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/planner"
	"github.com/sagnik26/macdoc/internal/recipes"
	"github.com/sagnik26/macdoc/internal/store"
)

// This file is the cleaner that macdoc mcp gives its server (ADR 0025). The
// server never imports the executor; this is the only path from MCP to it.
// Plans have origin mcp, expire soon, and run only with the approval of
// macdoc's dialog: the executor checks that again for every item.

// mcpPlanTTL is how long a plan made over MCP stays valid.
const mcpPlanTTL = 15 * time.Minute

// MCPCleaner implements mcp.Cleaner.
type MCPCleaner struct {
	Home    string
	Catalog *recipes.Catalog
	Exec    executor.Native  // nil: the real one
	Now     func() time.Time // nil: time.Now
}

var _ mcp.Cleaner = (*MCPCleaner)(nil)

func (c *MCPCleaner) now() time.Time {
	if c.Now == nil {
		return time.Now()
	}
	return c.Now()
}

func (c *MCPCleaner) opp() engine.OpportunityOptions {
	return engine.OpportunityOptions{Home: c.Home, Runner: Runner, Catalog: c.Catalog, Now: c.now()}
}

// Enabled reads the MCP cleanup setting.
func (c *MCPCleaner) Enabled() (bool, error) {
	cfg, err := config.Load(c.Home)
	if err != nil {
		return false, err
	}
	return cfg.MCPWrite, nil
}

// Plan seals a plan with origin mcp. Items the planner refuses come back in
// Refused; it is not an error when nothing is left.
func (c *MCPCleaner) Plan(ctx context.Context, ids []string) (mcp.CleanPlan, error) {
	res, err := engine.CreatePlan(ctx, engine.PlanOptions{OpportunityOptions: c.opp(),
		Selector: planner.Selector{IDs: ids}, Origin: model.OriginMCP, TTL: mcpPlanTTL})
	out := mcp.CleanPlan{ID: res.Plan.ID}
	for _, r := range res.Refused {
		out.Refused = append(out.Refused, mcp.NotAllowed{ID: r.ID, Title: r.Title, Reason: r.Reason,
			WhatToDo: "Run macdoc reclaim in Terminal."})
	}
	switch {
	case errors.Is(err, planner.ErrNothing):
		out.ID = ""
		return out, nil
	case err != nil:
		return mcp.CleanPlan{}, err
	}
	for _, it := range res.Plan.Items {
		ci := mcp.CleanItem{ID: it.OpportunityID, Title: it.Title, Risk: it.Risk,
			Bytes: model.Bytes{Value: it.ExpectedBytes, Source: it.BytesSource}}
		if it.Method == model.MethodNative {
			ci.Command = slices.Clone(it.Argv)
		}
		out.Items = append(out.Items, ci)
	}
	return out, nil
}

// Clean runs a plan that Plan made. It reads the setting again, and checks
// that the plan is an mcp plan, still pending, with the same items.
func (c *MCPCleaner) Clean(ctx context.Context, p mcp.CleanPlan, keep bool) (mcp.CleanReport, error) {
	if on, err := c.Enabled(); err != nil || !on {
		return mcp.CleanReport{}, errors.New("MCP cleanup is off; nothing was changed")
	}
	res, err := engine.ShowPlan(ctx, c.opp(), p.ID)
	if err != nil {
		return mcp.CleanReport{}, err
	}
	if err := sameMCPPlan(res, p); err != nil {
		return mcp.CleanReport{}, err
	}
	st, err := store.Open(store.DefaultPath(c.Home))
	if err != nil {
		return mcp.CleanReport{}, err
	}
	defer func() { _ = st.Close() }()
	approved := executor.Approvals{}
	for _, it := range res.Plan.Items {
		approved[it.OpportunityID] = executor.Approval{Dialog: true}
	}
	rep, err := executor.Apply(ctx, executor.Config{
		Store: st, StorePath: store.DefaultPath(c.Home), Home: c.Home, Catalog: c.Catalog, Runner: Runner, Exec: c.Exec,
		Now: c.now, DeleteNow: !keep, Approval: "dialog",
		FreeSpace: func(ctx context.Context) (int64, error) { return engine.FreeSpace(ctx, Runner) },
	}, res.Plan, approved)
	if err != nil {
		return mcp.CleanReport{}, fmt.Errorf("nothing was changed: %w", err)
	}
	return cleanReport(rep), nil
}

// sameMCPPlan refuses a plan that isn't the one the person approved.
func sameMCPPlan(res engine.PlanResult, p mcp.CleanPlan) error {
	if res.Plan.Origin != model.OriginMCP {
		return errors.New("this plan wasn't made over MCP; nothing was changed")
	}
	if res.Status != planner.Pending {
		return fmt.Errorf("this plan is %s; nothing was changed", res.Status)
	}
	if len(res.Plan.Items) != len(p.Items) {
		return errors.New("this plan doesn't match what the person approved; nothing was changed")
	}
	for i, it := range res.Plan.Items {
		if it.OpportunityID != p.Items[i].ID {
			return errors.New("this plan doesn't match what the person approved; nothing was changed")
		}
	}
	return nil
}

// cleanReport turns the executor's report into the tool's result.
func cleanReport(rep executor.Report) mcp.CleanReport {
	out := mcp.CleanReport{Cleaned: []mcp.Cleaned{}, Skipped: []mcp.Skipped{}}
	for _, r := range rep.Items {
		it := r.Item
		if r.Outcome != executor.OutcomeDone {
			out.Skipped = append(out.Skipped, mcp.Skipped{ID: it.OpportunityID, Title: it.Title, Reason: r.Reason,
				WhatToDo: "Call refresh_scan, then try again, or run macdoc reclaim in Terminal."})
			continue
		}
		freed := model.Bytes{Value: it.ExpectedBytes, Source: it.BytesSource}
		if r.MovedBytes > 0 {
			freed = model.Bytes{Value: r.MovedBytes, Source: model.SourceMeasured}
		}
		c := mcp.Cleaned{ID: it.OpportunityID, Title: it.Title, Freed: freed, Deleted: r.Deleted}
		if !r.Deleted {
			c.QuarantineID = r.QuarantineID
		}
		out.Cleaned = append(out.Cleaned, c)
	}
	return out
}
