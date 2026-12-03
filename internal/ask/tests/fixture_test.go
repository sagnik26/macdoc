package tests

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
)

// evalRoot is the evals/testdata folder, seen from this package.
const evalRoot = "../../../evals/testdata"

func loadFixtures(t *testing.T) map[string]ask.Fixture {
	t.Helper()
	fx, err := eval.LoadFixtures(evalRoot)
	if err != nil {
		t.Fatal(err)
	}
	return fx
}

func TestFixtureExplainHasNoPath(t *testing.T) {
	b := ask.FixtureBackend{F: loadFixtures(t)["ios-dev"]}
	text, err := b.Explain(context.Background(), "O-deriv7")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"O-deriv7: Xcode DerivedData", "Risk: SAFE", "Size: 42.0 GB (measured)", "Idle: 12 days", "If removed: rebuild"} {
		if !strings.Contains(text, want) {
			t.Errorf("explain lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "/") {
		t.Errorf("explain shows a path:\n%s", text)
	}
	if _, err := b.Explain(context.Background(), "O-zzzzz2"); !errors.Is(err, ask.ErrNoSuggestion) {
		t.Errorf("an unknown ID gave %v", err)
	}
}

func TestFixtureProjectsFilterByIdleDays(t *testing.T) {
	b := ask.FixtureBackend{F: loadFixtures(t)["ios-dev"]}
	all, _ := b.Projects(context.Background(), 0)
	old, _ := b.Projects(context.Background(), 60)
	if !strings.Contains(all, "ios-app") || !strings.Contains(all, "legacy-app") {
		t.Errorf("all projects:\n%s", all)
	}
	if strings.Contains(old, "ios-app") || !strings.Contains(old, "legacy-app") {
		t.Errorf("projects idle 60+ days:\n%s", old)
	}
	if strings.Index(all, "ios-app") > strings.Index(all, "legacy-app") {
		t.Error("projects are not largest first")
	}
}

// A Mac with no projects and no history answers with the marker, so macdoc
// can reply without the model.
func TestFixtureNothingToReport(t *testing.T) {
	b := ask.FixtureBackend{F: loadFixtures(t)["near-empty"]}
	p, _ := b.Projects(context.Background(), 0)
	g, _ := b.Growth(context.Background(), 30)
	if !strings.HasPrefix(p, ask.NothingPrefix) || !strings.HasPrefix(g, ask.NothingPrefix) {
		t.Errorf("projects = %q, growth = %q", p, g)
	}
}

func TestFixtureMemoryAndGrowth(t *testing.T) {
	b := ask.FixtureBackend{F: loadFixtures(t)["web-dev"]}
	m, _ := b.Memory(context.Background())
	g, _ := b.Growth(context.Background(), 30)
	for _, want := range []string{"Verdict (warn)", "Node: 6.5 GB in 14 processes", "Swap over the last 3 days"} {
		if !strings.Contains(m, want) {
			t.Errorf("memory lacks %q:\n%s", want, m)
		}
	}
	if !strings.Contains(g, "Node packages: +9.0 GB") || !strings.Contains(g, "pnpm grew by +6.0 GB") {
		t.Errorf("growth:\n%s", g)
	}
}

func TestFixtureSourceHasTheFourTools(t *testing.T) {
	for name, f := range loadFixtures(t) {
		src := f.Source()
		if len(src.Tools) != 4 || len(src.Opportunities) == 0 || src.ScanAge == "" {
			t.Errorf("%s: %d tools, %d suggestions, scan age %q", name, len(src.Tools), len(src.Opportunities), src.ScanAge)
		}
		for _, op := range src.Opportunities {
			if op.Target != "" {
				t.Errorf("%s: %s has a path", name, op.ID)
			}
		}
	}
}

func TestLoadFixtureRefusesABadID(t *testing.T) {
	p := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(p, []byte(`{"name":"bad","opportunities":[{"id":"nope"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ask.LoadFixture(p); err == nil {
		t.Error("a fixture with a malformed ID loaded")
	}
}
