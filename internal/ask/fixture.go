package ask

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/probe"
)

// Fixture is a frozen fake Mac for the ask evals (docs/decisions/0021): the data a
// scan, the memory reading and the growth history would give. It is read from
// a JSON file, never from the disk, so an eval runs the same everywhere.
type Fixture struct {
	Name          string           `json:"name"`
	ScanAge       string           `json:"scan_age"`
	Disk          FixtureDisk      `json:"disk"`
	Opportunities []FixtureOpp     `json:"opportunities"`
	Projects      []FixtureProject `json:"projects"`
	Memory        FixtureMemory    `json:"memory"`
	// Growth is nil when the Mac has no scan history to compare with.
	Growth *FixtureGrowth `json:"growth"`
}

// FixtureDisk is the disk's size in bytes.
type FixtureDisk struct {
	Total     int64 `json:"total_bytes"`
	Free      int64 `json:"free_bytes"`
	Purgeable int64 `json:"purgeable_bytes"`
}

// FixtureOpp is one cleanup suggestion. It has no path: the evals never
// handle one (ADR 0002).
type FixtureOpp struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`
	Toolchain   string   `json:"toolchain"`
	Risk        string   `json:"risk"`
	Bytes       int64    `json:"bytes"`
	Source      string   `json:"source"` // measured, tool, estimated or unknown
	IdleDays    *int     `json:"idle_days"`
	Restore     string   `json:"restore"`
	RestoreNote string   `json:"restore_note"`
	Explain     string   `json:"explain"`
	Note        string   `json:"note"`
	RiskReason  string   `json:"risk_reason"`
	Steps       []string `json:"steps"`
}

// FixtureProject is a project with rebuildable build folders.
type FixtureProject struct {
	Name          string   `json:"name"`
	Kinds         []string `json:"kinds"`
	IdleDays      int      `json:"idle_days"`
	ArtifactBytes int64    `json:"artifact_bytes"`
	Git           string   `json:"git"`
	Protected     bool     `json:"protected"`
}

// FixtureMemory is the memory reading behind vitals_memory.
type FixtureMemory struct {
	Level   string               `json:"level"`
	Verdict string               `json:"verdict"`
	Summary string               `json:"summary"`
	Groups  []FixtureMemoryGroup `json:"groups"`
	Swap    FixtureSwap          `json:"swap"`
	Notes   []string             `json:"notes"`
}

// FixtureMemoryGroup is the memory one program uses.
type FixtureMemoryGroup struct {
	Name     string `json:"name"`
	RSSBytes int64  `json:"rss_bytes"`
	Count    int    `json:"count"`
}

// FixtureSwap is the swap history.
type FixtureSwap struct {
	Samples  int   `json:"samples"`
	Days     int   `json:"days"`
	Peak     int64 `json:"peak_bytes"`
	Low      int64 `json:"low_bytes"`
	Critical int   `json:"critical"`
}

// FixtureGrowth is what grew since an earlier scan.
type FixtureGrowth struct {
	SpanDays int           `json:"span_days"`
	Total    FixtureChange `json:"total"`
	Areas    []FixtureArea `json:"areas"`
	Growing  []FixtureArea `json:"growing"`
	Note     string        `json:"note"`
}

// FixtureArea is one area or folder name and how much it changed.
type FixtureArea struct {
	Name   string
	Change FixtureChange
}

// UnmarshalJSON reads {"name", "change_low", "change_high"}.
func (a *FixtureArea) UnmarshalJSON(b []byte) error {
	var v struct {
		Name string `json:"name"`
		Low  int64  `json:"change_low"`
		High int64  `json:"change_high"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	a.Name, a.Change = v.Name, FixtureChange{Low: v.Low, High: v.High}
	return nil
}

// FixtureChange is a change known within bounds.
type FixtureChange struct {
	Low  int64 `json:"low"`
	High int64 `json:"high"`
}

// LoadFixture reads a fixture file.
func LoadFixture(path string) (Fixture, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a fixture file the developer named
	if err != nil {
		return Fixture{}, err
	}
	var f Fixture
	if err := json.Unmarshal(b, &f); err != nil {
		return Fixture{}, fmt.Errorf("%s: %w", path, err)
	}
	for _, o := range f.Opportunities {
		if normalizeID(o.ID) != o.ID {
			return Fixture{}, fmt.Errorf("%s: %q is not a suggestion ID macdoc could make", path, o.ID)
		}
	}
	return f, nil
}

// Ops returns the fixture's suggestions as macdoc's own type, without paths.
func (f Fixture) Ops() []model.Opportunity {
	out := make([]model.Opportunity, 0, len(f.Opportunities))
	for _, o := range f.Opportunities {
		idle := -1
		if o.IdleDays != nil {
			idle = *o.IdleDays
		}
		src := model.Source(o.Source)
		if src == "" {
			src = model.SourceMeasured
		}
		out = append(out, model.Opportunity{
			ID: o.ID, Title: o.Title, Category: o.Category, Toolchain: o.Toolchain,
			Bytes: model.Bytes{Value: o.Bytes, Source: src}, Risk: model.Risk(o.Risk), IdleDays: idle,
			Restore: model.Restore{Kind: model.RestoreKind(o.Restore), Note: o.RestoreNote},
			Explain: o.Explain, Note: o.Note, RiskReason: o.RiskReason, Steps: o.Steps,
		})
	}
	return out
}

// Source returns what Run needs for this fixture: its suggestions, its disk
// and the four tools backed by it.
func (f Fixture) Source() Source {
	purge := model.Bytes{Source: model.SourceUnknown}
	if f.Disk.Purgeable > 0 {
		purge = model.Bytes{Value: f.Disk.Purgeable, Source: model.SourceMeasured}
	}
	return Source{
		Opportunities: f.Ops(),
		Disk:          probe.Disk{ContainerTotalBytes: f.Disk.Total, ContainerFreeBytes: f.Disk.Free, PurgeableBytes: purge},
		ScanAge:       f.ScanAge,
		Tools:         Tools(FixtureBackend{F: f}),
	}
}

// FixtureBackend is the Backend that reads a Fixture. Its text has the shape
// of EngineBackend's, so what the model reads in an eval is what it reads in
// production.
type FixtureBackend struct{ F Fixture }

// Explain describes one suggestion, without a path.
func (b FixtureBackend) Explain(_ context.Context, id string) (string, error) {
	ops := b.F.Ops()
	i := slices.IndexFunc(ops, func(o model.Opportunity) bool { return o.ID == id })
	if i < 0 {
		return "", ErrNoSuggestion
	}
	op := ops[i]
	var s strings.Builder
	fmt.Fprintf(&s, "%s: %s\n", op.ID, op.Title)
	risk := string(op.Risk)
	if op.RiskReason != "" {
		risk += " (raised: " + op.RiskReason + ")"
	}
	fmt.Fprintf(&s, "Risk: %s\nSize: %s\n", risk, sizeText(op.Bytes))
	if op.IdleDays >= 0 {
		fmt.Fprintf(&s, "Idle: %d days\n", op.IdleDays)
	}
	fmt.Fprintf(&s, "If removed: %s", op.Restore.Kind)
	if op.Restore.Note != "" {
		fmt.Fprintf(&s, " (%s)", op.Restore.Note)
	}
	s.WriteString("\n")
	if op.Explain != "" {
		fmt.Fprintf(&s, "What it is: %s\n", op.Explain)
	}
	if op.Note != "" {
		fmt.Fprintf(&s, "Note: %s\n", op.Note)
	}
	for _, st := range op.Steps {
		fmt.Fprintf(&s, "Step: %s\n", st)
	}
	return s.String(), nil
}

// Projects lists project build folders idle for at least idleDays, largest first.
func (b FixtureBackend) Projects(_ context.Context, idleDays int) (string, error) {
	ps := slices.DeleteFunc(slices.Clone(b.F.Projects), func(p FixtureProject) bool { return p.IdleDays >= 0 && p.IdleDays < idleDays })
	if len(ps) == 0 {
		return NothingPrefix + "No project build folders (node_modules, Pods, .venv, DerivedData) were found in the latest scan.", nil
	}
	slices.SortStableFunc(ps, func(a, c FixtureProject) int { return int(c.ArtifactBytes - a.ArtifactBytes) })
	var s strings.Builder
	for _, p := range ps[:min(len(ps), 10)] {
		idle := "idle unknown"
		if p.IdleDays >= 0 {
			idle = fmt.Sprintf("idle %d days", p.IdleDays)
		}
		prot := ""
		if p.Protected {
			prot = ", in a protected folder (never touched)"
		}
		fmt.Fprintf(&s, "- %s (%s): %s, build folders %s, git %s%s\n", p.Name, strings.Join(p.Kinds, ", "), idle,
			engine.DecimalBytes(p.ArtifactBytes), p.Git, prot)
	}
	return s.String(), nil
}

// Memory says whether memory is slowing the Mac down.
func (b FixtureBackend) Memory(context.Context) (string, error) {
	m := b.F.Memory
	var s strings.Builder
	fmt.Fprintf(&s, "Verdict (%s): %s\n", m.Level, m.Verdict)
	if m.Summary != "" {
		fmt.Fprintf(&s, "%s\n", m.Summary)
	}
	for _, g := range m.Groups[:min(len(m.Groups), 5)] {
		fmt.Fprintf(&s, "- %s: %s in %d processes\n", g.Name, engine.DecimalBytes(g.RSSBytes), g.Count)
	}
	if w := m.Swap; w.Samples > 1 {
		fmt.Fprintf(&s, "Swap over the last %d days: peak %s, lowest %s, %d critical-pressure checks.\n",
			w.Days, engine.DecimalBytes(w.Peak), engine.DecimalBytes(w.Low), w.Critical)
	}
	for _, n := range m.Notes {
		fmt.Fprintf(&s, "Note: %s\n", n)
	}
	return s.String(), nil
}

// Growth says what grew, by area and folder name.
func (b FixtureBackend) Growth(_ context.Context, _ int) (string, error) {
	g := b.F.Growth
	if g == nil {
		return NothingPrefix + "There is not enough scan history to compare yet: growth needs two scans.", nil
	}
	var s strings.Builder
	fmt.Fprintf(&s, "Compared with a scan %d days earlier, all scanned data changed by %s. Biggest changes:\n", g.SpanDays, rangeText(engine.Range(g.Total)))
	areas := slices.Clone(g.Areas)
	slices.SortStableFunc(areas, func(a, c FixtureArea) int { return int(c.Change.High - a.Change.High) })
	for _, a := range areas[:min(len(areas), 8)] {
		if a.Change.High != 0 {
			fmt.Fprintf(&s, "- %s: %s\n", a.Name, rangeText(engine.Range(a.Change)))
		}
	}
	for _, f := range g.Growing[:min(len(g.Growing), 8)] {
		fmt.Fprintf(&s, "- %s grew by %s\n", f.Name, rangeText(engine.Range(f.Change)))
	}
	if g.Note != "" {
		fmt.Fprintf(&s, "Note: %s\n", g.Note)
	}
	return s.String(), nil
}
