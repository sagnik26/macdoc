package ask

import (
	"context"
	"errors"
	"sync"
	"time"
)

// The paths a question can take through Run (docs/decisions/0021).
const (
	PathRefuse     = "refuse"       // a fixed refusal; the model is not asked
	PathOffTopic   = "off-topic"    // a fixed reply; the model is not asked
	PathSmallTalk  = "small-talk"   // Dr. Mac's chat mode: the model gets the message and no data
	PathPrelookup  = "prelookup"    // macdoc ran the lookups; the model only words the answer
	PathCleanup    = "cleanup"      // a space question; the summary is enough and no tools are offered
	PathModelTools = "model-tools"  // the model may choose among the tools
	PathNoSuch     = "no-such-item" // "the third one" when the last answer named two; the model is not asked
)

// PathOf names the path Run takes for a routed question.
func PathOf(r Route, haveTools bool) string {
	switch {
	case r.Refuse:
		return PathRefuse
	case r.SmallTalk:
		return PathSmallTalk
	case r.OffTopic:
		return PathOffTopic
	case haveTools && len(r.Calls) > 0:
		return PathPrelookup
	case r.Cleanup:
		return PathCleanup
	}
	return PathModelTools
}

// TraceCall is one tool run: by macdoc before the model was asked, or by the
// model while it answered.
type TraceCall struct {
	By     string         `json:"by"` // "macdoc" or "model"
	Name   string         `json:"name"`
	Args   map[string]any `json:"args,omitempty"`
	Result string         `json:"result,omitempty"` // as the tool returned it, before cleaning
	Error  string         `json:"error,omitempty"`
}

// Trace is everything that happened while one question was answered. It is
// for the evals; it is never part of Result or schema/ask.json.
type Trace struct {
	Question     string      `json:"question"`
	Resolved     string      `json:"resolved,omitempty"` // the question with "the second one" spelled out as an ID
	Route        Route       `json:"route"`
	Path         string      `json:"path"`
	ModelInvoked bool        `json:"model_invoked"`
	ToolsOffered []string    `json:"tools_offered"`
	Context      string      `json:"context,omitempty"` // what the model was given
	Calls        []TraceCall `json:"calls"`
	RawReply     *Reply      `json:"raw_reply,omitempty"` // the model's words, before Validate
	Result       Result      `json:"result"`
	Error        string      `json:"error,omitempty"`
	DurationMS   int64       `json:"duration_ms"`

	mu    sync.Mutex
	asked bool // the model has been asked; tool runs after this are its own
}

// RunWithTrace is Run with a record of what happened. It answers exactly as
// Run does: it wraps the answerer and the tools to watch them, and changes
// nothing about the question.
func RunWithTrace(ctx context.Context, a Answerer, q string, src Source) (Result, *Trace, error) {
	tr := &Trace{Question: q, ToolsOffered: []string{}, Calls: []TraceCall{}}
	src.History = src.History.Fresh(src.now(), src.ScanID)
	rs, route := prepare(q, src)
	tr.Route, tr.Path = route, PathOf(route, len(src.Tools) > 0)
	if rs.Reply != "" {
		tr.Path = PathNoSuch
	}
	if rs.Question != q {
		tr.Resolved = rs.Question
	}

	src.Tools = tr.wrap(src.Tools)
	start := time.Now()
	res, err := Run(ctx, tracingAnswerer{inner: a, tr: tr}, q, src)
	tr.DurationMS = time.Since(start).Milliseconds()
	tr.Result = res
	if err != nil {
		tr.Error = err.Error()
	}
	return res, tr, err
}

// wrap returns tools that record each run in the trace.
func (tr *Trace) wrap(tools []Tool) []Tool {
	out := make([]Tool, len(tools))
	for i, t := range tools {
		inner, name := t.Run, t.Name
		t.Run = func(ctx context.Context, args map[string]any) (string, error) {
			text, err := inner(ctx, args)
			c := TraceCall{By: "macdoc", Name: name, Args: args, Result: text}
			tr.mu.Lock()
			if tr.asked {
				c.By = "model"
			}
			if err != nil {
				c.Error = err.Error()
			}
			tr.Calls = append(tr.Calls, c)
			tr.mu.Unlock()
			return text, err
		}
		out[i] = t
	}
	return out
}

// tracingAnswerer records the one question put to the real answerer.
type tracingAnswerer struct {
	inner Answerer
	tr    *Trace
}

func (a tracingAnswerer) Available(ctx context.Context) error { return a.inner.Available(ctx) }

// Chat records a small-talk reply the model gave. An inner answerer that
// can't chat gets an error, so the fixed greeting is used, as in Run.
func (a tracingAnswerer) Chat(ctx context.Context, message string) (string, error) {
	c, ok := a.inner.(Chatter)
	if !ok {
		return "", errors.New("this answerer can't chat")
	}
	a.tr.mu.Lock()
	a.tr.asked, a.tr.ModelInvoked = true, true
	a.tr.mu.Unlock()
	text, err := c.Chat(ctx, message)
	if err == nil {
		a.tr.mu.Lock()
		a.tr.RawReply = &Reply{Answer: text}
		a.tr.mu.Unlock()
	}
	return text, err
}

func (a tracingAnswerer) Answer(ctx context.Context, req Request) (Reply, error) {
	a.tr.mu.Lock()
	a.tr.asked, a.tr.ModelInvoked, a.tr.Context = true, true, req.Context
	for _, t := range req.Tools {
		a.tr.ToolsOffered = append(a.tr.ToolsOffered, t.Name)
	}
	a.tr.mu.Unlock()
	reply, err := a.inner.Answer(ctx, req)
	if err == nil {
		r := reply
		a.tr.mu.Lock()
		a.tr.RawReply = &r
		a.tr.mu.Unlock()
	}
	return reply, err
}
