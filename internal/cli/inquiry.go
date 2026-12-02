package cli

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
)

// askModelName is the model /ask talks to: the one Apple ships with Apple
// Intelligence, reached through the macdoc-ask helper.
const askModelName = "Apple Foundation Model"

// AskMsg carries the answer to a /ask question, or why there is none.
type AskMsg struct {
	Seq int // which question this answers (1 is the first of the chat)
	Res ask.Result
	Err error
}

// askTurn is one question of the chat and its answer, or the error.
type askTurn struct {
	seq      int
	question string
	started  time.Time
	done     bool
	res      *ask.Result
	err      error
}

// askState is the /ask page: a chat, with the questions asked so far and the
// line being typed. Every question is answered on its own; the model does not
// see the earlier ones.
type askState struct {
	turns []askTurn
	input textinput.Model
	back  int // lines scrolled up from the newest
}

// busy reports whether a question is still waiting for its answer.
func (s *askState) busy() bool {
	for _, t := range s.turns {
		if !t.done {
			return true
		}
	}
	return false
}

// ask answers a question for the dashboard. Tests replace it through
// TuiDeps.Ask.
func (d *TuiDeps) ask(ctx context.Context, q string) (ask.Result, error) {
	if d.Ask != nil {
		return d.Ask(ctx, d, q)
	}
	res, _, err := answerQuestion(ctx, NewAnswerer(), d.Home, d.catalog(), q)
	return res, err
}

// openAsk runs /ask: it opens the chat page at once. With a question after it,
// the question is sent too. The page only reads.
func (m TuiModel) openAsk(question string) (tea.Model, tea.Cmd) {
	if m.asking == nil {
		in := textinput.New()
		in.Prompt = ""
		in.CharLimit = ask.MaxQuestion
		in.Placeholder = "Ask about your Mac…"
		in.SetVirtualCursor(true)
		m.asking = &askState{input: in}
	}
	st := *m.asking
	blink := st.input.Focus()
	m.asking = &st
	m.Overlay, m.scroll, m.Flash = overlayAsk, 0, ""
	if strings.TrimSpace(question) == "" {
		return m, blink
	}
	return m.askSend(question)
}

// askSend sends the typed question to the model and adds it to the chat.
func (m TuiModel) askSend(raw string) (tea.Model, tea.Cmd) {
	q, err := ask.CleanQuestion(raw)
	if err != nil {
		m.Flash = "Type a question first, for example: why is my Mac full"
		return m, nil
	}
	st := *m.asking
	if st.busy() {
		m.Flash = "Wait for the answer to the last question."
		return m, nil
	}
	seq := len(st.turns) + 1
	st.turns = append(slices.Clone(st.turns), askTurn{seq: seq, question: q, started: time.Now()})
	st.back = 0
	st.input.SetValue("")
	m.asking = &st
	deps := m.Deps
	run := func() tea.Msg {
		res, err := deps.ask(context.Background(), q)
		return AskMsg{Seq: seq, Res: res, Err: err}
	}
	return m, tea.Batch(run, m.spin.Tick)
}

// askLoaded stores an answer in its turn. The page only shows it while it is
// open, so a closed page never reopens by itself.
func (m TuiModel) askLoaded(msg AskMsg) (tea.Model, tea.Cmd) {
	if m.asking == nil {
		return m, nil
	}
	st := *m.asking
	i := slices.IndexFunc(st.turns, func(t askTurn) bool { return t.seq == msg.Seq })
	if i < 0 {
		return m, nil
	}
	st.turns = slices.Clone(st.turns)
	st.turns[i].done = true
	if msg.Err != nil {
		st.turns[i].err = msg.Err
	} else {
		res := msg.Res
		st.turns[i].res = &res
	}
	st.back = 0
	m.asking = &st
	return m, nil
}

// askKey handles a key on the chat page: typing goes to the input line.
func (m TuiModel) askKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	st := *m.asking
	vis := m.askVisible()
	maxBack := max(0, len(m.askLines())-vis)
	switch msg.String() {
	case "esc":
		m.Overlay = OverlayNone
		return m, nil
	case "enter":
		return m.askSend(st.input.Value())
	case "up":
		st.back = min(maxBack, st.back+1)
	case "down":
		st.back = max(0, st.back-1)
	case "pgup":
		st.back = min(maxBack, st.back+vis-1)
	case "pgdown":
		st.back = max(0, st.back-(vis-1))
	default:
		var cmd tea.Cmd
		st.input, cmd = st.input.Update(msg)
		m.asking = &st
		return m, cmd
	}
	m.asking = &st
	return m, nil
}

// askVisible is how many lines of the chat the page shows: the page less the
// rule and the input line.
func (m TuiModel) askVisible() int { return max(1, m.bodyHeight()-2) }

// askLabel is the name above each answer.
func (m TuiModel) askLabel() string {
	return " " + m.t.brand.Render("◆ "+askModelName) + m.t.faint.Render("  on-device")
}

// askLines is the whole chat, one string per line.
func (m TuiModel) askLines() []string {
	t, st := m.t, m.asking
	var b strings.Builder
	if len(st.turns) == 0 {
		b.WriteString("\n" + m.askLabel() + "\n")
		b.WriteString("  " + t.Wrap("Ask about your disk, your memory or what is safe to clean. I answer from your latest scan, on this Mac. Nothing leaves it and nothing is changed.", 2) + "\n\n")
		b.WriteString("  " + t.muted.Render("Try:") + "\n")
		for _, q := range []string{"why is my Mac full", "what can I safely clean", "why is my Mac slow"} {
			b.WriteString("   " + t.brand.Render("›") + " " + t.text.Render(q) + "\n")
		}
	}
	for _, turn := range st.turns {
		m.askTurnView(&b, turn)
	}
	return strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
}

// askTurnView writes one question and its answer.
func (m TuiModel) askTurnView(b *strings.Builder, turn askTurn) {
	t := m.t
	b.WriteString("\n " + t.brand.Render("›") + " " + t.text.Render(display(turn.question)) + "\n\n")
	b.WriteString(m.askLabel() + "\n")
	switch {
	case !turn.done:
		fmt.Fprintf(b, "  %s %s %s\n", m.spin.View(), t.Title.Render("Thinking…"), t.faint.Render(fmtDur(time.Since(turn.started))))
	case turn.err != nil:
		var u *ask.UnavailableError
		if errors.As(turn.err, &u) {
			b.WriteString("  " + t.warn.Render("The on-device model can't be used: "+display(u.Reason)) + "\n")
		} else {
			b.WriteString("  " + t.warn.Render("Couldn't answer: "+display(turn.err.Error())) + "\n")
		}
	case turn.res != nil:
		res := display(*turn.res)
		b.WriteString("  " + t.Wrap(res.Answer, 2) + "\n")
		if len(res.Suggestions) > 0 {
			b.WriteString("\n  " + t.heading("Suggestions it points to") + "\n")
			for _, s := range res.Suggestions {
				fmt.Fprintf(b, "   %s  %-9s  %s  %s\n", t.ID.Render(s.ID), askSize(s.Bytes), s.Title, t.riskStyle(s.Risk).Render(string(s.Risk)))
			}
		}
		b.WriteString("\n  " + t.muted.Render(t.Wrap(footerAsk(res), 2)) + "\n")
	}
}

// askBody is the Ask page: the newest part of the chat, then the input line.
func (m TuiModel) askBody() string {
	st := m.asking
	if st == nil {
		return ""
	}
	vis := m.askVisible()
	lines := m.askLines()
	back := min(st.back, max(0, len(lines)-vis))
	end := len(lines) - back
	window := lines[max(0, end-vis):end]
	out := make([]string, 0, vis+2)
	out = append(out, window...)
	for len(out) < vis {
		out = append(out, "")
	}
	in := st.input
	in.SetWidth(max(10, m.w-6))
	in.SetStyles(textinput.DefaultStyles(m.t.dark))
	out = append(out, m.t.rule(m.w), " "+m.t.brand.Render("› ")+in.View())
	return strings.Join(out, "\n")
}

// askSize is a size for the list: unknown is never shown as 0.
func askSize(v model.Bytes) string {
	if v.Source == model.SourceUnknown {
		return "unknown"
	}
	return engine.DecimalBytes(v.Value)
}
