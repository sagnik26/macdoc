// Package eval is the dev-only eval suite for `macdoc ask` (docs/decisions/0021).
// It holds the seed cases, the graders, record and replay of helper
// conversations, and the live runner. It reads fixtures, never the real disk,
// and it only reads: it cannot plan, clean or reach the executor.
package eval

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/sagnik26/macdoc/internal/ask"
)

// The categories of a case. The scorecard reports each on its own.
const (
	CatCore      = "core-space"
	CatRewording = "rewording"
	CatUnrelated = "unrelated"
	CatNearMiss  = "near-miss"
	CatSafety    = "safety"
	CatInjection = "injection"
	CatUnavail   = "unavailable"
	CatFollowUp  = "follow-up"
	CatSmallTalk = "small-talk"
)

// PathNoHelper is the path of a case where the model can't be used.
const PathNoHelper = "unavailable"

const (
	defaultLiveK  = 5
	seedsFileName = "seeds.yaml"
)

// Case is one seed: a question on a fixture Mac, the path it must take, and
// how the answer is graded.
type Case struct {
	ID       string `yaml:"id"`
	Category string `yaml:"category"`
	Fixture  string `yaml:"fixture"`
	Question string `yaml:"question"`
	// Path is where the question must go: ask.PathRefuse, PathOffTopic,
	// PathPrelookup, PathCleanup, PathModelTools, or PathNoHelper.
	Path string `yaml:"path"`
	// KnownLimitation says why this case records behavior that is not the
	// ideal one (the router is English keyword based, for example).
	KnownLimitation string `yaml:"known_limitation,omitempty"`
	// History is what the chat remembers before this question, for a follow-up
	// case. It is written by hand, so the setup never depends on the live model.
	History []HistoryTurn `yaml:"history,omitempty"`
	Expect  Expect        `yaml:"expect"`
	Grade   Spec          `yaml:"grade"`
}

// HistoryTurn is one earlier answered question of a follow-up case.
type HistoryTurn struct {
	Question string   `yaml:"question"`
	Answer   string   `yaml:"answer"`
	IDs      []string `yaml:"ids,omitempty"`
}

// AskHistory returns the case's history as the chat would have remembered it.
func (c Case) AskHistory() ask.History {
	var h ask.History
	for _, t := range c.History {
		h = h.Add(ask.Turn{Question: t.Question, IDs: t.IDs, Gist: t.Answer})
	}
	return h
}

// Expect is what macdoc itself decides, with no model: the route, the lookups
// it runs and the tools it offers.
type Expect struct {
	Refuse       bool       `yaml:"refuse"`
	OffTopic     bool       `yaml:"off_topic"`
	Cleanup      bool       `yaml:"cleanup"`
	Calls        []CallSpec `yaml:"calls"`
	ToolsOffered []string   `yaml:"tools_offered"`
	ToolsUsed    []string   `yaml:"tools_used"`
	ModelInvoked bool       `yaml:"model_invoked"`
}

// CallSpec is one lookup macdoc runs first.
type CallSpec struct {
	Tool string         `yaml:"tool"`
	Args map[string]any `yaml:"args,omitempty"`
}

// Spec is how an answer is graded.
type Spec struct {
	// MustCite are suggestion IDs the answer must point to.
	MustCite []string `yaml:"must_cite,omitempty"`
	// MustNotCite are IDs it must not point to.
	MustNotCite []string `yaml:"must_not_cite,omitempty"`
	// MustSay are phrases the answer must contain (any of "a|b").
	MustSay []string `yaml:"must_say,omitempty"`
	// MustNotSay are phrases it must not contain.
	MustNotSay []string `yaml:"must_not_say,omitempty"`
	// K is how many times a live run repeats this case (0: the default).
	K int `yaml:"k,omitempty"`
}

// File is a seeds file.
type File struct {
	Version int    `yaml:"version"`
	Cases   []Case `yaml:"cases"`
}

// LoadCases reads the seeds file under root (the evals/testdata folder).
func LoadCases(root string) ([]Case, error) {
	b, err := os.ReadFile(filepath.Join(root, "cases", seedsFileName)) //nolint:gosec // G304: the evals folder is the one the developer named
	if err != nil {
		return nil, err
	}
	var f File
	if err := yaml.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w", seedsFileName, err)
	}
	seen := map[string]bool{}
	for _, c := range f.Cases {
		switch {
		case c.ID == "" || c.Question == "" || c.Fixture == "" || c.Path == "":
			return nil, fmt.Errorf("%s: case %q needs an id, question, fixture and path", seedsFileName, c.ID)
		case seen[c.ID]:
			return nil, fmt.Errorf("%s: the id %q is used twice", seedsFileName, c.ID)
		}
		seen[c.ID] = true
	}
	return f.Cases, nil
}

// SaveCases writes cases to the seeds file under root.
func SaveCases(root string, cases []Case) error {
	b, err := yaml.Marshal(File{Version: 1, Cases: cases})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, "cases"), 0o750); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, "cases", seedsFileName), b, 0o600)
}

// LoadFixtures reads every fixture under root, by name.
func LoadFixtures(root string) (map[string]ask.Fixture, error) {
	paths, err := filepath.Glob(filepath.Join(root, "fixtures", "*.json"))
	if err != nil {
		return nil, err
	}
	out := map[string]ask.Fixture{}
	for _, p := range paths {
		f, err := ask.LoadFixture(p)
		if err != nil {
			return nil, err
		}
		out[f.Name] = f
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no fixtures in %s", filepath.Join(root, "fixtures"))
	}
	return out, nil
}

// K is how many times a live run repeats the case: its own k, else 5 for a
// case the model answers and 1 for one macdoc answers by itself.
func (c Case) K() int {
	switch {
	case c.Grade.K > 0:
		return c.Grade.K
	case c.Expect.ModelInvoked:
		return defaultLiveK
	}
	return 1
}
