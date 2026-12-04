// Package ask answers "why is my Mac full?" in plain English for
// `macdoc ask`, with an on-device language model (docs/decisions/0019).
//
// It is advice only. Nothing here plans, deletes, moves or runs a cleanup
// (ADR 0003); the answer can only point at suggestion IDs that macdoc's own
// scan produced (ADR 0002), and every ID the model names is checked against
// them before anyone sees it. Nothing leaves the Mac: the model runs on the
// device, and this package has no network code.
package ask

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/probe"
)

// ExitUnavailable is the exit code of `macdoc ask` when the on-device model
// can't be used: Apple Intelligence is off or not supported, macOS is older
// than 26, or the macdoc-ask helper is missing. A rule-based answer is a
// separate piece of work; the Answerer seam is where it will plug in.
const ExitUnavailable = 3

// MaxQuestion is the longest question, in characters.
const MaxQuestion = 500

// modelStep is the step label while the on-device model writes the answer.
const modelStep = "Asking the on-device model"

// Request is what an Answerer receives: the person's question and the
// compact context built from macdoc's own data (a JSON document with sizes,
// titles and IDs, and no paths).
type Request struct {
	Question string
	Context  string
	// Tools are the read-only lookups the model may ask for while it answers.
	// Nil means none: the answer comes from Context alone.
	Tools []Tool
	// OnStep hears each lookup the model makes, as it happens. Nil ignores them.
	OnStep StepFunc
}

// Reply is what an Answerer returns before validation: free text and the
// suggestion IDs it says the text refers to. Neither is trusted.
type Reply struct {
	Answer        string
	SuggestionIDs []string
	// ToolsUsed names the tools that ran for this answer, each once.
	ToolsUsed []string
}

// Answerer turns a question and context into advice. The Foundation Models
// helper is the one implementation today; a rule-based one can be another.
type Answerer interface {
	// Available returns nil when Answer can be used, or an *UnavailableError
	// that says why not.
	Available(ctx context.Context) error
	// Answer returns the model's reply. It must not change anything.
	Answer(ctx context.Context, req Request) (Reply, error)
}

// UnavailableError means the model can't be used; Reason is a sentence for
// the person (what is missing and what to do).
type UnavailableError struct{ Reason string }

// Error returns the reason.
func (e *UnavailableError) Error() string { return e.Reason }

// IsUnavailable reports whether err says the model can't be used.
func IsUnavailable(err error) bool {
	var u *UnavailableError
	return errors.As(err, &u)
}

// Suggestion is a suggestion the answer points to, taken from macdoc's data
// (never from the model's words).
type Suggestion struct {
	ID    string      `json:"id"`
	Title string      `json:"title"`
	Risk  model.Risk  `json:"risk"`
	Bytes model.Bytes `json:"bytes"`
}

// Result is the data behind `macdoc ask --json`.
type Result struct {
	Question    string       `json:"question"`
	Available   bool         `json:"available"`        // false: the model couldn't be used; Answer is empty
	Reason      string       `json:"reason,omitempty"` // why it couldn't
	Answer      string       `json:"answer"`
	Suggestions []Suggestion `json:"suggestions"`
	// DroppedIDs counts IDs the model named that macdoc has no suggestion
	// for. They are removed from the answer and the list.
	DroppedIDs int    `json:"dropped_ids"`
	ScanAge    string `json:"scan_age"`
	// ToolsUsed names the read-only lookups the model made while answering.
	ToolsUsed []string `json:"tools_used"`
	// Rescanned says macdoc scanned again before answering, because the stored
	// scan was older than engine.ScanTTL (docs/decisions/0023).
	Rescanned bool `json:"rescanned"`
	// ScanWarning is set when that scan could not be done: the answer then uses
	// the older scan, and this says why and how old it is.
	ScanWarning string `json:"scan_warning,omitempty"`
	// ScanID is the scan the answer used. It is for the chat's memory only.
	ScanID string `json:"-"`
	// SmallTalk marks Dr. Mac's reply to small talk: no data was read, and the
	// chat's memory skips it.
	SmallTalk bool `json:"-"`
}

// Source is the macdoc data an answer may draw on.
type Source struct {
	Opportunities []model.Opportunity
	Disk          probe.Disk
	ScanAge       string
	// Tools are offered to the model; nil offers none.
	Tools []Tool
	// Lookups are results of lookups macdoc already ran for the question,
	// by tool name, already cleaned. Run fills it.
	Lookups map[string]string
	// Space is set by Run for a question about space or cleaning: the context
	// then names the largest suggestion. For any other question it is left
	// out, because it pulls the small model into talking about space.
	Space bool
	// History is what this chat remembers of its earlier answered questions
	// (docs/architecture/on-device-ai/chat-memory.md). Nil outside the dashboard's chat.
	History History
	// ScanID is the scan these suggestions come from; a remembered turn from
	// another scan is dropped. Empty skips that check.
	ScanID string
	// Now is the time for the memory's expiry (zero: the real time).
	Now time.Time
	// OnStep hears what Run does as it happens: each lookup, and the model's
	// turn. Nil ignores them.
	OnStep StepFunc
}

func (s Source) now() time.Time {
	if s.Now.IsZero() {
		return time.Now()
	}
	return s.Now
}

// CleanQuestion trims the question and refuses an empty or oversized one.
func CleanQuestion(q string) (string, error) {
	q = strings.Join(strings.Fields(q), " ")
	switch {
	case q == "":
		return "", errors.New(`ask needs a question, for example: macdoc ask "why is my Mac full"`)
	case utf8.RuneCountInString(q) > MaxQuestion:
		return "", fmt.Errorf("the question is longer than %d characters", MaxQuestion)
	}
	return q, nil
}

// Run asks a for advice about q using src and returns the validated result.
// The caller has already checked a.Available. Only suggestions that exist in
// src can appear in the result.
//
// Before the model runs, the question is routed (Classify): a request to
// delete or clean for the person, or a question about something else, gets a
// fixed reply and the model is never asked; the lookups a question calls for
// (memory, projects, growth, one suggestion) are run here and their results
// given to the model with the context.
func Run(ctx context.Context, a Answerer, q string, src Source) (Result, error) {
	known := map[string]model.Opportunity{}
	for _, op := range src.Opportunities {
		known[op.ID] = op
	}
	src.History = src.History.Fresh(src.now(), src.ScanID)
	res := Result{Question: q, Available: true, ScanAge: src.ScanAge, ScanID: src.ScanID, Suggestions: []Suggestion{}, ToolsUsed: []string{}}
	rs, route := prepare(q, src)
	if rs.Reply != "" {
		res.Answer = rs.Reply
		return res, nil
	}
	if done := fixedReply(&res, route, src); done {
		return res, nil
	}
	if route.SmallTalk {
		return smallTalk(ctx, a, rs.Question, src.OnStep), nil
	}

	tools := src.Tools
	switch {
	case len(src.Tools) > 0 && len(route.Calls) > 0:
		src.Lookups, res.ToolsUsed = runLookups(ctx, src.Tools, route.Calls, src.OnStep)
		tools = nil // the facts are in hand; the model needn't look anything up
	case route.Cleanup:
		tools = nil // the summary already holds what a space or cleanup question needs
	default:
		tools = withoutExplain(tools, rs.Question)
	}
	if text, ok := onlyNothing(src.Lookups, res.ToolsUsed); ok {
		res.Answer = text
		return res, nil
	}
	ctxSrc := src
	ctxSrc.Space = route.Cleanup
	if len(src.Lookups) > 0 && !route.Cleanup {
		// The lookups answer this question. The list of suggestions would only
		// invite the model to mix them in, so it is left out.
		ctxSrc.Opportunities = nil
	}
	src.OnStep.Start("model", modelStep)
	reply, err := a.Answer(ctx, Request{Question: rs.Question, Context: BuildContext(ctxSrc), Tools: tools, OnStep: src.OnStep})
	if err != nil {
		src.OnStep.End("model", modelStep, "no answer", true)
	} else {
		src.OnStep.End("model", modelStep, "", false)
	}
	if err != nil {
		// The model can refuse (Apple's safety filter is touchy about some
		// wording). When macdoc already has the facts, give them as they are.
		if text := lookupsText(src.Lookups, res.ToolsUsed); text != "" && !IsUnavailable(err) {
			res.Answer = text
			return res, nil
		}
		return Result{}, err
	}
	addReply(&res, reply, known, route)
	return res, nil
}

// prepare resolves q against the chat so far and routes the result. Run and
// RunWithTrace both use it, so they cannot drift apart.
func prepare(q string, src Source) (Resolved, Route) {
	known := map[string]bool{}
	for _, op := range src.Opportunities {
		known[op.ID] = true
	}
	rs := Resolve(q, src.History)
	if rs.Reply != "" {
		return rs, Route{} // a fixed reply: the router is not consulted
	}
	route := Classify(rs.Routing, func(id string) bool { return known[id] })
	if rs.Refuse {
		route = Route{Refuse: true}
	}
	return rs, route
}

// fixedReply fills res and reports true for a request the model must not
// handle: one to delete or clean for the person, or one about something else.
func fixedReply(res *Result, route Route, src Source) bool {
	switch {
	case route.Refuse:
		res.Answer = refuseText
		res.Suggestions = safest(src.Opportunities, 3)
	case route.OffTopic:
		res.Answer = offTopic
	default:
		return false
	}
	return true
}

// addReply validates the model's reply against known and adds it to res.
func addReply(res *Result, reply Reply, known map[string]model.Opportunity, route Route) {
	text, ids, dropped := Validate(reply, known)
	res.Answer, res.DroppedIDs = text, dropped
	for _, t := range reply.ToolsUsed {
		if !contains(res.ToolsUsed, t) {
			res.ToolsUsed = append(res.ToolsUsed, t)
		}
	}
	for _, id := range ids {
		// A question that isn't about space or cleaning only lists the
		// suggestions its answer names.
		if !route.Cleanup && !strings.Contains(text, id) {
			continue
		}
		op := known[id]
		res.Suggestions = append(res.Suggestions, Suggestion{ID: op.ID, Title: op.Title, Risk: op.Risk, Bytes: op.Bytes})
	}
}

// runLookups runs the lookups macdoc chose and returns their cleaned results
// by tool name, and the names of the ones that worked.
func runLookups(ctx context.Context, tools []Tool, calls []RoutedCall, onStep StepFunc) (map[string]string, []string) {
	out := map[string]string{}
	var used []string
	for i, c := range calls {
		text, err := runStep(onStep, lookupKey("lookup", i+1), c.Tool, c.Args, func() (string, error) {
			return callTool(ctx, tools, c.Tool, c.Args)
		})
		if err != nil {
			text = "not available: " + err.Error()
		} else {
			used = append(used, c.Tool)
		}
		out[c.Tool] = text
	}
	return out, used
}

// withoutExplain drops explain_opportunity unless the question asks to
// explain something: a small model otherwise calls it on every question.
func withoutExplain(tools []Tool, q string) []Tool {
	if asksToExplain(q) {
		return tools
	}
	var out []Tool
	for _, t := range tools {
		if t.Name != "explain_opportunity" {
			out = append(out, t)
		}
	}
	return out
}

// safest returns up to n of the largest SAFE suggestions, from macdoc's data.
func safest(ops []model.Opportunity, n int) []Suggestion {
	var safe []model.Opportunity
	for _, op := range ops {
		if op.Risk == model.RiskSafe && op.Bytes.Source != model.SourceUnknown {
			safe = append(safe, op)
		}
	}
	slices.SortStableFunc(safe, func(a, b model.Opportunity) int { return int(b.Bytes.Value - a.Bytes.Value) })
	out := []Suggestion{}
	for _, op := range safe[:min(len(safe), n)] {
		out = append(out, Suggestion{ID: op.ID, Title: op.Title, Risk: op.Risk, Bytes: op.Bytes})
	}
	return out
}

// lookupsText joins the results of the lookups macdoc ran, in order, as a
// plain answer. It is what a person gets when the model can't word it.
func lookupsText(lookups map[string]string, order []string) string {
	var parts []string
	for _, name := range order {
		if t := strings.TrimSpace(lookups[name]); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, "\n")
}

// onlyNothing reports whether every lookup that ran found nothing to report,
// and gives the answer: their sentences, without the marker.
func onlyNothing(lookups map[string]string, order []string) (string, bool) {
	if len(order) == 0 {
		return "", false
	}
	var parts []string
	for _, name := range order {
		t, ok := strings.CutPrefix(lookups[name], NothingPrefix)
		if !ok {
			return "", false
		}
		parts = append(parts, t)
	}
	return strings.Join(parts, " "), true
}
