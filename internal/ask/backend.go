package ask

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/platform"
	"github.com/sagnik26/macdoc/internal/projects"
	"github.com/sagnik26/macdoc/internal/recipes"
	"github.com/sagnik26/macdoc/internal/store"
)

// NothingPrefix starts a lookup result that says there is nothing to report
// (no projects, no history). macdoc then answers with that sentence itself:
// the on-device model words an empty result badly.
const NothingPrefix = "Nothing to report: "

// EngineBackend is the Backend made of macdoc's own read-only engine
// functions, the same ones the MCP server uses. It never starts a scan itself (macdoc ask refreshes a stale scan before it asks, docs/decisions/0023) and
// never gives out a path: folders appear by name only.
type EngineBackend struct {
	Home    string
	Runner  platform.Runner
	Catalog *recipes.Catalog
	Now     time.Time
	// Ops are the suggestions of the latest scan, the ones the person sees.
	Ops []model.Opportunity
}

func (e EngineBackend) opp() engine.OpportunityOptions {
	return engine.OpportunityOptions{Home: e.Home, Runner: e.Runner, Catalog: e.Catalog, Now: e.Now}
}

// Explain describes one suggestion, without its target path.
func (e EngineBackend) Explain(_ context.Context, id string) (string, error) {
	i := slices.IndexFunc(e.Ops, func(o model.Opportunity) bool { return o.ID == id })
	if i < 0 {
		return "", ErrNoSuggestion
	}
	op := e.Ops[i]
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", op.ID, op.Title)
	risk := string(op.Risk)
	if base, raised := engine.RaisedFrom(op, e.Catalog); raised {
		risk += fmt.Sprintf(" (raised from %s", base)
		if op.RiskReason != "" {
			risk += ": " + op.RiskReason
		}
		risk += ")"
	}
	fmt.Fprintf(&b, "Risk: %s\nSize: %s\n", risk, sizeText(op.Bytes))
	if op.IdleDays >= 0 {
		fmt.Fprintf(&b, "Idle: %d days\n", op.IdleDays)
	}
	fmt.Fprintf(&b, "If removed: %s", op.Restore.Kind)
	if op.Restore.Note != "" {
		fmt.Fprintf(&b, " (%s)", op.Restore.Note)
	}
	b.WriteString("\n")
	if op.Explain != "" {
		fmt.Fprintf(&b, "What it is: %s\n", op.Explain)
	}
	if op.Note != "" {
		fmt.Fprintf(&b, "Note: %s\n", op.Note)
	}
	for _, s := range op.Steps {
		fmt.Fprintf(&b, "Step: %s\n", s)
	}
	return b.String(), nil
}

// Projects lists project build folders by name, largest first.
func (e EngineBackend) Projects(ctx context.Context, idleDays int) (string, error) {
	res, err := engine.Projects(ctx, e.opp())
	if errors.Is(err, store.ErrNoScan) || errors.Is(err, engine.ErrNoScan) {
		return NothingPrefix + "There is no scan yet.", nil
	}
	if err != nil {
		return "", err
	}
	ps := slices.DeleteFunc(slices.Clone(res.Projects), func(p projects.Project) bool {
		return p.IdleDays >= 0 && p.IdleDays < idleDays
	})
	if len(ps) == 0 {
		return NothingPrefix + "No project build folders (node_modules, Pods, .venv, DerivedData) were found in the latest scan.", nil
	}
	slices.SortStableFunc(ps, func(a, b projects.Project) int { return int(b.ArtifactBytes - a.ArtifactBytes) })
	var b strings.Builder
	for _, p := range ps[:min(len(ps), 10)] {
		idle := "idle unknown"
		if p.IdleDays >= 0 {
			idle = fmt.Sprintf("idle %d days", p.IdleDays)
		}
		prot := ""
		if p.Protected {
			prot = ", in a protected folder (never touched)"
		}
		fmt.Fprintf(&b, "- %s (%s): %s, build folders %s, git %s%s\n", p.Name, strings.Join(p.Kinds, ", "), idle,
			engine.DecimalBytes(p.ArtifactBytes), p.Git, prot)
	}
	return b.String(), nil
}

// Memory says whether memory is slowing the Mac down.
func (e EngineBackend) Memory(ctx context.Context) (string, error) {
	res := engine.Slow(ctx, engine.SlowOptions{Home: e.Home, Runner: e.Runner, Now: e.Now})
	var b strings.Builder
	fmt.Fprintf(&b, "Verdict (%s): %s\n", res.Level, res.Verdict)
	if res.Summary != "" {
		fmt.Fprintf(&b, "%s\n", res.Summary)
	}
	for _, g := range res.Groups[:min(len(res.Groups), 5)] {
		fmt.Fprintf(&b, "- %s: %s in %d processes\n", g.Name, engine.DecimalBytes(g.RSSBytes), g.Count)
	}
	if s := res.Swap; s.Samples > 1 {
		fmt.Fprintf(&b, "Swap over the last %d days: peak %s, lowest %s, %d critical-pressure checks.\n",
			s.Days, engine.DecimalBytes(s.Peak), engine.DecimalBytes(s.Low), s.Critical)
	}
	for _, n := range res.Notes {
		fmt.Fprintf(&b, "Note: %s\n", n)
	}
	return b.String(), nil
}

// Growth says what grew, by area and folder name.
func (e EngineBackend) Growth(_ context.Context, days int) (string, error) {
	res, err := engine.Trend(engine.TrendOptions{Home: e.Home, Days: days})
	if errors.Is(err, engine.ErrNoHistory) || errors.Is(err, store.ErrNoScan) || errors.Is(err, engine.ErrNoScan) {
		return NothingPrefix + "There is not enough scan history to compare yet: growth needs two scans.", nil
	}
	if err != nil {
		return "", err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Compared with a scan %d days earlier, all scanned data changed by %s. Biggest changes:\n", res.SpanDays, rangeText(res.Total))
	areas := slices.Clone(res.Areas)
	slices.SortStableFunc(areas, func(a, b engine.TrendArea) int { return int(b.Change.High - a.Change.High) })
	for _, a := range areas[:min(len(areas), 8)] {
		if a.Change.High != 0 {
			fmt.Fprintf(&b, "- %s: %s\n", a.Name, rangeText(a.Change))
		}
	}
	for _, f := range res.Growing[:min(len(res.Growing), 8)] {
		fmt.Fprintf(&b, "- %s grew by %s\n", filepath.Base(f.Path), rangeText(f.Change))
	}
	if res.Note != "" {
		fmt.Fprintf(&b, "Note: %s\n", res.Note)
	}
	return b.String(), nil
}

// rangeText writes a change that is known only within bounds; an unknown
// part is never shown as zero.
func rangeText(r engine.Range) string {
	if r.Exact() {
		return signed(r.Low)
	}
	return "between " + signed(r.Low) + " and " + signed(r.High)
}

func signed(n int64) string {
	if n < 0 {
		return "-" + engine.DecimalBytes(-n)
	}
	return "+" + engine.DecimalBytes(n)
}

func sizeText(v model.Bytes) string {
	if v.Source == model.SourceUnknown {
		return "unknown"
	}
	return fmt.Sprintf("%s (%s)", engine.DecimalBytes(v.Value), v.Source)
}
