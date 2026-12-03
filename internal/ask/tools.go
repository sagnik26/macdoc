package ask

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/textsafe"
)

// The limits on tool use. The helper counts too; these are the ones that hold
// even if it doesn't.
const (
	// MaxToolCalls is how many tool calls one question may make.
	MaxToolCalls = 4
	// toolTimeout bounds one tool run.
	toolTimeout = 20 * time.Second
	// maxResult caps a tool result, in characters.
	maxResult = 2000
)

// Param is one argument of a Tool: a string or an integer, never a path.
type Param struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Type        string `json:"type"` // "string" or "integer"
	Optional    bool   `json:"optional,omitempty"`
}

// Tool is a read-only lookup the model may ask for while it answers. It
// takes only an ID or a small number (ADR 0002), never changes anything
// (ADR 0003), and returns text that is cleaned before the model sees it.
type Tool struct {
	Name        string
	Description string
	Params      []Param
	// Run does the lookup. Its arguments are already checked against Params.
	Run func(ctx context.Context, args map[string]any) (string, error)
}

// Backend is where the tools get their facts: macdoc's own read-only
// functions. Each returns plain text; Tools cleans it. Tests use a fake.
type Backend interface {
	// Explain describes the suggestion with this ID.
	Explain(ctx context.Context, id string) (string, error)
	// Projects lists project build folders idle for at least idleDays.
	Projects(ctx context.Context, idleDays int) (string, error)
	// Memory says whether memory is slowing the Mac down.
	Memory(ctx context.Context) (string, error)
	// Growth says what grew in the last days.
	Growth(ctx context.Context, days int) (string, error)
}

// ErrNoSuggestion is what a Backend returns for an ID it doesn't have.
var ErrNoSuggestion = errors.New("there is no suggestion with that ID in the latest scan")

// Tools returns the four tools, backed by b. This is the whole list: a tool
// that changes anything, takes a path or runs a command must not be added
// (ADR 0020).
func Tools(b Backend) []Tool {
	return []Tool{
		{
			Name:        "explain_opportunity",
			Description: "Explains one cleanup suggestion in detail: what it is, why it is there, its risk, size and what it costs to get back. Use it when the question is about one suggestion.",
			Params:      []Param{{Name: "id", Description: "the suggestion's ID, copied exactly from the context", Type: "string"}},
			Run: func(ctx context.Context, a map[string]any) (string, error) {
				id := normalizeID(strArg(a, "id"))
				if id == "" {
					return "", errors.New("that is not a suggestion ID; use one exactly as it appears in the context")
				}
				return b.Explain(ctx, id)
			},
		},
		{
			Name:        "list_projects",
			Description: "Lists the user's projects with rebuildable build folders (node_modules, Pods, .venv, DerivedData): idle days, size and git state. Use it for questions about projects or build folders.",
			Params:      []Param{{Name: "idle_days", Description: "only projects idle at least this many days (0 to 365)", Type: "integer", Optional: true}},
			Run: func(ctx context.Context, a map[string]any) (string, error) {
				return b.Projects(ctx, intArg(a, "idle_days", 0, 0, 365))
			},
		},
		{
			Name:        "vitals_memory",
			Description: "Says whether memory is what is slowing this Mac down: a verdict, the biggest memory users and swap. Use it for questions about slowness or memory.",
			Run:         func(ctx context.Context, _ map[string]any) (string, error) { return b.Memory(ctx) },
		},
		{
			Name:        "growth_history",
			Description: "Says what grew on disk compared with an earlier scan, by area and folder. Use it for questions about what changed or grew.",
			Params:      []Param{{Name: "days", Description: "compare with a scan about this many days old (1 to 365, default 30)", Type: "integer", Optional: true}},
			Run: func(ctx context.Context, a map[string]any) (string, error) {
				return b.Growth(ctx, intArg(a, "days", 30, 1, 365))
			},
		},
	}
}

// find returns the tool with this name.
func find(tools []Tool, name string) (Tool, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}
	return Tool{}, false
}

// callTool runs one tool the model asked for and returns text safe to give
// back to it. An unknown tool, a bad argument or a failed lookup is an error;
// the model is told and carries on.
func callTool(ctx context.Context, tools []Tool, name string, args map[string]any) (string, error) {
	t, ok := find(tools, name)
	if !ok {
		return "", fmt.Errorf("there is no tool named %q", cleanResult(name))
	}
	ctx, cancel := context.WithTimeout(ctx, toolTimeout)
	defer cancel()
	out, err := t.Run(ctx, args)
	if err != nil {
		return "", errors.New(cleanResult(err.Error()))
	}
	return cleanResult(out), nil
}

// cleanResult makes a tool result safe to put in front of the model: names
// from the disk are untrusted, so escapes and invisible characters are
// removed, paths become "[path]", and the length is capped. Line breaks stay.
func cleanResult(s string) string {
	lines := strings.Split(textsafe.Model(s), "\n")
	out := lines[:0]
	for _, l := range lines {
		if l = strings.Join(strings.Fields(l), " "); l != "" {
			out = append(out, scrubPaths(l))
		}
	}
	s = strings.Join(out, "\n")
	if utf8.RuneCountInString(s) > maxResult {
		s = string([]rune(s)[:maxResult]) + "…"
	}
	return s
}

func strArg(a map[string]any, name string) string {
	s, _ := a[name].(string)
	return s
}

// intArg reads an integer argument, clamped to lo..hi; def when it is absent.
func intArg(a map[string]any, name string, def, lo, hi int) int {
	n := def
	switch v := a[name].(type) {
	case float64:
		n = int(v)
	case int:
		n = v
	}
	return min(max(n, lo), hi)
}
