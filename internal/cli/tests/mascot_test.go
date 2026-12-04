package tests

import (
	"context"
	"errors"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/cli"
)

// Every frame of Dr. Mac is the same width, so the label never shifts while it
// animates.
func TestDrMacFramesAreOneWidth(t *testing.T) {
	frames := cli.DrMacFrames()
	want := lipgloss.Width(frames[0])
	for _, f := range frames {
		if w := lipgloss.Width(f); w != want {
			t.Errorf("frame %q is %d wide, want %d", f, w, want)
		}
	}
}

// askAt is the chat at a given width, with a fake model.
func askAt(t *testing.T, w int, fn func(string) (ask.Result, error)) cli.TuiModel {
	t.Helper()
	m := goldenModel(t, cli.PlainLayoutTheme(), w, 40)
	m.Deps.Ask = func(_ context.Context, _ *cli.TuiDeps, q string, _ ask.History) (ask.Result, error) { return fn(q) }
	return m
}

// The person's question sits in a box on the right, wrapped inside it; a
// narrow page keeps it on the left. Dr. Mac's answer is in the same box on the
// left, at most eight tenths wide, with the suggestions below it.
func TestTUIAskQuestionIsABubbleOnTheRight(t *testing.T) {
	long := "why is my Mac so full after the Xcode update, and what can I clean without losing my simulators?"
	res := askAnswer()
	res.Answer = strings.Repeat("Most of it is developer caches that rebuild on their own. ", 4) + "Start with O-abc234."
	m := askAt(t, 100, func(string) (ask.Result, error) { return res, nil })
	next, cmd := m.RunCommand("/ask " + long)
	m = deliverAsk(t, next.(cli.TuiModel), cmd)
	var question, answer []string
	for _, l := range strings.Split(m.Screen(), "\n") {
		if !strings.ContainsAny(l, "│╭╰") {
			continue
		}
		if strings.HasPrefix(l, strings.Repeat(" ", 30)) {
			question = append(question, l)
		} else {
			answer = append(answer, l)
		}
	}
	mustContain(t, m.Screen(), "ʕ•ᴥ•ʔ you\n")
	if len(question) < 4 || len(answer) < 4 {
		t.Fatalf("question and answer should each wrap inside a box of 4 or more lines:\n%s", m.Screen())
	}
	for _, l := range question {
		if lipgloss.Width(strings.TrimRight(l, " ")) != 99 {
			t.Errorf("a question line isn't on the right: %q", l)
		}
		if lipgloss.Width(strings.TrimSpace(l)) > 60 {
			t.Errorf("the question bubble is wider than six tenths of the page: %q", l)
		}
	}
	for _, l := range answer {
		if !strings.HasPrefix(l, " ") || strings.HasPrefix(l, "  ") {
			t.Errorf("an answer line isn't on the left: %q", l)
		}
		if lipgloss.Width(strings.TrimSpace(l)) > 80 {
			t.Errorf("the answer bubble is wider than eight tenths of the page: %q", l)
		}
	}
	if s := m.Screen(); strings.Index(s, "Suggestions it points to") < strings.LastIndex(s, "╰") {
		t.Error("the suggestions belong below the answer bubble, not inside it")
	}

	narrow := askAt(t, 50, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, cmd = narrow.RunCommand("/ask why is my Mac full")
	narrow = deliverAsk(t, next.(cli.TuiModel), cmd)
	mustContain(t, narrow.Screen(), " ʕ•ᴥ•ʔ you\n › why is my Mac full")
	if strings.Contains(narrow.Screen(), "╭") {
		t.Error("a narrow page should not draw a bubble")
	}
}

// Dr. Mac's face follows the turn: scanning, a failed step, the answer, and
// the two kinds of error.
func TestTUIAskDrMacFollowsTheTurn(t *testing.T) {
	m := askAt(t, 100, func(string) (ask.Result, error) { return askAnswer(), nil })
	next, _ := m.RunCommand("/ask why is my Mac full")
	m = next.(cli.TuiModel)
	m = step(t, m, cli.AskScanMsg{Seq: 1, Age: "14h ago", Cancel: func() {}})
	mustContain(t, m.Screen(), cli.FaceOf("scanning"))
	m = step(t, m, cli.AskScanMsg{Seq: 1, Done: true},
		cli.AskStepMsg{Seq: 1, Step: ask.Step{Key: "call1", Label: "Checking memory use", Done: true, Failed: true}})
	mustContain(t, m.Screen(), cli.FaceOf("worried"))
	m = step(t, m, cli.AskMsg{Seq: 1, Res: askAnswer()})
	mustContain(t, m.Screen(), cli.FaceOf("idle")+"  Dr. Mac")

	for err, face := range map[error]string{
		&ask.UnavailableError{Reason: "Apple Intelligence is off"}: cli.FaceOf("asleep"),
		errors.New("the helper crashed"):                           cli.FaceOf("worried"),
	} {
		m := askAt(t, 100, func(string) (ask.Result, error) { return ask.Result{}, err })
		next, cmd := m.RunCommand("/ask why is my Mac full")
		m = deliverAsk(t, next.(cli.TuiModel), cmd)
		mustContain(t, m.Screen(), face)
	}
}
