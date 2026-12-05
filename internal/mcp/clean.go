package mcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/planner"
)

// This file is MCP cleanup (ADR 0025). While the person has it on, the
// server offers clean_opportunities. A cleanup runs only after the person
// approves macdoc's dialog in the client (MCP form elicitation); Claude never
// answers it. This package never imports the executor: the Cleaner that
// internal/cli gives the server is the only way anything changes.

// CleanToolName is the one tool that changes the Mac. It exists only while
// MCP cleanup is on.
const CleanToolName = "clean_opportunities"

const (
	maxCleanIDs   = 50
	dialogWait    = 3 * time.Minute // an answer later than this changes nothing
	declinedWait  = 2 * time.Minute // after a cancel, don't ask about the same IDs again
	cleanPollWait = 2 * time.Second // how often the setting is read again
)

// Cleaner is what internal/cli gives the server for MCP cleanup.
type Cleaner interface {
	// Enabled reads the MCP cleanup setting again.
	Enabled() (bool, error)
	// Plan seals a plan with origin mcp for these opportunity IDs.
	Plan(ctx context.Context, ids []string) (CleanPlan, error)
	// Clean runs a plan that Plan made, after the person approved it.
	// keep keeps moved items in quarantine instead of deleting them.
	Clean(ctx context.Context, plan CleanPlan, keep bool) (CleanReport, error)
}

// CleanPlan is a sealed plan made over MCP.
type CleanPlan struct {
	ID      string       `json:"plan_id"`
	Items   []CleanItem  `json:"items"`
	Refused []NotAllowed `json:"refused,omitempty"`
}

// CleanItem is one item of a CleanPlan.
type CleanItem struct {
	ID      string      `json:"id"`
	Title   string      `json:"title"`
	Risk    model.Risk  `json:"risk"`
	Command []string    `json:"command,omitempty"` // a native command; empty for a move
	Bytes   model.Bytes `json:"bytes"`
}

// NotAllowed is an item Claude can't clean, with the reason and what to do.
type NotAllowed struct {
	ID       string `json:"id"`
	Title    string `json:"title,omitempty"`
	Reason   string `json:"reason"`
	WhatToDo string `json:"what_to_do"`
}

// CleanReport is what a cleanup did.
type CleanReport struct {
	Cleaned []Cleaned `json:"cleaned"`
	Skipped []Skipped `json:"skipped"`
}

// Cleaned is an item that was cleaned.
type Cleaned struct {
	ID           string      `json:"id"`
	Title        string      `json:"title"`
	Freed        model.Bytes `json:"freed"`
	QuarantineID string      `json:"quarantine_id,omitempty"` // restorable with macdoc quarantine restore
	Deleted      bool        `json:"deleted,omitempty"`
}

// Skipped is an item the executor did not clean.
type Skipped struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Reason   string `json:"reason"`
	WhatToDo string `json:"what_to_do"`
}

// Refusal is why Claude can't clean an item, and what the person can do.
type Refusal struct {
	Reason   string
	WhatToDo string
}

// The refusals, with the texts of ADR 0025.
var (
	RefuseRisky     = Refusal{"You must approve this at a terminal.", "Run macdoc reclaim in Terminal."}
	RefuseApp       = Refusal{"Claude cannot remove apps.", "Run macdoc retire in Terminal."}
	RefuseAdvise    = Refusal{"macdoc cannot remove this item.", "Do the steps from explain_opportunity."}
	RefuseSystem    = Refusal{"This item needs your admin password.", "Run macdoc reclaim in Terminal."}
	RefuseSweep     = Refusal{"Claude cannot run this sweep.", "Run macdoc reclaim in Terminal."}
	RefuseOff       = Refusal{"MCP cleanup is off.", "Turn it on in the macdoc dashboard or with macdoc config mcp-write on."}
	RefuseNoDialog  = Refusal{"This app cannot show the macdoc dialog.", "Run macdoc reclaim in Terminal."}
	RefuseCancelled = Refusal{"You canceled the cleanup. Nothing changed.", "None."}
	RefuseUnknown   = Refusal{"This ID is not in the last scan.", "Call list_opportunities again."}
	RefusePath      = Refusal{"macdoc accepts IDs only, never a path.", "Use an ID from list_opportunities."}
)

// WhyNot says why Claude can't clean op over MCP; ok is false when it can.
// It doesn't read the setting.
func WhyNot(op model.Opportunity) (Refusal, bool) {
	switch {
	case op.Method == model.MethodAdvise || op.Risk == model.RiskAdvise:
		return RefuseAdvise, true
	case op.Method == model.MethodSystem:
		return RefuseSystem, true
	case op.Method == model.MethodSweep:
		return RefuseSweep, true
	case strings.HasPrefix(op.RecipeID, "apps.") || strings.HasPrefix(op.RecipeID, "retire."):
		return RefuseApp, true
	case op.Risk != model.RiskSafe && op.Risk != model.RiskCaution,
		op.Method != model.MethodQuarantine && op.Method != model.MethodNative:
		return RefuseRisky, true
	}
	return Refusal{}, false
}

type cleanIn struct {
	IDs []string `json:"ids" jsonschema:"opportunity IDs from list_opportunities, such as O-ab12cd (SAFE or CAUTION only)"`
}

var trueP = func() *bool { b := true; return &b }()

var cleanTool = &sdk.Tool{
	Name: CleanToolName,
	Annotations: &sdk.ToolAnnotations{DestructiveHint: trueP, OpenWorldHint: falseP,
		Title: "Clean SAFE and CAUTION items after the person approves"},
	Description: "Cleans SAFE and CAUTION suggestions by ID. It exists only while the person has MCP cleanup on. " +
		"Before anything changes, macdoc shows the person a dialog: they approve or cancel, and choose to keep moved items in quarantine or delete them. " +
		"You never answer the dialog. Items that Claude can't clean come back in not_allowed_over_mcp with the reason and what the person can do: relay it." + UntrustedHint,
}

// cleanState is the state of MCP cleanup that the server keeps.
type cleanState struct {
	on       bool
	declined map[string]time.Time    // sorted IDs → when the person canceled
	pending  map[string]pendingClean // token → plan waiting for the answer
}

// syncCleanTool adds or removes clean_opportunities to match the setting.
// The SDK tells connected clients that the tool list changed.
func (s *Server) syncCleanTool(srv *sdk.Server) {
	on := false
	if s.o.Cleaner != nil {
		on, _ = s.o.Cleaner.Enabled() // an unreadable settings file means off
	}
	s.mu.Lock()
	changed := on != s.clean.on
	s.clean.on = on
	s.mu.Unlock()
	switch {
	case !changed:
	case on:
		sdk.AddTool(srv, cleanTool, s.cleanHandler)
	default:
		srv.RemoveTools(CleanToolName)
	}
}

// watchCleanup reads the setting again every few seconds until ctx ends.
func (s *Server) watchCleanup(ctx context.Context, srv *sdk.Server) {
	wait := s.o.CleanPoll
	if wait <= 0 {
		wait = cleanPollWait
	}
	t := time.NewTicker(wait)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.syncCleanTool(srv)
		}
	}
}

// cleanStatus is what list_opportunities and explain_opportunity say about
// cleaning op over MCP.
func (s *Server) cleanStatus(op model.Opportunity) (bool, Refusal) {
	if r, no := WhyNot(op); no {
		return false, r
	}
	s.mu.Lock()
	on := s.clean.on
	s.mu.Unlock()
	if !on {
		return false, RefuseOff
	}
	return true, Refusal{}
}

func (s *Server) cleanHandler(ctx context.Context, req *sdk.CallToolRequest, in cleanIn) (*sdk.CallToolResult, any, error) {
	if req != nil && req.Params != nil && req.Params.RequestState != "" {
		return s.cleanAnswered(ctx, req)
	}
	if len(in.IDs) == 0 {
		return toolError(errors.New("give one or more opportunity IDs from list_opportunities"))
	}
	if len(in.IDs) > maxCleanIDs {
		return toolError(fmt.Errorf("give at most %d IDs in one call", maxCleanIDs))
	}
	if on, err := s.o.Cleaner.Enabled(); err != nil || !on {
		return cleanResult(nil, refuseAll(in.IDs, RefuseOff), "")
	}
	res, err := engine.Opportunities(ctx, s.opp())
	if err != nil {
		return toolError(err)
	}
	allowed, notAllowed := sortIDs(in.IDs, res.Opportunities)
	if len(allowed) == 0 {
		return cleanResult(nil, notAllowed, "")
	}
	if !canAsk(req) {
		return cleanResult(nil, append(refuseAll(allowed, RefuseNoDialog), notAllowed...), "")
	}
	key := strings.Join(slices.Sorted(slices.Values(allowed)), ",")
	if s.recentlyDeclined(key) {
		return cleanResult(nil, append(refuseAll(allowed, RefuseCancelled), notAllowed...),
			"The person canceled this cleanup a short time ago. Do not ask again unless they tell you to.")
	}
	plan, err := s.o.Cleaner.Plan(ctx, allowed)
	if err != nil {
		return toolError(err)
	}
	notAllowed = append(notAllowed, plan.Refused...)
	if len(plan.Items) == 0 {
		return cleanResult(nil, notAllowed, "")
	}
	// The dialog: the client shows it to the person and calls again with
	// their answer and this one-time token (MCP multi round-trip, SEP-2322;
	// the SDK asks older clients directly).
	token := s.addPending(pendingClean{plan: plan, key: key, allowed: allowed, notAllowed: notAllowed})
	return &sdk.CallToolResult{
		InputRequests: sdk.InputRequestMap{dialogID: &sdk.ElicitParams{Mode: "form",
			Message: DialogText(plan, notAllowed), RequestedSchema: afterSchema}},
		RequestState: token,
	}, nil, nil
}

// dialogID names macdoc's dialog in the input requests.
const dialogID = "approve"

// pendingClean is a sealed plan waiting for the person's answer.
type pendingClean struct {
	plan       CleanPlan
	key        string
	allowed    []string
	notAllowed []NotAllowed
	asked      time.Time
}

// addPending keeps p until the answer comes back, and returns its token.
func (s *Server) addPending(p pendingClean) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clean.pending == nil {
		s.clean.pending = map[string]pendingClean{}
	}
	p.asked = s.o.Now()
	token := newToken()
	s.clean.pending[token] = p
	return token
}

// takePending returns and forgets the plan of token: each token works once.
func (s *Server) takePending(token string) (pendingClean, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.clean.pending[token]
	delete(s.clean.pending, token)
	return p, ok
}

// cleanAnswered is the second call: the person's answer to the dialog.
func (s *Server) cleanAnswered(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, any, error) {
	p, ok := s.takePending(req.Params.RequestState)
	wait := s.o.DialogWait
	if wait <= 0 {
		wait = dialogWait
	}
	if !ok || s.o.Now().Sub(p.asked) > wait {
		return toolError(errors.New("this approval is no longer valid; nothing was changed. Call clean_opportunities again if the person still wants it"))
	}
	keep, approved := answer(req.Params.InputResponses)
	if !approved {
		s.markDeclined(p.key)
		return cleanResult(nil, append(refuseAll(p.allowed, RefuseCancelled), p.notAllowed...), "")
	}
	if on, err := s.o.Cleaner.Enabled(); err != nil || !on {
		return cleanResult(nil, append(refuseAll(p.allowed, RefuseOff), p.notAllowed...), "")
	}
	rep, err := s.o.Cleaner.Clean(ctx, p.plan, keep)
	if err != nil {
		return toolError(err)
	}
	note := "Moved items are in macdoc's quarantine. The person can restore one with macdoc quarantine restore <quarantine_id>."
	if !keep {
		note = "The person chose to delete now. Deleted items cannot be restored."
	}
	return cleanResult(&rep, p.notAllowed, note)
}

// answer reads the dialog's answer. approved is true only when the person
// selected Clean; keep is false only when they chose to delete now.
func answer(responses sdk.InputResponseMap) (keep, approved bool) {
	res, ok := responses[dialogID].(*sdk.ElicitResult)
	if !ok || res == nil || res.Action != "accept" {
		return false, false
	}
	after, _ := res.Content["after"].(string)
	return after != "delete", true
}

// newToken is a random one-time token for a pending plan.
func newToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// sortIDs splits the requested IDs into those Claude can clean and the rest.
func sortIDs(ids []string, ops []model.Opportunity) (allowed []string, notAllowed []NotAllowed) {
	byID := make(map[string]model.Opportunity, len(ops))
	for _, op := range ops {
		byID[op.ID] = op
	}
	seen := map[string]bool{}
	for _, raw := range ids {
		if strings.ContainsAny(raw, `/\~`) {
			notAllowed = append(notAllowed, refuse(raw, "", RefusePath))
			continue
		}
		id, ok := planner.Normalize(raw)
		op, found := byID[id]
		switch {
		case !ok || !found:
			notAllowed = append(notAllowed, refuse(raw, "", RefuseUnknown))
		case seen[id]:
		default:
			seen[id] = true
			if r, no := WhyNot(op); no {
				notAllowed = append(notAllowed, refuse(id, op.Title, r))
				continue
			}
			allowed = append(allowed, id)
		}
	}
	return allowed, notAllowed
}

func refuse(id, title string, r Refusal) NotAllowed {
	return NotAllowed{ID: id, Title: title, Reason: r.Reason, WhatToDo: r.WhatToDo}
}

func refuseAll(ids []string, r Refusal) []NotAllowed {
	out := make([]NotAllowed, 0, len(ids))
	for _, id := range ids {
		out = append(out, refuse(id, "", r))
	}
	return out
}

func cleanResult(rep *CleanReport, notAllowed []NotAllowed, note string) (*sdk.CallToolResult, any, error) {
	if rep == nil {
		rep = &CleanReport{}
	}
	out := map[string]any{"cleaned": nonNil(rep.Cleaned), "skipped": nonNil(rep.Skipped), "not_allowed_over_mcp": nonNil(notAllowed)}
	if note != "" {
		out["note"] = note
	}
	return result(out, nil)
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// canAsk reports whether the client can show macdoc's dialog.
func canAsk(req *sdk.CallToolRequest) bool {
	if req == nil || req.Session == nil {
		return false
	}
	p := req.Session.InitializeParams()
	return p != nil && p.Capabilities != nil && p.Capabilities.Elicitation != nil
}

// afterSchema is the dialog's one question.
var afterSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"after": map[string]any{
			"type":        "string",
			"title":       "After cleaning",
			"description": "keep: keep moved items in quarantine (you can restore them). delete: delete them now.",
			"enum":        []string{"keep", "delete"},
			"default":     "keep",
		},
	},
	"required": []string{"after"},
}

// DialogText is the message of macdoc's dialog. Names come from the disk and
// are cleaned like any result.
func DialogText(plan CleanPlan, notAllowed []NotAllowed) string {
	var moves, cmds []string
	var total int64
	for _, it := range plan.Items {
		if it.Bytes.Source != model.SourceUnknown {
			total += it.Bytes.Value
		}
		line := fmt.Sprintf("  %s  %s  %s", CleanString(it.Title), dialogSize(it.Bytes), it.Risk)
		if len(it.Command) > 0 {
			line = fmt.Sprintf("  %s  %s  %s", CleanString(strings.Join(it.Command, " ")), dialogSize(it.Bytes), it.Risk)
			cmds = append(cmds, line)
			continue
		}
		moves = append(moves, line)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "macdoc: Clean %d %s (%s)?\n", len(plan.Items), plural(len(plan.Items)), engine.DecimalBytes(total))
	if len(moves) > 0 {
		b.WriteString("\nMove to quarantine or delete\n" + strings.Join(moves, "\n") + "\n")
	}
	if len(cmds) > 0 {
		b.WriteString("\nRun a command. You cannot undo this.\n" + strings.Join(cmds, "\n") + "\n")
	}
	if len(notAllowed) > 0 {
		b.WriteString("\nNot cleaned here\n")
		for _, n := range notAllowed {
			name := n.Title
			if name == "" {
				name = n.ID
			}
			fmt.Fprintf(&b, "  %s  %s %s\n", CleanString(name), n.Reason, n.WhatToDo)
		}
	}
	b.WriteString("\nAfter cleaning: keep moved items in quarantine, or delete them now.")
	return b.String()
}

func dialogSize(b model.Bytes) string {
	if b.Source == model.SourceUnknown {
		return "size unknown"
	}
	return engine.DecimalBytes(b.Value)
}

func plural(n int) string {
	if n == 1 {
		return "item"
	}
	return "items"
}

func (s *Server) recentlyDeclined(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	at, ok := s.clean.declined[key]
	return ok && s.o.Now().Sub(at) < declinedWait
}

func (s *Server) markDeclined(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.clean.declined == nil {
		s.clean.declined = map[string]time.Time{}
	}
	s.clean.declined[key] = s.o.Now()
}

// ToolInfo is one tool as the dashboard's MCP page shows it.
type ToolInfo struct {
	Name   string
	Text   string
	Writes bool // true only for clean_opportunities
}

// ToolList is every tool the server can offer, in the order it registers
// them, with the texts of the dashboard's MCP page.
func ToolList() []ToolInfo {
	return []ToolInfo{
		{Name: "get_system_overview", Text: "Shows hardware, disk, memory and findings."},
		{Name: "get_storage_breakdown", Text: "Shows space by category and risk."},
		{Name: "list_opportunities", Text: "Lists suggestions. The safest are first."},
		{Name: "explain_opportunity", Text: "Explains one suggestion."},
		{Name: "list_projects", Text: "Lists projects that have build folders."},
		{Name: "diagnose_slowness", Text: "Shows if memory makes the Mac slow."},
		{Name: "get_growth_history", Text: "Shows what got larger since an older scan."},
		{Name: "refresh_scan", Text: "Starts a new scan. It only reads."},
		{Name: "get_audit_log", Text: "Shows what macdoc cleaned and restored."},
		{Name: CleanToolName, Text: "Cleans SAFE and CAUTION items after you approve.", Writes: true},
	}
}
