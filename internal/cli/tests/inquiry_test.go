package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/cli"
	"github.com/sagnik26/macdoc/internal/model"
)

func askAnswer() ask.Result {
	return ask.Result{Question: "why is my Mac full", Available: true, ScanAge: "2h ago", DroppedIDs: 1, ToolsUsed: []string{"vitals_memory"},
		Answer: "Most of it is developer caches. Start with O-abc234.",
		Suggestions: []ask.Suggestion{{ID: "O-abc234", Title: "Xcode DerivedData", Risk: model.RiskSafe,
			Bytes: model.Bytes{Value: 8_000_000_000, Source: model.SourceMeasured}}}}
}

// askModel is a dashboard whose on-device model is a fake.
func askModel(t *testing.T, fn func(q string) (ask.Result, error)) (cli.TuiModel, *[]string) {
	t.Helper()
	var asked []string
	m := goldenModel(t, cli.PlainLayoutTheme(), 110, 40)
	m.Deps.Ask = func(_ context.Context, _ *cli.TuiDeps, q string, _ ask.History) (ask.Result, error) {
		asked = append(asked, q)
		return fn(q)
	}
	return m, &asked
}

// deliverAsk runs the commands a /ask started and feeds back the answer.
func deliverAsk(t *testing.T, m cli.TuiModel, cmd tea.Cmd) cli.TuiModel {
	t.Helper()
	if cmd == nil {
		return m
	}
	msgs := []tea.Msg{}
	if b, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range b {
			if c != nil {
				msgs = append(msgs, c())
			}
		}
	}
	for _, msg := range msgs {
		if am, ok := msg.(cli.AskMsg); ok {
			m = step(t, m, am)
		}
	}
	return m
}

func TestTUIAskIsItsOwnPage(t *testing.T) {
	m, asked := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, cmd := m.RunCommand("/ask why is my Mac full")
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "◆ macdoc", "Ask", "Dr. Mac", "why is my Mac full", "Thinking")
	if strings.Contains(m.Screen(), "1 Overview") {
		t.Error("the Ask page has no tabs")
	}
	m = deliverAsk(t, m, cmd)
	mustContain(t, m.Screen(), "Most of it is developer caches", "Suggestions it points to", "O-abc234", "Xcode DerivedData", "SAFE", "enter send")
	if strings.Contains(m.Screen(), "From the scan") || strings.Contains(m.Screen(), "Nothing has been changed") {
		t.Error("the chat shows no closing line under an answer")
	}
	if len(*asked) != 1 || (*asked)[0] != "why is my Mac full" {
		t.Errorf("the model was asked %v", *asked)
	}
	m = step(t, m, keys("esc")...)
	if m.Overlay != cli.OverlayNone {
		t.Error("esc should close the Ask page")
	}
}

// /ask alone opens the chat at once, with its input line and the model's name;
// nothing is asked until the person types a question and presses enter.
func TestTUIAskOpensAChat(t *testing.T) {
	m, asked := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, cmd := m.RunCommand("/ask")
	got := next.(cli.TuiModel)
	if got.Overlay == cli.OverlayNone || len(*asked) > 0 {
		t.Fatalf("overlay %d, asked %v", got.Overlay, *asked)
	}
	mustContain(t, got.Screen(), "Dr. Mac", "on-device", "Try:", "why is my Mac full", "Ask about your Mac")
	_ = cmd

	got = step(t, got, keys("w", "h", "y")...)
	mustContain(t, got.Screen(), "why")
	next, cmd = got.Update(keys("enter")[0])
	got = deliverAsk(t, next.(cli.TuiModel), cmd)
	if len(*asked) != 1 || (*asked)[0] != "why" {
		t.Fatalf("the model was asked %v", *asked)
	}
	mustContain(t, got.Screen(), "│ why │", "Most of it is developer caches")

	// A second question joins the first in the same chat.
	got = step(t, got, keys("a", "g", "a", "i", "n")...)
	next, cmd = got.Update(keys("enter")[0])
	got = deliverAsk(t, next.(cli.TuiModel), cmd)
	mustContain(t, got.Screen(), "│ why │", "│ again │")
}

func TestTUIAskEmptyEnterAsksNothing(t *testing.T) {
	m, asked := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, _ := m.RunCommand("/ask")
	got := step(t, next.(cli.TuiModel), keys("enter")...)
	if len(*asked) != 0 {
		t.Errorf("asked %v", *asked)
	}
	mustContain(t, got.Screen(), "Type a question first")
}

func TestTUIAskShowsWhyThereIsNoAnswer(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want string
	}{
		"unavailable": {&ask.UnavailableError{Reason: "Apple Intelligence is turned off"}, "can't be used: Apple Intelligence is turned off"},
		"failed":      {errors.New("no scan yet"), "Couldn't answer: no scan yet"},
	} {
		t.Run(name, func(t *testing.T) {
			m, _ := askModel(t, func(string) (ask.Result, error) { return ask.Result{}, tc.err })
			next, cmd := m.RunCommand("/ask why")
			m = deliverAsk(t, next.(cli.TuiModel), cmd)
			mustContain(t, m.Screen(), tc.want, "esc close")
		})
	}
}

// An answer that arrives after the page was closed does not reopen it, and an
// answer lands on its own question.
func TestTUIAskLateAndStaleAnswers(t *testing.T) {
	m, _ := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, cmd := m.RunCommand("/ask first")
	m = step(t, next.(cli.TuiModel), keys("esc")...)
	m = deliverAsk(t, m, cmd)
	if m.Overlay != cli.OverlayNone {
		t.Error("a late answer reopened the page")
	}

	// An answer for a question that is not in the chat is ignored.
	next, _ = m.RunCommand("/ask second")
	m = step(t, next.(cli.TuiModel), cli.AskMsg{Seq: 9, Res: askAnswer()})
	mustContain(t, m.Screen(), "Thinking")
}

func TestTUIAskIsInThePaletteAndWelcomeMenu(t *testing.T) {
	found := false
	for _, c := range cli.SlashCommands {
		found = found || c.Name == "ask"
	}
	if !found {
		t.Fatal("/ask is missing from the palette")
	}
	mustContain(t, step(t, loaded(t, 110, 60), keys("/")...).Screen(), "/ask")
}

// The chat remembers what it answered, so a follow-up can lean on it. The
// memory is passed to the model, skips an answer that failed, and is emptied
// when a new scan loads (suggestion IDs belong to one scan).
func TestTUIAskRemembersForFollowUps(t *testing.T) {
	m := goldenModel(t, cli.PlainLayoutTheme(), 110, 40)
	var seen []ask.History
	m.Deps.Ask = func(_ context.Context, _ *cli.TuiDeps, q string, h ask.History) (ask.Result, error) {
		seen = append(seen, h)
		if q == "boom" {
			return ask.Result{}, errors.New("the model failed")
		}
		return askAnswer(), nil
	}
	send := func(m cli.TuiModel, q string) cli.TuiModel {
		next, cmd := m.RunCommand("/ask " + q)
		return deliverAsk(t, next.(cli.TuiModel), cmd)
	}

	m = send(m, "why is my Mac full")
	m = send(m, "boom") // fails: not remembered
	m = send(m, "why?")
	if len(seen) != 3 || len(seen[0]) != 0 || len(seen[1]) != 1 || len(seen[2]) != 1 {
		t.Fatalf("history seen by each question: %v", seen)
	}
	if h := seen[2][0]; h.Question != "why is my Mac full" || len(h.IDs) != 1 || h.IDs[0] != "O-abc234" {
		t.Errorf("remembered turn = %+v", h)
	}

	m = step(t, m, cli.LoadedMsg{Data: tuiFixture()}) // a new scan
	_ = send(m, "why?")
	if len(seen) != 4 || len(seen[3]) != 0 {
		t.Errorf("a new scan did not clear the memory: %v", seen[len(seen)-1])
	}
}

// While macdoc scans before answering, the chat says so, with how old the last
// scan was; a first esc skips the scan (and keeps the page), and the answer
// shows the warning when the scan could not be done.
func TestTUIAskShowsAScanBeforeTheAnswerAndEscSkipsIt(t *testing.T) {
	m, _ := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, _ := m.RunCommand("/ask why is my Mac full")
	m = next.(cli.TuiModel)

	canceled := false
	m = step(t, m, cli.AskScanMsg{Seq: 1, Age: "14h ago", Cancel: func() { canceled = true }})
	mustContain(t, m.Screen(), "Scanning your Mac first", "Your last scan was 14h ago", "esc skips the scan")
	m = step(t, m, cli.AskScanMsg{Seq: 1, Files: 12345})
	mustContain(t, m.Screen(), "12345 files so far")

	m = step(t, m, keys("esc")...)
	if !canceled || m.Overlay == cli.OverlayNone {
		t.Fatalf("esc: canceled %v, page open %v", canceled, m.Overlay != cli.OverlayNone)
	}

	m = step(t, m, cli.AskScanMsg{Seq: 1, Done: true})
	if strings.Contains(m.Screen(), "Scanning your Mac first") {
		t.Error("the scan note stays after the scan ended")
	}
	res := askAnswer()
	res.ScanWarning = "Couldn't refresh the scan (canceled), so this answer uses the scan from 14h ago."
	m = step(t, m, cli.AskMsg{Seq: 1, Res: res})
	mustContain(t, m.Screen(), "Couldn't refresh the scan (canceled)", "Most of it is developer caches")

	mustContain(t, m.Screen(), "Skipped the scan")

	// With nothing to skip, esc closes the page as before.
	m = step(t, m, keys("esc")...)
	if m.Overlay != cli.OverlayNone {
		t.Error("esc should close the page when no scan is running")
	}
}

// TestTUIAskShowsEachStepAsItHappens: the turn lists what macdoc is doing
// while the person waits: a running step with the spinner, finished ones with a
// tick and their note, and the steps stay above the answer.
func TestTUIAskShowsEachStepAsItHappens(t *testing.T) {
	m, _ := askModel(t, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, _ := m.RunCommand("/ask why is my Mac slow")
	m = next.(cli.TuiModel)
	mustContain(t, m.Screen(), "Thinking")

	m = step(t, m, cli.AskScanMsg{Seq: 1, Age: "14h ago", Cancel: func() {}}, cli.AskScanMsg{Seq: 1, Files: 4200}, cli.AskScanMsg{Seq: 1, Done: true})
	m = step(t, m, cli.AskStepMsg{Seq: 1, Step: ask.Step{Key: "suggestions", Label: "Finding cleanup suggestions"}})
	mustContain(t, m.Screen(), "Scanned your Mac", "4,200 files", "Finding cleanup suggestions…")
	if strings.Contains(m.Screen(), "Thinking") {
		t.Error("Thinking shows while a step is running")
	}

	m = step(t, m,
		cli.AskStepMsg{Seq: 1, Step: ask.Step{Key: "suggestions", Label: "Finding cleanup suggestions", Note: "38 found", Done: true}},
		cli.AskStepMsg{Seq: 1, Step: ask.Step{Key: "call1", Label: "Checking memory use"}},
		cli.AskStepMsg{Seq: 9, Step: ask.Step{Key: "x", Label: "another question's step"}})
	mustContain(t, m.Screen(), "✓", "38 found", "Checking memory use…")
	if strings.Contains(m.Screen(), "another question") {
		t.Error("a step of another question shows in this turn")
	}

	m = step(t, m, cli.AskStepMsg{Seq: 1, Step: ask.Step{Key: "call1", Label: "Checking memory use", Done: true, Failed: true, Note: "not available"}})
	mustContain(t, m.Screen(), "✗", "not available")

	m = step(t, m, cli.AskMsg{Seq: 1, Res: askAnswer()})
	mustContain(t, m.Screen(), "Finding cleanup suggestions", "Most of it is developer caches")
	if strings.Contains(m.Screen(), "Checking memory use…") {
		t.Error("a step still shows as running after the answer")
	}
}
