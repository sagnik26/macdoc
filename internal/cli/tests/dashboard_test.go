package tests

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/cli"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/executor"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/planner"
	"github.com/sagnik26/macdoc/internal/probe"
	"github.com/sagnik26/macdoc/internal/projects"
)

// tuiFixture is dashboard data built from the shared test samples.
func tuiFixture() *cli.TuiData {
	opps, _ := sampleWins()
	toolchains := []string{"xcode", "docker", "android", "system", "system"}
	for i := range opps.Opportunities {
		opps.Opportunities[i].Toolchain = toolchains[i]
	}
	res := engine.OverviewResult{Health: sampleResult(), Scan: opps.Scan, ScanAge: "2h ago", Opportunities: opps}
	slow := engine.SlowResult{Health: res.Health, Level: engine.SeverityWarn, Verdict: "Memory is tight.", Summary: "Cursor 1.0 GB on 8.0 GB of RAM (12% together).",
		Swap: engine.SwapHistory{Days: 7, Samples: 1}}
	for _, g := range res.Health.Report.TopProcesses {
		slow.Groups = append(slow.Groups, engine.SlowGroup{ProcessGroup: g, Explain: "Explained " + g.Name + "."})
	}
	gradle := engine.Range{Low: 6 * gb, High: 6 * gb}
	trend := &engine.TrendResult{KeptFloor: 100 << 20, To: model.ScanInfo{StartedAt: time.Unix(0, 0).Add(30 * 24 * time.Hour)}, From: model.ScanInfo{StartedAt: time.Unix(0, 0)},
		Areas: []engine.TrendArea{{Name: "Gradle", Before: engine.Range{Low: 4 * gb, High: 4 * gb}, After: engine.Range{Low: 10 * gb, High: 10 * gb}, Change: gradle},
			{Name: "Downloads", Before: engine.Range{Low: gb, High: gb}, After: engine.Range{Low: gb, High: gb}},
			{Name: "Docker", Before: engine.Range{Low: 8 * gb, High: 8 * gb}, After: engine.Range{Low: 5 * gb, High: 5 * gb}, Change: engine.Range{Low: -3 * gb, High: -3 * gb}},
			{Name: "Xcode", Before: engine.Range{Low: gb, High: gb}, After: engine.Range{Low: 5 * gb / 2, High: 5 * gb / 2}, Change: engine.Range{Low: 3 * gb / 2, High: 3 * gb / 2}}}}
	res.Scan.TotalBytes = 100 * gb
	res.TopLevel = []model.Node{
		{Path: "/Users/me/Library", Bytes: 40 * gb}, {Path: "/Users/me/Developer", Bytes: 25 * gb}, {Path: "/Users/me/Downloads", Bytes: 12 * gb},
		{Path: "/Users/me/Movies", Bytes: 9 * gb}, {Path: "/Users/me/code", Bytes: 6 * gb}, {Path: "/Users/me/Music", Bytes: 5 * gb}, {Path: "/Users/me/tmp", Bytes: 3 * gb}}
	space := engine.StorageResult{Large: []model.Node{
		{Path: "/Users/me/Library/Android", Bytes: 3_600_000_000}, {Path: "/Users/me/.local", Bytes: 2_800_000_000}, {Path: "/Users/me/go", Bytes: 844_000_000 + 156_000_000},
		{Path: "/Users/me/Library/Developer", Bytes: 1_100_000_000}, {Path: "/Users/me/.npm-global", Bytes: 1_000_000_000}, {Path: "/Users/me/.gluestack", Bytes: 1_000_000_000}, {Path: "/Users/me/old", Bytes: 1_000_000_000}},
		SystemData: []engine.SystemDataPart{
			{Name: "Local Time Machine snapshots (3)", Bytes: model.Bytes{Source: model.SourceUnknown, Reason: "macOS doesn't report how much space snapshots hold"}, Explain: "Snapshots keep deleted files' space in use until macOS thins them."},
			{Name: "Swap and sleep image (VM volume)", Bytes: model.Bytes{Value: 8_600_000_000, Source: model.SourceTool}, Explain: "Swap grows when RAM is overcommitted."},
			{Name: "Purgeable space", Bytes: model.Bytes{Value: 4_100_000_000, Source: model.SourceMeasured}, Explain: "Caches and iCloud copies macOS can remove on its own."},
			{Name: "Not visible to the scan", Bytes: model.Bytes{Value: 36_800_000_000, Source: model.SourceEstimated}, Explain: "Space APFS reports as used that the scan could not see."},
			{Name: "Temporary and per-app cache files (/private/var/folders)", Bytes: model.Bytes{Value: 9_300_000_000, Source: model.SourceMeasured}, Explain: "Per-user temporary files and caches."}},
		Categories: []engine.CategoryTotal{
			{Category: "Build caches", Bytes: 20 * gb, Count: 4, ByRisk: map[model.Risk]int64{model.RiskSafe: 20 * gb}},
			{Category: "Containers", Bytes: 5 * gb, Count: 2, ByRisk: map[model.Risk]int64{model.RiskCaution: 5 * gb}},
			{Category: "Old logs", Bytes: gb, Count: 9, ByRisk: map[model.Risk]int64{model.RiskSafe: gb}},
			{Category: "Dev tools", Bytes: 4 * gb, Count: 3, ByRisk: map[model.Risk]int64{model.RiskSafe: 3 * gb, model.RiskRisky: gb}}}}
	return &cli.TuiData{Res: res, Space: space, Slow: slow, Trend: trend, Projects: engine.ProjectsResult{
		Projects: []projects.Project{
			{Root: "/Users/me/code/app", IdleDays: 120, ActivitySource: projects.ActivityCommit, Git: projects.GitDirty, ArtifactBytes: 800_000_000, ReclaimableBytes: 800_000_000,
				Artifacts: []projects.Artifact{{Rel: "node_modules", Bytes: 500_000_000}, {Rel: "ios/Pods", Bytes: 300_000_000}}},
			{Root: "/Users/me/Desktop/site", IdleDays: -1, Git: projects.GitClean, Protected: true, ArtifactBytes: 2_000_000, ReclaimableBytes: 2_000_000,
				Artifacts: []projects.Artifact{{Rel: ".next", Bytes: 2_000_000}}},
		},
		DerivedData: []projects.DerivedData{{Workspace: "/Users/me/old/Gone.xcodeproj", Bytes: 900_000_000, Missing: true}},
	}}
}

func newTestTUI(t *testing.T, w, h int) cli.TuiModel {
	t.Helper()
	deps := &cli.TuiDeps{Home: "/Users/me", Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil }}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	m.InitCmd = m.StartLoad(false)
	return step(t, m, tea.WindowSizeMsg{Width: w, Height: h})
}

func step(t *testing.T, m cli.TuiModel, msgs ...tea.Msg) cli.TuiModel {
	t.Helper()
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(cli.TuiModel)
	}
	return m
}

// keys turns "tab", "enter", "esc", "down" or literal text into key messages.
func keys(ks ...string) []tea.Msg {
	named := map[string]tea.Key{"tab": {Code: tea.KeyTab}, "enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape},
		"down": {Code: tea.KeyDown}, "up": {Code: tea.KeyUp}, "shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
		"pgdown": {Code: tea.KeyPgDown}, "backspace": {Code: tea.KeyBackspace},
		"left": {Code: tea.KeyLeft}, "home": {Code: tea.KeyHome}, "right": {Code: tea.KeyRight}, "space": {Code: tea.KeySpace, Text: " "}}
	var out []tea.Msg
	for _, k := range ks {
		if key, ok := named[k]; ok {
			out = append(out, tea.KeyPressMsg(key))
			continue
		}
		for _, r := range k {
			out = append(out, tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
		}
	}
	return out
}

func loaded(t *testing.T, w, h int) cli.TuiModel {
	return step(t, newTestTUI(t, w, h), cli.LoadedMsg{Data: tuiFixture()})
}

func TestTUILoadingSteps(t *testing.T) {
	m := newTestTUI(t, 100, 30)
	if !m.Loading {
		t.Fatal("the first load starts before the program runs")
	}
	m = step(t, m, cli.StepMsg(engine.StepHealth), cli.StepMsg(engine.StepScan),
		cli.ProgressMsg{Files: 123456, Bytes: 9_600_000_000, CurrentDir: "/Users/me/Library"})
	out := m.Screen()
	mustContain(t, out, "✓ Checking disk, memory and swap", "Scanning your Mac…", "9.6 GB", "123,456 files", "/Users/me/Library",
		"background priority", "esc stop", "q quit")
}

func TestTUIOverviewAndTabs(t *testing.T) {
	m := loaded(t, 100, 40)
	clear(m.Marked) // layout test: the cursor row shows its own marker
	out := m.Screen()
	mustContain(t, out, "◆ macdoc", "1 Overview", "4 Space", "scan 2h ago", "What matters most", "Reclaimable",
		"tab switch view", "/ commands", "? help",
		// Tables: headers, text risk labels, severities spelled out.
		"Metric", "Risk", "Tier", "Size", "Items", "SAFE", "RISKY", "ADVICE", "Critical", "┌", "└")
	if strings.Contains(out, "@") {
		t.Error("the @ toolchain shortcut was removed")
	}
	if strings.Contains(out, "6 Health") {
		t.Error("the Health tab moved to /vitals, a page of its own")
	}
	if strings.Contains(out, "More: macdoc scan") {
		t.Error("the dashboard should not print the CLI's More line")
	}
	if n := strings.Count(out, "\n"); n != 39 {
		t.Errorf("view is %d lines; want exactly the window height", n+1)
	}

	m = step(t, m, keys("tab")...)
	if m.Tab != cli.TabSuggestions {
		t.Fatalf("tab = %d", m.Tab)
	}
	mustContain(t, m.Screen(), "▶", "Xcode DerivedData", "Suggestion", "Restore", "SAFE 25.2 GB", "item 1 of 5", "enter remove", "e explain")
	m = step(t, m, keys("down", "down")...)
	if m.Cursor != 2 {
		t.Fatalf("cursor = %d", m.Cursor)
	}
	mustContain(t, m.Screen(), "▶", "Android system image", "item 3 of 5")

	// Narrow: e swaps the list for the detail; esc goes back.
	m = step(t, m, keys("e")...)
	mustContain(t, m.Screen(), "O-z4n1ty · Android system image API 29", "sdkmanager --uninstall", "esc back")
	m = step(t, m, keys("esc")...)
	if m.Detail {
		t.Error("esc should close the detail")
	}
	m = step(t, m, keys("4")...)
	mustContain(t, m.Screen(), "Reclaimable, by category", "What grew", "in the last 30 days", "│ Gradle", "+6.0 GB")
	if strings.Contains(m.Screen(), "│ Downloads") {
		t.Error("an unchanged area is listed under What grew")
	}
	m = step(t, m, keys("3")...)
	mustContain(t, m.Screen(), "│ Project", "~/code/app", "120 d · git commit", "uncommitted", "~/Desktop/site", "(protected)",
		"ios/Pods\u00a0300\u00a0MB", "DerivedData of deleted projects", "~/old/Gone.xcodeproj")
	if strings.Contains(m.Screen(), "Toolchains") {
		t.Error("the Toolchains tab was removed: the dashboard has Overview, Suggestions, Projects and Space")
	}
}

func TestTUIWideShowsDetailBesideList(t *testing.T) {
	m := step(t, loaded(t, 140, 30), keys("2")...)
	clear(m.Marked) // layout test: the cursor row shows its own marker
	out := m.Screen()
	mustContain(t, out, "▶", "SAFE  O-ab12cd · Xcode DerivedData · MyApp", "rebuilds on next build")
}

func TestTUISlashCommands(t *testing.T) {
	m := loaded(t, 100, 30)
	m = step(t, m, keys("/", "vi")...)
	out := m.Screen()
	mustContain(t, out, "▸ /vitals", "› /vi", "enter run", "tab complete")
	m = step(t, m, keys("enter")...)
	if m.Overlay == cli.OverlayNone || m.InputMode != 0 {
		t.Fatalf("/vi should open the /vitals page: overlay=%d mode=%q", m.Overlay, m.InputMode)
	}
	mustContain(t, m.Screen(), "◆ macdoc", "Vitals")
	if strings.Contains(m.Screen(), "1 Overview") {
		t.Error("the vitals page has no tabs")
	}
	m = step(t, m, keys("esc")...)

	// /explain is gone; the e key on a suggestion explains it instead.
	m = step(t, m, keys("/", "explain O-z4n1ty", "enter")...)
	mustContain(t, m.Screen(), "Unknown command /explain")

	m = step(t, m, keys("esc", "/", "json", "enter")...)
	mustContain(t, m.Screen(), "Unknown command /json")
	m = step(t, m, keys("/", "bogus", "enter")...)
	mustContain(t, m.Screen(), "Unknown command /bogus")

	m = step(t, m, keys("/", "quit")...)
	_, cmd := m.Update(keys("enter")[0])
	if cmd == nil || cmd() != tea.Quit() {
		t.Error("/quit should quit")
	}
}

func TestTUIStopKeepsPreviousResults(t *testing.T) {
	m := loaded(t, 100, 30)
	m = step(t, m, keys("r")...)
	if !m.Loading {
		t.Fatal("r should rescan")
	}
	m = step(t, m, keys("esc")...)
	if !m.Stopping {
		t.Fatal("esc should stop the scan")
	}
	partial := &cli.TuiData{Res: engine.OverviewResult{ScanAge: "just now"}}
	m = step(t, m, cli.LoadedMsg{Data: partial})
	if m.Data == partial || m.Data.Res.ScanAge != "2h ago" {
		t.Error("results of a stopped scan must not replace the previous ones")
	}
	mustContain(t, m.Screen(), "Scan stopped. Showing the previous results.")

	// With nothing to fall back on, say so.
	m = newTestTUI(t, 100, 30)
	m = step(t, m, keys("esc")...)
	m = step(t, m, cli.LoadedMsg{Err: context.Canceled})
	mustContain(t, m.Screen(), "Press r (or /scan) to scan again")
}

func TestTUIQuitWhileLoadingWaitsForEngine(t *testing.T) {
	m := newTestTUI(t, 100, 30)
	next, cmd := m.Update(keys("q")[0])
	m = next.(cli.TuiModel)
	if cmd != nil || !m.Quitting {
		t.Fatal("q while loading should stop the engine first")
	}
	_, cmd = m.Update(cli.LoadedMsg{Err: context.Canceled})
	if cmd == nil || cmd() != tea.Quit() {
		t.Error("quit after the engine returns")
	}
}

func TestThemeDegrades(t *testing.T) {
	for _, c := range []struct {
		p    colorprofile.Profile
		want []string // any one of these starts the colored text
	}{
		{colorprofile.TrueColor, []string{"\x1b[38;2;"}},
		{colorprofile.ANSI256, []string{"\x1b[38;5;"}},
		{colorprofile.ANSI, []string{"\x1b[3", "\x1b[9"}},
	} {
		th := cli.ColorTheme(true, c.p, 80)
		got := th.Badge(model.RiskSafe) + th.Ok.Render("ok")
		found := false
		for _, w := range c.want {
			found = found || strings.Contains(got, w)
		}
		if !found {
			t.Errorf("profile %v: %q lacks any of %q", c.p, got, c.want)
		}
		if c.p == colorprofile.ANSI && strings.Contains(got, "38;2;") {
			t.Errorf("a 16-color terminal got truecolor: %q", got)
		}
	}
	// Plain output has no escapes and no decorations.
	pt := cli.PlainTheme()
	if s := pt.Card("x") + pt.Badge(model.RiskSafe) + pt.Dot(model.RiskSafe) + pt.Command([]string{"brew", "cleanup"}); strings.Contains(s, "\x1b") || strings.Contains(s, "╭") {
		t.Errorf("plain theme decorated: %q", s)
	}
	if got := pt.Meter(50, 100, 10); got != cli.Bar(50, 100, 10) {
		t.Errorf("plain meter = %q", got)
	}
}

func TestFitColumnsKeepsShortColumnsWhole(t *testing.T) {
	cols := []cli.Column{{Title: "ID"}, {Title: "Size", Right: true}, {Title: "Risk"}, {Title: "Suggestion", Flex: true}, {Title: "Why", Wrap: true}}
	rows := [][]string{{"O-ab12cd", "10.7 MB", "CAUTION", "A very long suggestion title that will not fit", "a long explanation that has to wrap onto lines"}}
	out := cli.PlainLayoutTheme().Grid(cols, rows, 70, nil)
	for _, want := range []string{"O-ab12cd", "10.7 MB", "CAUTION", "…"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if w := lipgloss.Width(l); w > 70 {
			t.Errorf("line is %d wide: %q", w, l)
		}
	}
	if strings.Count(out, "\n") < 6 {
		t.Errorf("the wrap cli.Column should wrap:\n%s", out)
	}
}

func TestTUINarrowSuggestionsKeepSizes(t *testing.T) {
	m := step(t, loaded(t, 80, 30), keys("2")...)
	mustContain(t, m.Screen(), "14.2 GB", "~11.0 GB", "RISKY", "Restore")
}

// newIntroTUI is the dashboard as `macdoc` opens it: on the welcome screen.
func newIntroTUI(t *testing.T, w, h int, st cli.IntroStatus) (cli.TuiModel, *[]bool) {
	t.Helper()
	var loads []bool
	deps := &cli.TuiDeps{Load: func(_ context.Context, _ *cli.TuiDeps, rescan bool) (*cli.TuiData, error) {
		loads = append(loads, rescan)
		return tuiFixture(), nil
	}}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	m.Intro, m.IntroStatus = true, st
	return step(t, m, tea.WindowSizeMsg{Width: w, Height: h}), &loads
}

func TestTUIWelcomeScreen(t *testing.T) {
	m, _ := newIntroTUI(t, 110, 45, cli.IntroStatus{HasScan: true, Age: "2h ago", Bytes: 128_000_000_000, Files: 1_031_292})
	if m.Init() != nil {
		t.Fatal("nothing may run before the user chooses")
	}
	out := m.Screen()
	mustContain(t, out, "███╗   ███╗", "Why is my Mac full and slow?", "Last scan 2h ago · 128 GB in 1,031,292 files",
		"▶ scan", "reclaim", "retire", "explore", "vitals",
		"Check your whole Mac", "See what can be cleaned", "Where the space is, as a folder tree",
		"enter run", "q quit")
	for _, gone := range []string{"Read-only unless you confirm", "Nothing leaves your Mac", "Every cleanup can be explained first", "✓ "} {
		if strings.Contains(out, gone) {
			t.Errorf("the welcome screen should not show the %q tick-mark line", gone)
		}
	}
	for _, gone := range []string{"How it works", "From the shell", "1 Overview"} {
		if strings.Contains(out, gone) {
			t.Errorf("the welcome screen should not show %q", gone)
		}
	}
	if n := strings.Count(out, "\n"); n != 44 {
		t.Errorf("view is %d lines; want the window height", n+1)
	}

	// First run: says a scan will happen. Nothing is written under the command
	// box: each explanation sits beside its command, inside the box.
	m, _ = newIntroTUI(t, 70, 24, cli.IntroStatus{})
	narrow := m.Screen()
	mustContain(t, narrow, "◆ macdoc", "No scan yet")
	under := narrow[strings.LastIndex(narrow, "╯")+1:]
	for _, gone := range []string{"First run", "Check your whole Mac"} {
		if strings.Contains(under, gone) {
			t.Errorf("nothing should be written under the command box, but the screen shows %q", gone)
		}
	}
}

func TestTUIWelcomeActions(t *testing.T) {
	// Enter on "scan" always scans afresh, even with an earlier scan.
	m, loads := newIntroTUI(t, 110, 45, cli.IntroStatus{HasScan: true, Age: "1h ago"})
	_, cmd := m.Update(keys("enter")[0])
	runBatch(cmd)
	if len(*loads) != 1 || !(*loads)[0] {
		t.Errorf("enter should rescan: %v", *loads)
	}

	// With no scan yet, "scan" scans straight away.
	m, loads = newIntroTUI(t, 110, 45, cli.IntroStatus{})
	_, cmd = m.Update(keys("enter")[0])
	runBatch(cmd)
	if len(*loads) != 1 || !(*loads)[0] {
		t.Errorf("scan with nothing to reuse should rescan: %v", *loads)
	}

	// The commands sit under their group headings. Arrow down from "scan"
	// lands on "explore" (headings can't be chosen); arrow up wraps to
	// "vitals", last under HEALTH; enter opens its page and esc returns to the
	// welcome screen.
	m, _ = newIntroTUI(t, 110, 45, cli.IntroStatus{})
	mustContain(t, m.Screen(), "DIAGNOSE", "ACT", "ON-DEVICE AI", "CONNECT", "HEALTH")
	if down := step(t, m, keys("down")...); !strings.Contains(down.Screen(), "▶ explore") {
		t.Errorf("arrow down from scan should land on explore:\n%s", down.Screen())
	}
	m = step(t, m, keys("up", "enter")...)
	mustContain(t, m.Screen(), "◆ macdoc", "Vitals")
	if strings.Contains(m.Screen(), "1 Overview") {
		t.Error("the vitals page has no tabs")
	}
	m = step(t, m, keys("esc")...)
	mustContain(t, m.Screen(), "reclaim", "vitals")

	// ? opens the help.
	m, _ = newIntroTUI(t, 110, 45, cli.IntroStatus{})
	m = step(t, m, keys("?")...)
	mustContain(t, m.Screen(), "Keys", "Commands", "Safety")

	// /vitals runs on its own: no scan, no loading, and the welcome screen is
	// still there when the page closes.
	m, loads = newIntroTUI(t, 110, 45, cli.IntroStatus{})
	m = step(t, m, keys("/", "vitals", "enter")...)
	if !m.Intro || m.Loading || m.Overlay == cli.OverlayNone || len(*loads) != 0 {
		t.Errorf("/vitals from the welcome screen: intro=%v loading=%v overlay=%d loads=%v", m.Intro, m.Loading, m.Overlay, *loads)
	}
	m = step(t, m, keys("esc")...)
	mustContain(t, m.Screen(), "▶ scan")

	m, _ = newIntroTUI(t, 110, 45, cli.IntroStatus{})
	if _, cmd := m.Update(keys("q")[0]); cmd == nil || cmd() != tea.Quit() {
		t.Error("q quits from the welcome screen")
	}
}

// /reclaim and /retire need the latest scan, and they read it on their own:
// they never tell the person to check the Mac first.
func TestTUIReclaimRunsOnItsOwn(t *testing.T) {
	m, loads := newIntroTUI(t, 110, 45, cli.IntroStatus{HasScan: true, Age: "1h ago"})
	next, cmd := m.RunCommand("/reclaim")
	got := next.(cli.TuiModel)
	if !got.Loading || cmd == nil || strings.Contains(got.Flash, "Check") {
		t.Fatalf("/reclaim with no data should load by itself: loading=%v flash=%q", got.Loading, got.Flash)
	}
	mustContain(t, got.Screen(), "Reclaim")
	if strings.Contains(got.Screen(), "1 Overview") {
		t.Error("loading for /reclaim shows no tabs")
	}
	runBatch(cmd)
	if len(*loads) != 1 || !(*loads)[0] {
		t.Errorf("reclaim never works from a stored scan, it should rescan: %v", *loads)
	}
	done := step(t, got, cli.LoadedMsg{Data: tuiFixture()})
	if strings.Contains(done.Screen(), "What do you want to clean?") {
		t.Error("after the scan /reclaim must not ask what to clean")
	}
}

// runBatch runs a command and the commands it batches (the engine load and
// a spinner tick).
func runBatch(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	if b, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range b {
			if c != nil {
				c()
			}
		}
	}
}

func TestFitColumnsKeepsWordsWhole(t *testing.T) {
	cols := []cli.Column{{Title: "Project", Wrap: true}, {Title: "Folders", Wrap: true}}
	rows := [][]string{{"~/code/a-rather-long-project-name and more", "node_modules 416 MB · ios/Pods 300 MB"}}
	out := cli.PlainLayoutTheme().Grid(cols, rows, 60, nil)
	mustContain(t, out, "~/code/a-rather-long-project-name", "node_modules 416 MB")
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if w := lipgloss.Width(l); w > 60 {
			t.Errorf("line is %d wide: %q", w, l)
		}
	}
	// Too narrow for whole words: it still fits, splitting words.
	out = cli.PlainLayoutTheme().Grid(cols, rows, 40, nil)
	for _, l := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if w := lipgloss.Width(l); w > 40 {
			t.Errorf("narrow: line is %d wide: %q", w, l)
		}
	}
}

// Every / command is reachable in the menu: all shown when there's room,
// scrolled into view on short windows.
func TestTUIPaletteShowsEveryCommand(t *testing.T) {
	m := step(t, loaded(t, 100, 40), keys("/")...)
	out := m.Screen()
	for _, c := range cli.SlashCommands {
		mustContain(t, out, "/"+c.Name)
	}
	if !strings.Contains(out, "/scan") || strings.Index(out, "/scan") > strings.Index(out, "/vitals") {
		t.Error("/scan should be listed near the top")
	}

	last := "/" + cli.SlashCommands[len(cli.SlashCommands)-1].Name
	m = step(t, loaded(t, 100, 12), keys("/")...)
	if strings.Contains(m.Screen(), last) {
		t.Error("a short window can't show every command at once")
	}
	for range cli.SlashCommands {
		m = step(t, m, keys("down")...)
	}
	mustContain(t, m.Screen(), "▸ "+last)
	if n := strings.Count(m.Screen(), "\n"); n != 11 { // 12 rows
		t.Errorf("view is %d lines; want the window height", n+1)
	}
}

func TestWelcomePaletteFitsWindow(t *testing.T) {
	for _, h := range []int{14, 24, 40} {
		m, _ := newIntroTUI(t, 100, h, cli.IntroStatus{})
		m = step(t, m, keys("/")...)
		if n := strings.Count(m.Screen(), "\n"); n != h-1 {
			t.Errorf("h=%d: view is %d lines", h, n+1)
		}
		mustContain(t, m.Screen(), "/scan")
	}
}

// A fresh scan marks nothing: the first column of the Suggestions table starts empty, and
// only what the person ticks with space is marked.
func TestPickerStartsWithNothingMarked(t *testing.T) {
	m := loaded(t, 120, 40)
	if len(m.Items()) == 0 {
		t.Fatal("fixture has no suggestions; the test checks nothing")
	}
	if len(m.Marked) != 0 {
		t.Errorf("a fresh scan should mark nothing, got %v", m.Marked)
	}
}

// /retire reads the software inventory in the background and shows it in
// an overlay; esc closes it. Reading is replaced by a fake here.
func TestTUIInstalledCommand(t *testing.T) {
	deps := &cli.TuiDeps{Home: "/Users/me",
		Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil },
		Software: func(context.Context, *cli.TuiDeps) (engine.SoftwareResult, error) {
			return engine.SoftwareResult{
				Software:     []engine.SoftwareEntry{{ID: "app:com.figma.Desktop", Name: "Figma", Kind: "app", Version: "124.3", Bytes: 500, Folders: []engine.OwnedFolder{{Path: "/x", Bytes: 500}}, CoveredBy: []string{}}},
				Unattributed: []engine.OwnedFolder{}, New: []string{}, Sources: []engine.SourceState{{Source: "apps", State: "ok"}},
			}, nil
		}}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30}, cli.LoadedMsg{Data: tuiFixture()})

	m = openInstalled(t, m)
	mustContain(t, m.Screen(), "Installed software", "Figma")
	m = step(t, m, keys("esc")...)
	if strings.Contains(m.Screen(), "Figma") {
		t.Error("esc should close the software list")
	}
}

// softwareFixture is a fixed software inventory: Docker has a cleanup, Notion
// has data but no cleanup, and pipx is a program with no data.
func softwareFixture() engine.SoftwareResult {
	return engine.SoftwareResult{
		Software: []engine.SoftwareEntry{
			{ID: "bundle:com.docker.docker", Name: "Docker", Kind: "app", Version: "4.30", Bytes: 900_000_000,
				Folders:   []engine.OwnedFolder{{Path: "/Users/me/Library/Containers/com.docker.docker", Bytes: 900_000_000, Confidence: 0.9, Evidence: "bundle id"}},
				CoveredBy: []string{"docker.bc"}},
			{ID: "app:com.notion.id", Name: "Notion", Kind: "app", Version: "7.4", Bytes: 4_900_000_000,
				Folders:   []engine.OwnedFolder{{Path: "/Users/me/Library/Caches/notion", Bytes: 4_900_000_000, Confidence: 0.6, Evidence: "name"}},
				CoveredBy: []string{}},
			{ID: "tool:pipx", Name: "pipx", Kind: "tool", Folders: []engine.OwnedFolder{}, CoveredBy: []string{}},
		},
		Unattributed: []engine.OwnedFolder{{Path: "/Users/me/Downloads", Bytes: 723_000_000}},
		New:          []string{"tool:pipx"},
		Sources:      []engine.SourceState{{Source: "apps", State: "ok"}},
	}
}

// softwareModel is the dashboard with that inventory.
func softwareModel(t *testing.T) cli.TuiModel {
	t.Helper()
	deps := &cli.TuiDeps{Home: "/Users/me",
		Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil },
		Software: func(context.Context, *cli.TuiDeps) (engine.SoftwareResult, error) {
			return softwareFixture(), nil
		}}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	return step(t, m, tea.WindowSizeMsg{Width: 120, Height: 60}, cli.LoadedMsg{Data: tuiFixture()})
}

// openInstalled runs /retire and feeds back the inventory it reads. The
// read comes with a spinner tick in a batch, as the program delivers it.
func openInstalled(t *testing.T, m cli.TuiModel) cli.TuiModel {
	t.Helper()
	next, cmd := m.RunCommand("/retire")
	if cmd == nil {
		t.Fatal("/retire should read the inventory")
	}
	m = next.(cli.TuiModel)
	msg := cmd()
	b, ok := msg.(tea.BatchMsg)
	if !ok {
		return step(t, m, msg)
	}
	for _, c := range b {
		if c == nil {
			continue
		}
		if sm, ok := c().(cli.SoftwareMsg); ok {
			m = step(t, m, sm)
		}
	}
	return m
}

// The Retire list says nothing about recipes or advice, and the filters narrow it:
// deletable (apps and programs with a data folder), new, and all.
func TestTUIRetireListHasNoRecipeOrAdviceAndFilters(t *testing.T) {
	m := openInstalled(t, softwareModel(t))
	mustContain(t, m.Screen(), "Installed software", "New since last scan: pipx", "deletable · 2 of 3", "Docker", "Notion")
	m = step(t, m, keys("f")...)
	mustContain(t, m.Screen(), "new · 1 of 3")
	m = step(t, m, keys("f")...)
	mustContain(t, m.Screen(), "all · 3 of 3")
	for _, gone := range []string{"recipe", "advisory", "Advisory", "cleanup", "Cleanup", "mark"} {
		if strings.Contains(m.Screen(), gone) {
			t.Errorf("the Retire list should not mention %q:\n%s", gone, m.Screen())
		}
	}
}

// retireModel is the Retire list with a plan and a removal that are fakes: the plan
// holds what the dashboard asked for, and Remove records what it was given.
func retireModel(t *testing.T) (cli.TuiModel, *[]planner.Selector, *[]model.Plan, string) {
	t.Helper()
	apps := t.TempDir()
	if err := os.Mkdir(filepath.Join(apps, "Notion.app"), 0o755); err != nil {
		t.Fatal(err)
	}
	m := openInstalled(t, softwareModel(t))
	m.Deps.AppDirs = []string{apps}
	var asked []planner.Selector
	var removed []model.Plan
	m.Deps.MakePlan = func(_ *cli.TuiDeps, sel planner.Selector, pre *engine.OpportunityResult) (engine.PlanResult, error) {
		asked = append(asked, sel)
		res := samplePlan()
		res.Plan.Items, res.Refused = nil, nil
		for _, op := range pre.Opportunities {
			res.Plan.Items = append(res.Plan.Items, model.PlanItem{OpportunityID: op.ID, RecipeID: op.RecipeID, Title: op.Title,
				Target: op.Target, ExpectedBytes: op.Bytes.Value, BytesSource: op.Bytes.Source, Risk: op.Risk, Method: op.Method})
		}
		return res, nil
	}
	m.Deps.Remove = func(_ *cli.TuiDeps, p model.Plan, _ func(executor.Event)) (executor.Report, error) {
		removed = append(removed, p)
		rep := executor.Report{PlanID: p.ID}
		for _, it := range p.Items {
			rep.Items = append(rep.Items, executor.ItemResult{Item: it, Outcome: executor.OutcomeDone, Deleted: true})
		}
		return rep, nil
	}
	return m, &asked, &removed, apps
}

// Enter on a program asks Delete or Cancel and lists what goes: the app and its
// data folder. Cancel (esc) deletes nothing and returns to the list; Enter deletes,
// and the program leaves the list. There is no risk label, no code to type and no
// recipe wording anywhere in it.
func TestTUIRetireEnterAsksDeleteOrCancel(t *testing.T) {
	m, asked, removed, apps := retireModel(t)
	m = step(t, m, keys("down")...) // Notion
	m = press(t, m, "enter")
	if len(*asked) != 1 || len(*removed) != 0 {
		t.Fatalf("Enter should only ask: plans %d, removals %d", len(*asked), len(*removed))
	}
	out := m.Screen()
	mustContain(t, out, "Delete Notion?", "Retire", filepath.Join(apps, "Notion"), "~/Library/Caches/notion", "4.9 GB", "Enter delete", "esc cancel")
	for _, gone := range []string{"RISKY", "CAUTION", "SAFE", "recipe", "Type O-", "advis"} {
		if strings.Contains(out, gone) {
			t.Errorf("the Delete box should not show %q:\n%s", gone, out)
		}
	}

	m = press(t, m, "esc")
	if len(*removed) != 0 || !strings.Contains(m.Screen(), "Installed software") || !strings.Contains(m.Flash, "Nothing was removed") {
		t.Fatalf("esc should cancel and go back to the list: removals %d, flash %q", len(*removed), m.Flash)
	}

	m = press(t, m, "enter")
	m = press(t, m, "enter")
	if len(*removed) != 1 || len((*removed)[0].Items) != 2 {
		t.Fatalf("Enter should delete the app and its data folder: %+v", *removed)
	}
	for _, it := range (*removed)[0].Items {
		if it.RecipeID != "retire.program" {
			t.Errorf("unexpected entry %+v", it)
		}
	}
	if strings.Contains(m.Screen(), "Notion") || !strings.Contains(m.Screen(), "Installed software") {
		t.Errorf("a deleted program leaves the list, and the list stays open:\n%s", m.Screen())
	}
	mustContain(t, m.Flash, "Removed 2 of 2")
}

// A program with no app and no data folder has nothing to delete: Enter says so and
// plans nothing.
func TestTUIRetireNothingToDelete(t *testing.T) {
	m, asked, removed, _ := retireModel(t)
	m = step(t, m, keys("f")...) // new: pipx, a program with no data
	m = press(t, m, "enter")
	if len(*asked) != 0 || len(*removed) != 0 {
		t.Fatalf("nothing to delete should plan nothing: plans %d", len(*asked))
	}
	mustContain(t, m.Flash, "nothing to delete for pipx")
}

// Regression: while the inventory is read the view opens at once, shows a
// spinner and the time so far, and esc closes it. The result is kept, but the
// view doesn't reopen by itself.
func TestTUIInstalledShowsLoadingState(t *testing.T) {
	m := softwareModel(t)
	next, cmd := m.RunCommand("/retire")
	if cmd == nil {
		t.Fatal("/retire should start the read")
	}
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "Reading installed software", "esc closes this view")
	m = step(t, m, keys("esc")...)
	if m.Overlay != cli.OverlayNone {
		t.Errorf("esc should close the view while reading: overlay=%v", m.Overlay)
	}
}

// The tab row is left out of overlays, where its keys don't work, and comes
// back when the overlay closes.
func TestTUITabsHiddenInOverlays(t *testing.T) {
	m := openInstalled(t, softwareModel(t))
	if strings.Contains(m.Screen(), "2 Suggestions") {
		t.Error("the tab row should not show over the installed view")
	}
	m = step(t, m, keys("esc")...)
	mustContain(t, m.Screen(), "2 Suggestions")
}

// Regression: in a short window the arrow keys must reach the tables below the
// program list. They used to move the cursor only, so "Folders no software
// explains" and "Discovery" could not be scrolled to.
func TestTUIInstalledArrowsReachLowerTables(t *testing.T) {
	m := softwareModel(t)
	m = step(t, m, tea.WindowSizeMsg{Width: 120, Height: 14})
	m = openInstalled(t, m)
	if !strings.Contains(m.Screen(), "Installed software") || strings.Contains(m.Screen(), "Notion") {
		t.Fatal("the window is too short to show the list at once; the test needs its last row below the fold")
	}
	for i := 0; i < 40; i++ {
		m = step(t, m, keys("down")...)
	}
	mustContain(t, m.Screen(), "Notion")
	for i := 0; i < 40; i++ {
		m = step(t, m, keys("up")...)
	}
	mustContain(t, m.Screen(), "Installed software")
}

// exploreModel is the dashboard with a two-level fake scan: home holds a
// folder, a file and a remainder; the folder holds one file.
func exploreModel(t *testing.T) cli.TuiModel {
	t.Helper()
	size := func(n int64) *int64 { return &n }
	home := engine.ExploreResult{Path: "/Users/me", Parent: "/Users", Bytes: size(900), Status: "complete",
		Entries: []engine.ExploreEntry{
			{Name: "Caches", Path: "/Users/me/Caches", Kind: "dir", Bytes: 500, Share: 0.55},
			{Name: "big.bin", Path: "/Users/me/big.bin", Kind: "file", Bytes: 300, Share: 0.33},
			{Name: "smaller items", Kind: "other", Bytes: 100, Share: 0.11},
		},
		LargestFiles: []engine.ExploreEntry{{Name: "big.bin", Path: "/Users/me/big.bin", Kind: "file", Bytes: 300}}}
	caches := engine.ExploreResult{Path: "/Users/me/Caches", Parent: "/Users/me", Bytes: size(500), Status: "complete",
		Entries:      []engine.ExploreEntry{{Name: "inner.db", Path: "/Users/me/Caches/inner.db", Kind: "file", Bytes: 500, Share: 1}},
		LargestFiles: []engine.ExploreEntry{}}
	deps := &cli.TuiDeps{Home: "/Users/me",
		Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil },
		Explore: func(_ context.Context, _ *cli.TuiDeps, path string) (engine.ExploreResult, error) {
			if path == "/Users/me/Caches" {
				return caches, nil
			}
			return home, nil
		}}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	return step(t, m, tea.WindowSizeMsg{Width: 120, Height: 40}, cli.LoadedMsg{Data: tuiFixture()})
}

// Enter on the Space tab opens the explorer at home as a tree: enter or → opens
// a folder in place, ← closes it, Enter on a file explains, Backspace goes up,
// esc closes. There is no "biggest files" table, and no tabs.
func TestTUIExplorerNavigation(t *testing.T) {
	m := exploreModel(t)
	m = step(t, m, keys("4", "enter")...)
	mustContain(t, m.Screen(), "◆ macdoc", "Explore", "▸ Caches/", "big.bin", "smaller items", "├─", "└─", "55.0%")
	for _, gone := range []string{"Biggest files below", "1 Overview"} {
		if strings.Contains(m.Screen(), gone) {
			t.Errorf("the explorer should not show %q", gone)
		}
	}
	m = step(t, m, keys("enter")...) // open the folder in place
	mustContain(t, m.Screen(), "▾ Caches/", "inner.db", "big.bin", "smaller items", "│")
	m = step(t, m, keys("down", "enter")...) // on the file inside
	mustContain(t, m.Flash, "Only folders open")
	m = step(t, m, keys("left")...) // a file: jump to its folder
	m = step(t, m, keys("left")...) // close it
	if strings.Contains(m.Screen(), "inner.db") {
		t.Error("← should close the folder")
	}
	m = step(t, m, keys("backspace")...)
	mustContain(t, m.Screen(), "smaller items")
	m = step(t, m, keys("esc")...)
	if strings.Contains(m.Screen(), "big.bin") {
		t.Error("esc should close the explorer")
	}
}

// statusModel is the dashboard with a fake live reading.
func statusModel(t *testing.T) (cli.TuiModel, *int) {
	t.Helper()
	reads := 0
	deps := &cli.TuiDeps{Home: "/Users/me",
		Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil },
		Status: func(context.Context, *cli.TuiDeps) engine.StatusResult {
			reads++
			return engine.StatusResult{Score: 83, Reasons: []string{"-10 memory pressure is warn", "-7 something else"},
				CPU: &probe.CPU{UsagePercent: 42, Load1: 1.5, LogicalCores: 8}}
		}}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	return step(t, m, tea.WindowSizeMsg{Width: 120, Height: 50}, cli.LoadedMsg{Data: tuiFixture()}), &reads
}

// deliverStatus runs the commands batched with a key press and feeds back the
// live reading, as the program does.
func deliverStatus(t *testing.T, m cli.TuiModel, cmd tea.Cmd) cli.TuiModel {
	t.Helper()
	if cmd == nil {
		return m
	}
	msg := cmd()
	b, ok := msg.(tea.BatchMsg)
	if !ok { // a batch of one command is that command
		if sm, ok := msg.(cli.StatusMsg); ok {
			return step(t, m, sm)
		}
		return m
	}
	for _, c := range b {
		if c == nil {
			continue
		}
		if sm, ok := c().(cli.StatusMsg); ok {
			m = step(t, m, sm)
		}
	}
	return m
}

// openVitals types /vitals and returns the model and the command that takes
// the first live reading.
func openVitals(t *testing.T, m cli.TuiModel) (cli.TuiModel, tea.Cmd) {
	t.Helper()
	m = step(t, m, keys("/", "vitals")...)
	next, cmd := m.Update(keys("enter")[0])
	return next.(cli.TuiModel), cmd
}

// Opening the vitals page takes one live reading and shows its score and
// reasons; a second update while one is running does not start another. The
// page has no findings table and no memory question.
func TestTUIVitalsPageShowsALiveReading(t *testing.T) {
	m, reads := statusModel(t)
	m, cmd := openVitals(t, m)
	if cmd == nil {
		t.Fatal("opening the vitals page should start a live reading")
	}
	if _, again := m.Update(tea.WindowSizeMsg{Width: 120, Height: 50}); again != nil {
		t.Error("a reading is already running; no second one should start")
	}
	m = deliverStatus(t, m, cmd)
	mustContain(t, m.Screen(), "Vitals", "CPU")
	for _, gone := range []string{"Health 83 / 100", "-10 memory pressure is warn", "-7 something else"} {
		if strings.Contains(m.Screen(), gone) {
			t.Errorf("the live Vitals tab has no Health section, but shows %q", gone)
		}
	}
	for _, gone := range []string{"Findings", "Is memory slowing it down?", "1 Overview"} {
		if strings.Contains(m.Screen(), gone) {
			t.Errorf("the vitals page should not show %q", gone)
		}
	}
	if strings.Contains(m.Screen(), "slowing your Mac down") {
		t.Error("with normal memory there is no alert")
	}
	if *reads != 1 {
		t.Errorf("took %d readings, want 1", *reads)
	}
}

// Memory is shown as a red alert only when it is what slows the Mac down.
func TestTUIVitalsAlertsOnlyWhenMemoryIsTight(t *testing.T) {
	for _, tc := range []struct {
		pressure probe.Pressure
		alert    bool
	}{{probe.PressureNormal, false}, {probe.PressureWarn, true}, {probe.PressureCritical, true}} {
		deps := &cli.TuiDeps{Home: "/Users/me", Status: func(context.Context, *cli.TuiDeps) engine.StatusResult {
			return engine.StatusResult{Score: 70, Report: probe.Report{Memory: probe.Memory{TotalBytes: 8 << 30, FreePercent: 10, Pressure: tc.pressure}}}
		}}
		m := step(t, cli.NewTUIModel(deps, cli.PlainLayoutTheme()), tea.WindowSizeMsg{Width: 120, Height: 50})
		m, cmd := openVitals(t, m)
		m = deliverStatus(t, m, cmd)
		got := strings.Contains(m.Screen(), "Memory is slowing your Mac down")
		if got != tc.alert {
			t.Errorf("pressure %s: alert shown = %v, want %v\n%s", tc.pressure, got, tc.alert, m.Screen())
		}
	}
}

// Other tabs never poll.
func TestTUIOtherTabsDoNotPollTheLiveStatus(t *testing.T) {
	m, reads := statusModel(t)
	for _, k := range []string{"1", "2", "3", "4", "5"} {
		next, cmd := m.Update(keys(k)[0])
		m = next.(cli.TuiModel)
		if cmd != nil {
			t.Errorf("tab %s started a command; only the Health tab reads the live status", k)
		}
	}
	if *reads != 0 {
		t.Errorf("took %d readings on other tabs", *reads)
	}
}

// A reading is followed by a wait, not by the next reading: right after one
// arrives, the only command is the tick that sleeps, never another read.
func TestTUILiveStatusWaitsBetweenReadings(t *testing.T) {
	m, reads := statusModel(t)
	m, cmd := openVitals(t, m)
	m = deliverStatus(t, m, cmd)
	_, after := m.Update(cli.StatusMsg{Res: engine.StatusResult{Score: 90}})
	if after == nil {
		t.Fatal("a reading should schedule the next one")
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- after() }()
	select {
	case msg := <-done:
		if _, isBatch := msg.(tea.BatchMsg); isBatch {
			t.Error("a reading started the next one at once; it must wait for the tick")
		}
	case <-time.After(300 * time.Millisecond): // the tick is sleeping: correct
	}
	if *reads != 1 {
		t.Errorf("took %d readings, want 1", *reads)
	}
}

// The palette lists the new features, and each opens from the / command:
// /status shows the Health tab's live block, /explore opens the explorer
// (with an optional folder), /refresh lists the steps with their IDs.
func TestTUIPaletteOpensTheNewFeatures(t *testing.T) {
	names := map[string]bool{}
	for _, c := range cli.SlashCommands {
		names[c.Name] = true
	}
	for _, want := range []string{"vitals", "explore", "retire"} {
		if !names[want] {
			t.Errorf("/%s is missing from the palette", want)
		}
	}

	m, _ := statusModel(t)
	next, _ := m.RunCommand("/vitals")
	mustContain(t, next.(cli.TuiModel).Screen(), "Vitals")

	em := exploreModel(t)
	next, _ = em.RunCommand("/explore")
	mustContain(t, next.(cli.TuiModel).Screen(), "▸ Caches/", "smaller items")
	next, _ = em.RunCommand("/explore /Users/me/Caches")
	mustContain(t, next.(cli.TuiModel).Screen(), "inner.db")
}

// Explore and vitals run on their own: with no dashboard data
// they open their page instead of asking for a check first.
func TestTUIStandaloneCommandsNeedNoScan(t *testing.T) {
	size := int64(10)
	deps := &cli.TuiDeps{Home: "/Users/me",
		Explore: func(context.Context, *cli.TuiDeps, string) (engine.ExploreResult, error) {
			return engine.ExploreResult{Path: "/Users/me", Bytes: &size, Status: "complete"}, nil
		},
	}
	m := step(t, cli.NewTUIModel(deps, cli.PlainLayoutTheme()), tea.WindowSizeMsg{Width: 110, Height: 30})
	for c, want := range map[string]string{"/explore": "Explore", "/vitals": "Vitals"} {
		next, _ := m.RunCommand(c)
		got := next.(cli.TuiModel)
		if got.Overlay == cli.OverlayNone || strings.Contains(got.Flash, "Check") {
			t.Errorf("%s: overlay %d flash %q; it should open without a scan", c, got.Overlay, got.Flash)
			continue
		}
		mustContain(t, got.Screen(), want)
	}
}

// /help and /quit are not in the menu;
// the footer shows them while typing, and typing them still works.
func TestTUIReclaimAndHelpQuitInTheFooter(t *testing.T) {
	m := loaded(t, 100, 40)
	typing := step(t, m, keys("/")...)
	out := typing.Screen()
	for _, c := range cli.SlashCommands {
		if c.Name == "help" || c.Name == "quit" {
			t.Errorf("/%s should not be a menu entry", c.Name)
		}
	}
	mustContain(t, out, "/reclaim", "/help help", "/quit quit")

	next, _ := m.RunCommand("/help")
	if next.(cli.TuiModel).Overlay == cli.OverlayNone {
		t.Error("typing /help should still open the help")
	}
	if _, cmd := m.RunCommand("/quit"); cmd == nil || cmd() != tea.Quit() {
		t.Error("typing /quit should still quit")
	}
}

// /overview is not a menu entry (the 1 key opens the Overview tab), but typing
// it still works.
func TestTUIOverviewIsNotInTheMenuButStillTypes(t *testing.T) {
	for _, c := range cli.SlashCommands {
		if c.Name == "overview" {
			t.Error("/overview should not be a menu entry")
		}
	}
	m := step(t, loaded(t, 100, 40), keys("4")...) // away from Overview
	next, _ := m.RunCommand("/overview")
	if got := next.(cli.TuiModel).Tab; got != 0 { // 0 is the Overview tab
		t.Errorf("typed /overview opened tab %d, want Overview (0)", got)
	}
}

// /scan always scans afresh, with or without an earlier scan, and leaves the
// welcome screen.
func TestTUIScanAlwaysScansFresh(t *testing.T) {
	m := loaded(t, 100, 40)
	next, cmd := m.RunCommand("/scan")
	got := next.(cli.TuiModel)
	if cmd == nil || !got.Loading || got.Overlay != cli.OverlayNone {
		t.Fatalf("/scan should scan at once: overlay %d loading %v", got.Overlay, got.Loading)
	}

	w, _ := newIntroTUI(t, 110, 45, cli.IntroStatus{HasScan: true, Age: "3h ago", Bytes: 5_000_000_000})
	next, _ = w.RunCommand("/scan")
	if g := next.(cli.TuiModel); g.Intro || !g.Loading || g.Overlay != cli.OverlayNone {
		t.Errorf("/scan from the welcome screen: intro %v overlay %d loading %v", g.Intro, g.Overlay, g.Loading)
	}
}

// reclaimModel is the dashboard with a fake plan maker, so Enter on the
// checkbox list can start sealing a plan.
func reclaimModel(t *testing.T) cli.TuiModel {
	t.Helper()
	m := loaded(t, 110, 40)
	m.Deps.MakePlan = func(*cli.TuiDeps, planner.Selector, *engine.OpportunityResult) (engine.PlanResult, error) {
		return samplePlan(), nil
	}
	return m
}

// reclaimPage runs /reclaim the way the dashboard does: it rescans, then shows
// the list. The fake plan maker plans exactly the selected suggestions, and sel
// holds the last selection it was given.
func reclaimPage(t *testing.T, m cli.TuiModel) (page cli.TuiModel, sel *planner.Selector) {
	t.Helper()
	sel = &planner.Selector{}
	ops := slices.Clone(m.Data.Res.Opportunities.Opportunities)
	m.Deps.MakePlan = func(_ *cli.TuiDeps, s planner.Selector, _ *engine.OpportunityResult) (engine.PlanResult, error) {
		*sel = s
		res := samplePlan()
		res.Plan.Items = nil
		for _, op := range ops {
			if slices.Contains(s.IDs, op.ID) {
				res.Plan.Items = append(res.Plan.Items, model.PlanItem{OpportunityID: op.ID, Title: op.Title, Risk: op.Risk,
					ExpectedBytes: op.Bytes.Value, BytesSource: op.Bytes.Source, Method: model.MethodQuarantine, Target: "/Users/me/p/" + op.ID})
			}
		}
		return res, nil
	}
	m.Deps.Remove = func(_ *cli.TuiDeps, p model.Plan, _ func(executor.Event)) (executor.Report, error) {
		rep := executor.Report{PlanID: p.ID}
		for _, it := range p.Items {
			rep.Items = append(rep.Items, executor.ItemResult{Item: it, Outcome: executor.OutcomeDone, Deleted: true})
		}
		return rep, nil
	}
	next, _ := m.RunCommand("/reclaim")
	got := next.(cli.TuiModel)
	if !got.Loading {
		t.Fatal("/reclaim should rescan first")
	}
	next, cmd := got.Update(cli.LoadedMsg{Data: m.Data})
	if cmd != nil {
		if msg := cmd(); msg != nil {
			next, _ = next.Update(msg)
		}
	}
	return next.(cli.TuiModel), sel
}

// confirmBox presses Enter on the list and delivers the sealed plan.
func confirmBox(t *testing.T, m cli.TuiModel) cli.TuiModel {
	t.Helper()
	next, cmd := m.Update(keys("enter")[0])
	if cmd == nil {
		t.Fatalf("Enter should seal a plan: %q", next.(cli.TuiModel).Flash)
	}
	return step(t, next.(cli.TuiModel), cmd())
}

// removable is the listed suggestions of the SAFE and CAUTION risk types.
func removable(ops []model.Opportunity) []string {
	var ids []string
	for _, op := range ops {
		if op.Method != model.MethodAdvise && (op.Risk == model.RiskSafe || op.Risk == model.RiskCaution) {
			ids = append(ids, op.ID)
		}
	}
	return ids
}

// After its scan, /reclaim lists what it found and removes nothing: nothing is
// selected and no plan is made until the person asks.
func TestTUIReclaimListsAndRemovesNothing(t *testing.T) {
	got, sel := reclaimPage(t, loaded(t, 120, 40))
	out := got.Screen()
	if got.Overlay == cli.OverlayRemove || len(sel.IDs) != 0 || len(got.Marked) != 0 {
		t.Fatalf("/reclaim must not act on its own: overlay %d selected %v marked %v", got.Overlay, sel.IDs, got.Marked)
	}
	mustContain(t, out, "Reclaim", "space tick", "a select all", "enter remove")
	for _, op := range got.Items() {
		mustContain(t, out, op.Title)
	}
	if strings.Contains(out, "1 Overview") {
		t.Error("the reclaim page has no tabs")
	}
}

// The list says that ADVICE items can't be removed, only when it has one.
func TestTUIReclaimNotesThatAdviceCannotBeRemoved(t *testing.T) {
	const note = "*** ADVICE items can't be removed by macdoc"
	for _, risk := range []model.Risk{model.RiskAdvise, model.RiskSafe} {
		m := loaded(t, 120, 40)
		m.Data.Res.Opportunities.Opportunities = []model.Opportunity{{ID: "O-note01", RecipeID: "x.note", Title: "Old thing",
			Risk: risk, Method: model.MethodAdvise}}
		page, _ := reclaimPage(t, m)
		if got, want := strings.Contains(page.Screen(), note), risk == model.RiskAdvise; got != want {
			t.Errorf("%s: note shown = %v, want %v", risk, got, want)
		}
		if risk == model.RiskAdvise && strings.Index(page.Screen(), note) < strings.Index(page.Screen(), "Filters") {
			t.Error("the note should sit below the filter box")
		}
	}
}

// Enter removes just the selected item, after the confirmation box, and comes
// back to the list without it.
func TestTUIReclaimRemovesOneItem(t *testing.T) {
	page, sel := reclaimPage(t, loaded(t, 120, 40))
	first := page.Items()[0].ID
	box := confirmBox(t, page)
	if !slices.Equal(sel.IDs, []string{first}) {
		t.Fatalf("selected %v, want only %s", sel.IDs, first)
	}
	mustContain(t, box.Screen(), "Remove 1 item", "Enter remove")
	next, run := box.Update(keys("enter")[0])
	done := feedBatch(t, next.(cli.TuiModel), run().(tea.BatchMsg))
	if done.Overlay == cli.OverlayRemove || done.Overlay == cli.OverlayNone {
		t.Fatalf("should be back on the reclaim page: overlay %d", done.Overlay)
	}
	for _, op := range done.Items() {
		if op.ID == first {
			t.Error("the removed item is still listed")
		}
	}
}

// Space picks any set of items.
func TestTUIReclaimRemovesPickedItems(t *testing.T) {
	page, sel := reclaimPage(t, loaded(t, 120, 40))
	if len(removable(page.Items())) < 2 {
		t.Fatal("the fixture needs two removable items")
	}
	page = step(t, page, keys(" ", " ")...) // each space marks and moves down
	confirmBox(t, page)
	if len(sel.IDs) != 2 {
		t.Errorf("selected %v, want the two marked items", sel.IDs)
	}
}

// a selects every SAFE and CAUTION item, never a RISKY or advice one, and a
// second a clears the selection. esc cancels the box and keeps the selection.
func TestTUIReclaimSelectAll(t *testing.T) {
	m := loaded(t, 120, 40)
	m.Data.Res.Opportunities.Opportunities = append(m.Data.Res.Opportunities.Opportunities, model.Opportunity{
		ID: "O-risk01", RecipeID: "x.leftovers", Title: "Old project data", Risk: model.RiskRisky, Method: model.MethodQuarantine})
	page, sel := reclaimPage(t, m)
	want := removable(page.Items())
	all := step(t, page, keys("a")...)
	if len(all.Marked) != len(want) || all.Marked["O-risk01"] {
		t.Fatalf("marked %v, want %v", all.Marked, want)
	}
	box := confirmBox(t, all)
	if !slices.Equal(sel.IDs, want) {
		t.Errorf("selected %v, want %v", sel.IDs, want)
	}
	back := step(t, box, keys("esc")...)
	if len(back.Marked) != len(want) {
		t.Errorf("cancel should keep the selection: %v", back.Marked)
	}
	if cleared := step(t, back, keys("a")...); len(cleared.Marked) != 0 {
		t.Errorf("a again should clear it: %v", cleared.Marked)
	}
}

// filterPage is the reclaim page over two tools and three risk types.
func filterPage(t *testing.T, w int) (page cli.TuiModel, sel *planner.Selector) {
	t.Helper()
	m := loaded(t, w, 40)
	op := func(id, title, tool string, risk model.Risk) model.Opportunity {
		return model.Opportunity{ID: id, RecipeID: "x." + id, Title: title, Toolchain: tool, Risk: risk, Method: model.MethodQuarantine,
			Bytes: model.Bytes{Value: 1_000_000_000, Source: model.SourceMeasured}, Restore: model.Restore{Kind: model.RestoreRebuild}}
	}
	m.Data.Res.Opportunities.Opportunities = []model.Opportunity{
		op("O-dock01", "Docker cache", "docker", model.RiskSafe),
		op("O-xcod01", "Derived data", "xcode", model.RiskSafe),
		op("O-xcod02", "Simulators", "xcode", model.RiskCaution),
		op("O-xcod03", "Old project data", "xcode", model.RiskRisky),
	}
	return reclaimPage(t, m)
}

// markedIDs are the selected items, sorted.
func markedIDs(m cli.TuiModel) []string {
	return slices.Sorted(maps.Keys(m.Marked))
}

// screenLine is the screen line that holds text.
func screenLine(t *testing.T, m cli.TuiModel, text string) string {
	t.Helper()
	for _, l := range strings.Split(m.Screen(), "\n") {
		if strings.Contains(l, text) {
			return l
		}
	}
	t.Fatalf("no line with %q:\n%s", text, m.Screen())
	return ""
}

// Each item has a checkbox that space ticks, under a row for all SAFE and
// CAUTION ones. There is no filter box.
func TestTUIReclaimCheckboxes(t *testing.T) {
	page, _ := filterPage(t, 140)
	mustContain(t, page.Screen(), "Select", "All SAFE and CAUTION")
	if strings.Contains(page.Screen(), "Risk (f)") || len(page.Marked) != 0 {
		t.Errorf("no filter, nothing ticked: marked %v", markedIDs(page))
	}
	got := step(t, page, keys("space")...)
	for text, box := range map[string]string{"Docker cache": "[x]", "Derived data": "[ ]", "All SAFE and CAUTION": "[-]"} {
		if l := screenLine(t, got, "  "+text); !strings.Contains(l, box) {
			t.Errorf("%s: want %s in %q", text, box, l)
		}
	}
}

// The top row ticks and unticks every SAFE and CAUTION item, never a RISKY one,
// and keeps a RISKY one ticked by hand.
func TestTUIReclaimAllRow(t *testing.T) {
	page, sel := filterPage(t, 140)
	top := step(t, page, keys("up")...)
	if _, cmd := top.Update(keys("enter")[0]); cmd != nil {
		t.Error("Enter on the top row with nothing ticked must not plan a removal")
	}
	all := step(t, top, keys("space")...)
	want := []string{"O-dock01", "O-xcod01", "O-xcod02"}
	if !slices.Equal(markedIDs(all), want) {
		t.Fatalf("ticked %v, want %v", markedIDs(all), want)
	}
	confirmBox(t, all)
	if !slices.Equal(sel.IDs, want) {
		t.Errorf("planned %v, want %v", sel.IDs, want)
	}
	if none := step(t, all, keys("space")...); len(none.Marked) != 0 {
		t.Errorf("a second space unticks them: %v", markedIDs(none))
	}
	risky := step(t, page, keys("down", "down", "down", "space")...)
	both := step(t, risky, keys("home", "space", "space")...)
	if !slices.Equal(markedIDs(both), []string{"O-xcod03"}) {
		t.Errorf("the RISKY tick should stay: %v", markedIDs(both))
	}
}

// The line under the table says what Enter does from the highlighted row, and on
// an unticked row Enter removes the ticked ones, not that one.
func TestTUIReclaimEnterFollowsTheTicks(t *testing.T) {
	for _, w := range []int{140, 80} {
		page, sel := filterPage(t, w)
		mustContain(t, page.Screen(), "Space to tick · Enter to delete the highlighted item")
		onOther := step(t, page, keys("space")...) // ticks the first, moves to the second
		mustContain(t, onOther.Screen(), "not")
		onTicked := step(t, onOther, keys("up")...)
		mustContain(t, onTicked.Screen(), "Enter to delete the 1 ticked item · Esc to cancel")
		confirmBox(t, onOther)
		if !slices.Equal(sel.IDs, []string{"O-dock01"}) {
			t.Errorf("width %d: planned %v, want only the ticked one", w, sel.IDs)
		}
	}
}

// Ticking moves no row of the table, wide or narrow.
func TestTUIReclaimTickingKeepsTheTableStill(t *testing.T) {
	for _, w := range []int{140, 80} {
		page, _ := filterPage(t, w)
		got := step(t, page, keys("space")...)
		line := func(m cli.TuiModel) int {
			before, _, found := strings.Cut(m.Screen(), "Old project data")
			if !found {
				t.Fatalf("width %d: the row is missing:\n%s", w, m.Screen())
			}
			return strings.Count(before, "\n")
		}
		if line(got) != line(page) {
			t.Errorf("width %d: the table moved from line %d to %d", w, line(page), line(got))
		}
	}
}

// esc unticks everything, then leaves the page.
func TestTUIReclaimEscUndoesOneThingAtATime(t *testing.T) {
	page, _ := filterPage(t, 140)
	got := step(t, page, keys("space", "esc")...)
	if len(got.Marked) != 0 || got.Overlay == cli.OverlayNone {
		t.Fatalf("first esc unticks: marked %v overlay %d", got.Marked, got.Overlay)
	}
	if got = step(t, got, keys("esc")...); got.Overlay != cli.OverlayNone {
		t.Errorf("second esc leaves: overlay %d", got.Overlay)
	}
}

// With nothing removable as a group, there is no top row to move to.
func TestTUIReclaimNoAllRowForRiskyOnly(t *testing.T) {
	m := loaded(t, 120, 40)
	m.Data.Res.Opportunities.Opportunities = []model.Opportunity{{ID: "O-risk01", RecipeID: "x.risk", Title: "Old thing",
		Risk: model.RiskRisky, Method: model.MethodQuarantine}}
	page, _ := reclaimPage(t, m)
	got := step(t, page, keys("up", "space")...)
	if strings.Contains(got.Screen(), "All SAFE and CAUTION") || !got.Marked["O-risk01"] {
		t.Errorf("marked %v:\n%s", got.Marked, got.Screen())
	}
}

// On the Suggestions tab too, esc unticks before it goes home.
func TestTUIEscUnticksOnSuggestions(t *testing.T) {
	m := step(t, loaded(t, 140, 40), keys("2", "space")...)
	if len(m.Marked) != 1 {
		t.Fatalf("marked %v", m.Marked)
	}
	mustContain(t, m.Screen(), "[x]", "All SAFE and CAUTION", "1 ticked item")
	m = step(t, m, keys("esc")...)
	if len(m.Marked) != 0 || m.Intro {
		t.Errorf("first esc unticks only: marked %v home %v", m.Marked, m.Intro)
	}
	if m = step(t, m, keys("esc")...); !m.Intro {
		t.Error("second esc goes home")
	}
}

// Esc stops a running removal after the current item.
func TestTUIReclaimEscStopsARemoval(t *testing.T) {
	page, _ := reclaimPage(t, loaded(t, 120, 40))
	box := confirmBox(t, step(t, page, keys("a")...))
	next, _ := box.Update(keys("enter")[0])
	got := step(t, next.(cli.TuiModel), keys("esc")...)
	mustContain(t, got.Screen(), "Removing", "stops after the current item")
	if got.Overlay != cli.OverlayRemove || !strings.Contains(got.Flash, "Stopping after the current item") {
		t.Errorf("esc: overlay %d flash %q", got.Overlay, got.Flash)
	}
}

// A rescan that was stopped lists nothing: /reclaim never works from an old scan.
func TestTUIReclaimStoppedScanShowsNoList(t *testing.T) {
	m := loaded(t, 120, 40)
	next, _ := m.RunCommand("/reclaim")
	got := step(t, next.(cli.TuiModel), keys("esc")...)
	got = step(t, got, cli.LoadedMsg{Data: m.Data})
	if got.Loading || got.Overlay != cli.OverlayNone {
		t.Errorf("loading %v overlay %d", got.Loading, got.Overlay)
	}
}

// With a selection too long for the screen, what to press stays in view.
func TestTUIReclaimLongSelectionKeepsThePromptVisible(t *testing.T) {
	m := loaded(t, 120, 20)
	for _, id := range []string{"O-long01", "O-long02", "O-long03", "O-long04", "O-long05", "O-long06", "O-long07", "O-long08"} {
		m.Data.Res.Opportunities.Opportunities = append(m.Data.Res.Opportunities.Opportunities, model.Opportunity{
			ID: id, RecipeID: "x.cache", Title: "Cache " + id, Risk: model.RiskSafe, Method: model.MethodQuarantine})
	}
	page, _ := reclaimPage(t, m)
	mustContain(t, confirmBox(t, step(t, page, keys("a")...)).Screen(), "Enter remove")
}

// The vitals page says it is live, and each number shows which way it moved
// since the last reading.
func TestTUIVitalsShowsTrendsAndHistory(t *testing.T) {
	m, _ := statusModel(t)
	m, _ = openVitals(t, m)
	reading := func(cpu float64, freePct int, down float64) cli.StatusMsg {
		return cli.StatusMsg{Res: engine.StatusResult{Score: 90,
			CPU:     &probe.CPU{UsagePercent: cpu, Load1: 1, LogicalCores: 8},
			Network: &probe.NetworkRates{InBytesPerSec: down},
			Report:  probe.Report{Memory: probe.Memory{TotalBytes: 16 << 30, FreePercent: freePct, Pressure: probe.PressureNormal}}}}
	}
	m = step(t, m, reading(20, 60, 1e6))
	mustContain(t, m.Screen(), "Live", "updated just now", "every 3s", "▬") // one reading: no change to show yet
	m = step(t, m, reading(70, 40, 5e6), reading(30, 40, 2e6))
	out := m.Screen()
	mustContain(t, out, "CPU", "▼") // CPU fell from 70 to 30
	if strings.ContainsAny(out, "▁▂▃▄▅▆▇") {
		t.Error("there are no history bars any more")
	}
	if strings.Contains(out, "Live: updates every few seconds") {
		t.Error("the old footer line should be gone")
	}
	m = step(t, m, reading(90, 40, 2e6))
	mustContain(t, m.Screen(), "▲") // CPU rose again
}

// markerUnder reports whether the "▲" marker on the line under the gauge labeled
// label sits under the middle of the first (or last) occurrence of stop on its line.
func markerUnder(screen, label, stop string, last bool) bool {
	lines := strings.Split(screen, "\n")
	for i, l := range lines {
		if !strings.Contains(l, label) || i+1 >= len(lines) {
			continue
		}
		col := strings.Index(l, stop)
		if last { // the stop after a rule, not the same word in the brackets after the gauge
			if c := strings.Index(l, " ─── "+stop); c >= 0 {
				col = c + len(" ─── ")
			}
		}
		at := strings.Index(lines[i+1], "▲")
		if col < 0 || at < 0 {
			continue
		}
		start := len([]rune(l[:col]))
		mark := len([]rune(lines[i+1][:at]))
		if mark == start+(len([]rune(stop))-1)/2 {
			return true
		}
	}
	return false
}

// The vitals page always shows three gauges, each with a "▲" marker: memory
// pressure (Normal, Warn, Critical), swap in use (Low, Rising, High) and free disk
// (Plenty, Getting low, Low), whether or not the Mac is slowing down. There is no
// key to show or hide them, no title line (the text "How macdoc decides if memory
// is slowing your Mac" is gone), no explanation lines under them, and no Health
// section on the live tab.
func TestTUIVitalsShowsThreeGauges(t *testing.T) {
	m, _ := statusModel(t)
	m, _ = openVitals(t, m)
	calm := cli.StatusMsg{Res: engine.StatusResult{Score: 90, Report: probe.Report{
		Swap: probe.Swap{UsedBytes: 1 << 30}, Disk: probe.Disk{ContainerTotalBytes: 500e9, ContainerFreeBytes: 200e9},
		Memory: probe.Memory{TotalBytes: 16 << 30, FreePercent: 50, Pressure: probe.PressureNormal}}}}
	m = step(t, m, calm)
	out := m.Screen()
	mustContain(t, out, "Memory pressure", "Normal", "Warn", "Critical", "Swap in use", "Low", "Rising", "High",
		"Free disk", "Plenty", "Getting low", "(High from 2.0 GB)", "(Low under 10.0 GB)")
	if strings.Contains(out, "slowing your Mac down") {
		t.Error("a calm Mac shows the gauges but not the red alert")
	}
	if n := strings.Count(out, "▲ now"); n != 0 {
		t.Errorf("the pointer is just the triangle, got %d with 'now'", n)
	}
	for label, stop := range map[string]string{"Memory pressure": "Normal", "Swap in use": "Rising", "Free disk": "Plenty"} {
		if !markerUnder(out, label, stop, false) {
			t.Errorf("calm: the %s marker should sit under %s:\n%s", label, stop, out)
		}
	}
	m = step(t, m, keys("w")...) // w no longer does anything
	if !strings.Contains(m.Screen(), "Swap in use") {
		t.Error("w must not hide the gauges")
	}

	tight := cli.StatusMsg{Res: engine.StatusResult{Score: 60, Report: probe.Report{
		Swap: probe.Swap{UsedBytes: 3 << 30}, Disk: probe.Disk{ContainerTotalBytes: 500e9, ContainerFreeBytes: 8e9},
		Memory: probe.Memory{TotalBytes: 16 << 30, FreePercent: 10, Pressure: probe.PressureWarn}}}}
	m = step(t, m, tight)
	out = m.Screen()
	mustContain(t, out, "slowing your Mac down", "Swap in use", "Free disk")
	for _, c := range []struct {
		label, stop string
		last        bool
	}{{"Memory pressure", "Warn", false}, {"Swap in use", "High", false}, {"Free disk", "Low", true}} {
		if !markerUnder(out, c.label, c.stop, c.last) {
			t.Errorf("tight: the %s marker should sit under %s:\n%s", c.label, c.stop, out)
		}
	}
	for _, gone := range []string{"How macdoc decides", "Health 60 / 100", "The red alert shows when pressure", "Right now:", "w memory details"} {
		if strings.Contains(out, gone) {
			t.Errorf("the live Vitals tab should not show %q", gone)
		}
	}
}

// reclaim cleans caches, junk and what removed apps left behind. It never
// lists an app that is still installed: that is for retire. The scan view
// keeps showing it.
func TestTUIReclaimLeavesInstalledAppsToRetire(t *testing.T) {
	m := loaded(t, 120, 40)
	app := model.Opportunity{ID: "O-app001", RecipeID: "apps.system_bundle", Title: "Zoom app in /Applications", Risk: model.RiskCaution,
		Method: model.MethodQuarantine, Bytes: model.Bytes{Value: 300_000_000, Source: model.SourceMeasured}}
	m.Data.Res.Opportunities.Opportunities = append(m.Data.Res.Opportunities.Opportunities, app)

	page, _ := reclaimPage(t, m)
	if strings.Contains(page.Screen(), "Zoom app") {
		t.Error("an installed app must not be listed")
	}
	if all := step(t, page, keys("a")...); all.Marked["O-app001"] {
		t.Error("an installed app must not be selected")
	}
	scan := step(t, page, keys("esc", "esc", "tab")...) // the selection, then the page
	mustContain(t, scan.Screen(), "Zoom app in /Applications")
}

// From the scan view, esc goes back to the welcome screen (and q still
// quits). Esc first closes a suggestion's detail, as before.
func TestTUIEscGoesHomeFromTheScanView(t *testing.T) {
	m := loaded(t, 100, 40)
	if m.Intro {
		t.Fatal("the scan view should not be on the welcome screen")
	}
	home := step(t, m, keys("esc")...)
	if !home.Intro || home.Overlay != cli.OverlayNone || home.Loading {
		t.Errorf("esc should return to the welcome screen: intro %v overlay %d loading %v", home.Intro, home.Overlay, home.Loading)
	}
	mustContain(t, home.Screen(), "scan", "reclaim")

	detail := step(t, m, keys("2", "e")...)
	back := step(t, detail, keys("esc")...)
	if back.Intro || back.Detail {
		t.Errorf("esc in a detail should only close it: intro %v detail %v", back.Intro, back.Detail)
	}
}

// The / palette offers the same commands on the welcome screen and in the scan
// view: exactly cli.SlashCommands, nothing extra (no "explain <id>").
func TestTUIPaletteIsTheSameEverywhere(t *testing.T) {
	home, _ := newIntroTUI(t, 110, 45, cli.IntroStatus{})
	for name, m := range map[string]cli.TuiModel{"welcome": home, "scan view": loaded(t, 110, 40)} {
		v := step(t, m, keys("/")...).Screen()
		for _, c := range cli.SlashCommands {
			mustContain(t, v, c.Name)
		}
		if strings.Contains(v, "explain <") {
			t.Errorf("%s palette lists an extra command:\n%s", name, v)
		}
	}
}

// Every scan shows a progress bar: with a percentage when an earlier scan gives
// an expected size (even when started from the welcome screen), and a
// sweeping bar marked "size unknown" on a first scan.
func TestTUIScanAlwaysShowsAProgressBar(t *testing.T) {
	scanning := func(st cli.IntroStatus) string {
		m, _ := newIntroTUI(t, 110, 45, st)
		next, _ := m.RunCommand("/scan")
		m = next.(cli.TuiModel)
		m = step(t, m, cli.StepMsg("scan"), cli.ProgressMsg{Bytes: 32_000_000_000, Files: 1000})
		return m.Screen()
	}
	// The bar is the Bubbles README bar in half height: lower-half blocks for the
	// fill and the track, and the percentage right after it.
	mustContain(t, scanning(cli.IntroStatus{HasScan: true, Age: "1h ago", Bytes: 128_000_000_000}), "█", " 25%")
	unknown := scanning(cli.IntroStatus{})
	mustContain(t, unknown, "first scan, size unknown", "░")
	if strings.Contains(unknown, "%") {
		t.Errorf("a bar with an unknown total must not show a percentage:\n%s", unknown)
	}
}

// The / palette lists the same commands, in the same order, as the welcome
// screen's menu, in the scan view too.
func TestTUIPaletteMatchesTheWelcomeMenu(t *testing.T) {
	home, _ := newIntroTUI(t, 110, 60, cli.IntroStatus{})
	want := make([]string, 0, len(cli.SlashCommands))
	for _, c := range cli.SlashCommands {
		want = append(want, c.Name)
	}
	view := home.Screen()
	last := -1
	for _, name := range want {
		i := strings.Index(view, name)
		if i < 0 || i < last {
			t.Fatalf("the welcome menu should list %q after the one before it:\n%s", name, view)
		}
		last = i
	}
	for label, m := range map[string]cli.TuiModel{"welcome": home, "scan view": loaded(t, 110, 60)} {
		v := step(t, m, keys("/")...).Screen()
		last = -1
		for _, name := range want {
			i := strings.Index(v, name)
			if i < 0 || i < last {
				t.Errorf("%s palette: %q missing or out of order:\n%s", label, name, v)
			}
			last = i
		}
	}
}

// The palette shows bare command names, exactly like the welcome menu: no
// argument hints such as "[folder]" or "<id>".
func TestTUIPaletteHasNoArgumentHints(t *testing.T) {
	for _, c := range cli.SlashCommands {
		v := step(t, loaded(t, 110, 60), keys("/")...).Screen()
		if strings.ContainsAny(v, "[]<>") && (strings.Contains(v, c.Name+" [") || strings.Contains(v, c.Name+" <")) {
			t.Errorf("/%s shows an argument hint:\n%s", c.Name, v)
		}
	}
}

// A RISKY item picked on the reclaim page still needs its ID typed.
func TestTUIReclaimRiskyItemNeedsItsID(t *testing.T) {
	m := loaded(t, 120, 40)
	m.Data.Res.Opportunities.Opportunities = []model.Opportunity{{ID: "O-risk01", RecipeID: "x.leftovers",
		Title: "Old project data", Risk: model.RiskRisky, Method: model.MethodQuarantine}}
	page, _ := reclaimPage(t, m)
	box := confirmBox(t, step(t, page, keys(" ")...))
	mustContain(t, box.Screen(), "Type O-risk01 and press Enter")
	if got := step(t, box, keys("enter")...); got.Overlay != cli.OverlayRemove || !strings.Contains(got.Flash, "Type O-risk01 first") {
		t.Errorf("Enter alone must not remove it: %q", got.Flash)
	}
}

// While /retire reads the inventory it shows a progress bar over the discovery
// sources, with how many are done and the one that finished last.
func TestTUIRetireShowsAProgressBar(t *testing.T) {
	deps := &cli.TuiDeps{Home: "/Users/me",
		Load: func(context.Context, *cli.TuiDeps, bool) (*cli.TuiData, error) { return tuiFixture(), nil }}
	m := cli.NewTUIModel(deps, cli.PlainLayoutTheme())
	m = step(t, m, tea.WindowSizeMsg{Width: 100, Height: 30}, cli.LoadedMsg{Data: tuiFixture()})
	next, _ := m.RunCommand("/retire")
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "Reading installed software", "starting") // a bar from the first frame
	m = step(t, m, cli.SoftwareProgressMsg{Done: 3, Total: 12, Source: "homebrew"})
	mustContain(t, m.Screen(), "3 of 12 sources", "homebrew", "█", " 25%")
}

// Until the first reading is in, the vitals page shows a progress bar over the
// probes: it starts at once and counts the readings that have answered.
func TestTUIVitalsShowsAProgressBar(t *testing.T) {
	m, _ := statusModel(t)
	next, _ := m.RunCommand("/vitals")
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "Reading CPU, memory", "starting", " 0%") // from zero, not a sweep
	m = step(t, m, cli.StatusProgressMsg{Done: 2, Total: 6, Probe: "cpu"})
	mustContain(t, m.Screen(), "2 of 6 readings", "cpu", "░") // the bar eases toward it; TestTUIVitalsBarStartsAtZeroAndEases covers the fill
}

// The help overlay lists the keys the dashboard has now, and nothing that was
// removed (the plan and apply keys), and says plainly that nothing is removed
// without asking.
func TestTUIHelpListsTheCurrentKeys(t *testing.T) {
	out := step(t, loaded(t, 120, 60), keys("?")...).Screen()
	mustContain(t, out, "hide this kind of suggestion", "select every SAFE and CAUTION suggestion", "Nothing is removed without asking",
		"tick or untick a suggestion", "explain the selected suggestion", "back to the home screen")
	for _, gone := range []string{"dry-run plan", "apply it here", "(on a plan)", "review the RISKY items"} {
		if strings.Contains(out, gone) {
			t.Errorf("the help still mentions %q", gone)
		}
	}
}

// On every tab the footer fits the terminal and keeps "? help" and "q quit",
// dropping the least useful hints first as the terminal narrows.
func TestTUIFooterFitsAndKeepsHelpAndQuit(t *testing.T) {
	for _, w := range []int{60, 70, 80, 90, 100, 120, 140} {
		for _, tab := range []string{"1", "2", "3", "4", "5"} {
			m := step(t, loaded(t, w, 40), keys(tab)...)
			lines := strings.Split(strings.TrimRight(m.Screen(), "\n"), "\n")
			footer := lines[len(lines)-1]
			if lipgloss.Width(footer) > w {
				t.Errorf("width %d, tab %s: the footer is %d wide: %q", w, tab, lipgloss.Width(footer), footer)
			}
			if !strings.Contains(footer, "? help") || !strings.Contains(footer, "q quit") {
				t.Errorf("width %d, tab %s: the footer lost help or quit: %q", w, tab, footer)
			}
		}
	}
}

// No page and no tab says "asks before removing" in its header.
func TestTUIHeadersDoNotSayAsksBeforeRemoving(t *testing.T) {
	m := loaded(t, 110, 40)
	page, _ := reclaimPage(t, loaded(t, 110, 40))
	vm, _ := statusModel(t)
	vitals, _ := vm.RunCommand("/vitals")
	screens := map[string]string{"reclaim": page.Screen(), "vitals": vitals.(cli.TuiModel).Screen()}
	for i, tab := range []string{"1", "2", "3", "4", "5"} {
		screens["tab "+tab] = step(t, m, keys(tab)...).Screen()
		_ = i
	}
	for name, out := range screens {
		if strings.Contains(out, "asks before removing") {
			t.Errorf("%s: the header should not say \"asks before removing\"", name)
		}
	}
}

// barPercent reads the percentage the first-reading bar shows on screen.
func barPercent(t *testing.T, screen string) int {
	t.Helper()
	mm := regexp.MustCompile(`(\d+)%`).FindStringSubmatch(screen)
	if mm == nil {
		t.Fatalf("no percentage on screen:\n%s", screen)
	}
	n, _ := strconv.Atoi(mm[1])
	return n
}

// barCmd runs the commands cmd holds (a batch or one) and returns the message of
// the bar animation's tick, which is the only one that comes back within a moment.
func barCmd(cmd tea.Cmd) tea.Msg {
	var run []tea.Cmd
	if cmd == nil {
		return nil
	}
	if b, ok := cmd().(tea.BatchMsg); ok {
		run = b
	} else {
		return nil
	}
	got := make(chan tea.Msg, len(run))
	var walk func(c tea.Cmd)
	walk = func(c tea.Cmd) {
		if c == nil {
			return
		}
		go func() {
			msg := c()
			if b, ok := msg.(tea.BatchMsg); ok {
				for _, sub := range b {
					walk(sub)
				}
				return
			}
			if fmt.Sprintf("%T", msg) == "cli.statusBarMsg" {
				got <- msg
			}
		}()
	}
	for _, c := range run {
		walk(c)
	}
	select {
	case msg := <-got:
		return msg
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}

// The first-reading bar on the vitals page starts at zero (not a sweep), fills
// toward the real count one probe at a time without ever running ahead of it by
// more than half a step, never goes backwards, and ends full.
func TestTUIVitalsBarStartsAtZeroAndEases(t *testing.T) {
	m, _ := statusModel(t)
	m, cmd := openVitals(t, m)
	if got := barPercent(t, m.Screen()); got != 0 {
		t.Fatalf("the bar should start at 0%%, got %d%%", got)
	}
	msg := barCmd(cmd)
	if msg == nil {
		t.Fatal("opening the page should start the bar's animation")
	}
	last := 0
	tick := func(n int) {
		for i := 0; i < n; i++ {
			next, c := m.Update(msg)
			m = next.(cli.TuiModel)
			if c == nil {
				t.Fatal("the animation stopped while the reading was still running")
			}
			_ = c // the next tick is the same message; do not wait for the real 33 ms
			if got := barPercent(t, m.Screen()); got < last {
				t.Fatalf("the bar went backwards: %d%% after %d%%", got, last)
			} else {
				last = got
			}
		}
	}
	tick(30) // nothing has reported yet: only a sliver
	if last > 3 {
		t.Errorf("before the first report the bar stays under 3%%, got %d%%", last)
	}
	m = step(t, m, cli.StatusProgressMsg{Done: 3, Total: 6, Probe: "memory"})
	tick(200)
	if last < 45 || last > 58 {
		t.Errorf("with 3 of 6 done the bar rests between 45%% and 58%%, got %d%%", last)
	}
	m = step(t, m, cli.StatusProgressMsg{Done: 6, Total: 6, Probe: "battery"})
	tick(200)
	if last != 100 {
		t.Errorf("with every probe done the bar reaches 100%%, got %d%%", last)
	}
}

// Tables follow the Bubbles README table: a square outline, one rule under the header,
// no lines between the columns, and the selected row in pale text on purple. The old
// rounded corners and column bars are gone.
func TestTablesHaveTheBubblesReadmeLook(t *testing.T) {
	out := loaded(t, 120, 50).Screen() // the Overview: its tables, with no boxes beside them
	mustContain(t, out, "┌", "┐", "└", "┘", "├", "┤")
	for _, gone := range []string{"╭", "╮", "╰", "╯", "┬", "┼", "┴", "│ Suggestion", "Size │"} {
		if strings.Contains(out, gone) {
			t.Errorf("tables should have no %q:\n%s", gone, out)
		}
	}
}

// On a short terminal the welcome menu drops the blank lines between its
// groups, then its headings, so every command still shows and the screen
// fits the window.
func TestTUIWelcomeMenuFitsShortTerminals(t *testing.T) {
	for _, h := range []int{20, 24, 30, 45} {
		m, _ := newIntroTUI(t, 80, h, cli.IntroStatus{HasScan: true, Age: "1h ago"})
		s := m.Screen()
		if n := strings.Count(strings.TrimRight(s, "\n"), "\n") + 1; n > h {
			t.Errorf("h=%d: %d lines:\n%s", h, n, s)
		}
		for _, c := range cli.SlashCommands {
			if !strings.Contains(s, c.Name) {
				t.Errorf("h=%d: %q is cut off:\n%s", h, c.Name, s)
			}
		}
		if h == 45 && !strings.Contains(s, "CONNECT") {
			t.Errorf("h=45 has room for the group headings:\n%s", s)
		}
	}
}

// The welcome menu's explanations show at half a laptop screen's width, cut
// with "…" when they don't fit, and only a very narrow window drops them.
func TestTUIWelcomeMenuExplainsAtHalfWidth(t *testing.T) {
	for _, w := range []int{120, 90, 80, 70} {
		m, _ := newIntroTUI(t, w, 45, cli.IntroStatus{HasScan: true, Age: "1h ago"})
		s := m.Screen()
		if !strings.Contains(s, "Live CPU") {
			t.Errorf("w=%d: the explanations should show:\n%s", w, s)
		}
		for _, l := range strings.Split(s, "\n") {
			if n := lipgloss.Width(l); n > w {
				t.Errorf("w=%d: a %d-column line: %q", w, n, l)
			}
		}
	}
	m, _ := newIntroTUI(t, 50, 45, cli.IntroStatus{HasScan: true, Age: "1h ago"})
	if s := m.Screen(); strings.Contains(s, "Live CPU") || !strings.Contains(s, "vitals") {
		t.Errorf("w=50: names only:\n%s", s)
	}
}
