package ask

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/sagnik26/macdoc/internal/platform"
)

// Messages of the helper protocol, one JSON document per line (ADR 0020).
type (
	toolSpec struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Params      []Param `json:"params"`
	}
	askMsg struct {
		Type     string     `json:"type"`
		Question string     `json:"question"`
		Context  string     `json:"context"`
		Tools    []toolSpec `json:"tools"`
	}
	// incoming is anything the helper sends: a tool call or the final answer.
	incoming struct {
		Type          string         `json:"type"`
		ID            string         `json:"id"`
		Name          string         `json:"name"`
		Args          map[string]any `json:"args"`
		Answer        string         `json:"answer"`
		SuggestionIDs []string       `json:"suggestion_ids"`
	}
	toolResult struct {
		Type    string `json:"type"`
		ID      string `json:"id"`
		OK      bool   `json:"ok"`
		Content string `json:"content,omitempty"`
		Error   string `json:"error,omitempty"`
	}
)

// answerWithTools has the conversation: it sends the question, runs each
// lookup the model asks for, and returns the final answer. Only the tools in
// req are ever run, at most MaxToolCalls of them, each with checked
// arguments, and every result is cleaned before the model sees it.
func (h *Helper) answerWithTools(ctx context.Context, req Request) (Reply, error) {
	proc, err := h.Streamer.Start(ctx, h.command(answerTimeout, nil, "answer"))
	if err != nil {
		return Reply{}, errors.New("the on-device model didn't answer: " + err.Error())
	}
	defer proc.Kill()

	first := askMsg{Type: "ask", Question: req.Question, Context: req.Context}
	for _, t := range req.Tools {
		first.Tools = append(first.Tools, toolSpec{Name: t.Name, Description: t.Description, Params: t.Params})
	}
	if err := sendJSON(proc, first); err != nil {
		return Reply{}, errors.New("the on-device model didn't answer: " + err.Error())
	}

	var used []string
	calls := 0
	for {
		line, err := proc.Recv()
		if err != nil {
			return Reply{}, h.finish(proc, err)
		}
		var in incoming
		if json.Unmarshal(line, &in) != nil {
			return Reply{}, errors.New("the on-device model gave an answer macdoc couldn't read")
		}
		switch in.Type {
		case "tool_call":
			calls++
			res := toolResult{Type: "tool_result", ID: in.ID}
			if calls > MaxToolCalls {
				res.Error = "no more lookups are available"
			} else if text, err := runStep(req.OnStep, lookupKey("call", calls), in.Name, in.Args, func() (string, error) {
				return callTool(ctx, req.Tools, in.Name, in.Args)
			}); err != nil {
				res.Error = err.Error()
			} else {
				res.OK, res.Content = true, text
				if !slices.Contains(used, in.Name) {
					used = append(used, in.Name)
				}
			}
			if err := sendJSON(proc, res); err != nil {
				return Reply{}, h.finish(proc, err)
			}
		case "answer":
			if _, err := proc.Wait(); err != nil {
				return Reply{}, errors.New("the on-device model didn't finish: " + err.Error())
			}
			return Reply{Answer: in.Answer, SuggestionIDs: in.SuggestionIDs, ToolsUsed: used}, nil
		default:
			return Reply{}, errors.New("the on-device model gave an answer macdoc couldn't read")
		}
	}
}

func sendJSON(p platform.Process, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return p.Send(b)
}

// finish turns the end of a conversation that went wrong into the error to
// report: the helper's own words when it said why it stopped.
func (h *Helper) finish(p platform.Process, cause error) error {
	res, werr := p.Wait()
	switch {
	case werr == nil && res.ExitCode == helperUnavailable:
		return &UnavailableError{Reason: strings.TrimSpace(string(res.Stderr))}
	case werr == nil && res.ExitCode != 0:
		return errors.New("the on-device model couldn't answer: " + strings.TrimSpace(string(res.Stderr)))
	}
	return errors.New("the on-device model didn't answer: " + cause.Error())
}
