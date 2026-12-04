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
	"charm.land/lipgloss/v2"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/scanner"
)

// AskScanMsg reports that macdoc is scanning before it answers a /ask
// question, because the stored scan is older than 12 hours (docs/decisions/0023).
type AskScanMsg struct {
	Seq    int
	Age    string // how old the last scan is; empty when there is none
	Files  int64  // files seen so far
	Cancel context.CancelFunc
	Done   bool // the scan has ended
}

// AskStepMsg reports one step of a /ask answer as it happens: finding the
// suggestions, a lookup, the model's turn.
type AskStepMsg struct {
	Seq  int
	Step ask.Step
}

// turnStep is a step shown in a turn, with when it started and ended.
type turnStep struct {
	ask.Step
	start, end time.Time
}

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
	// scanning is set while macdoc scans before it answers; cancel stops it
	// (the question is then answered from the older scan, with a warning).
	scanning  bool
	scanAge   string
	files     int64
	cancel    context.CancelFunc
	scanStart time.Time
	skipped   bool // esc stopped the scan
	// steps are what macdoc has done for this answer so far, in order.
	steps []turnStep
}

// askState is the /ask page: a chat, with the questions asked so far and the
// line being typed. Every question is answered on its own; the model does not
// see the earlier ones.
type askState struct {
	turns []askTurn
	input textinput.Model
	back  int // lines scrolled up from the newest
	// history is what the chat remembers for follow-ups (docs/architecture/on-device-ai/chat-memory.md):
	// in memory only, emptied when a new scan loads, gone when you quit.
	history ask.History
}

// forgotten returns the chat with its memory emptied.
func (s *askState) forgotten() *askState {
	if s == nil || len(s.history) == 0 {
		return s
	}
	c := *s
	c.history = nil
	return &c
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
func (d *TuiDeps) ask(ctx context.Context, q string, hist ask.History, seq int) (ask.Result, error) {
	if d.Ask != nil {
		return d.Ask(ctx, d, q, hist)
	}
	res, _, err := answerQuestion(ctx, NewAnswerer(), d.Home, d.catalog(), q, hist, d.scanHooks(seq))
	return res, err
}

// scanHooks shows a scan before an answer in the chat: the turn says it is
// scanning, with a count of files, and esc cancels it.
func (d *TuiDeps) scanHooks(seq int) scanHooks {
	send := func(m AskScanMsg) {
		if d.send != nil {
			d.send(m)
		}
	}
	var last time.Time
	return scanHooks{
		Started: func(age string, cancel context.CancelFunc) {
			background(engine.StepScan)
			send(AskScanMsg{Seq: seq, Age: age, Cancel: cancel})
		},
		Progress: func(p scanner.Progress) {
			if time.Since(last) > 200*time.Millisecond {
				last = time.Now()
				send(AskScanMsg{Seq: seq, Files: p.Files})
			}
		},
		Finished: func() { send(AskScanMsg{Seq: seq, Done: true}) },
		Step: func(s ask.Step) {
			if d.send != nil {
				d.send(AskStepMsg{Seq: seq, Step: s})
			}
		},
	}
}

// askStepped records a step of an answer in its turn: a new one is added, an
// ended one is marked done where it started.
func (m TuiModel) askStepped(msg AskStepMsg) (tea.Model, tea.Cmd) {
	if m.asking == nil {
		return m, nil
	}
	st := *m.asking
	i := slices.IndexFunc(st.turns, func(t askTurn) bool { return t.seq == msg.Seq })
	if i < 0 || st.turns[i].done {
		return m, nil
	}
	st.turns = slices.Clone(st.turns)
	t := &st.turns[i]
	t.steps = slices.Clone(t.steps)
	now := time.Now()
	j := slices.IndexFunc(t.steps, func(s turnStep) bool { return s.Key == msg.Step.Key })
	switch {
	case msg.Step.Done && msg.Step.Transient:
		if j >= 0 { // shown only while it ran: it goes away now
			t.steps = slices.Delete(t.steps, j, j+1)
		}
	case j < 0:
		ts := turnStep{Step: msg.Step, start: now}
		if msg.Step.Done {
			ts.end = now
		}
		t.steps = append(t.steps, ts)
	default:
		t.steps[j].Step, t.steps[j].end = msg.Step, now
	}
	m.asking = &st
	return m, nil
}

// askScanning records a scan's progress in its turn.
func (m TuiModel) askScanning(msg AskScanMsg) (tea.Model, tea.Cmd) {
	if m.asking == nil {
		return m, nil
	}
	st := *m.asking
	i := slices.IndexFunc(st.turns, func(t askTurn) bool { return t.seq == msg.Seq })
	if i < 0 || st.turns[i].done {
		return m, nil
	}
	st.turns = slices.Clone(st.turns)
	t := &st.turns[i]
	switch {
	case msg.Done:
		if t.scanning {
			label, note := "Scanned your Mac", fmt.Sprintf("%s files", groupDigits(t.files))
			if t.skipped {
				label, note = "Skipped the scan", "using the older one"
			}
			t.steps = append(slices.Clone(t.steps), turnStep{Step: ask.Step{Key: "scan", Label: label, Note: note, Done: true}, start: t.scanStart, end: time.Now()})
		}
		t.scanning, t.cancel = false, nil
	case msg.Cancel != nil:
		t.scanning, t.scanAge, t.cancel, t.scanStart = true, msg.Age, msg.Cancel, time.Now()
	default:
		t.files = msg.Files
	}
	m.asking = &st
	return m, nil
}

// cancelScan stops the scan a turn is waiting on, and reports whether there was one.
func (s *askState) cancelScan() bool {
	for i, t := range s.turns {
		if !t.done && t.scanning && t.cancel != nil {
			t.cancel()
			s.turns = slices.Clone(s.turns)
			s.turns[i].skipped = true
			return true
		}
	}
	return false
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
	deps, hist := m.Deps, st.history
	run := func() tea.Msg {
		res, err := deps.ask(context.Background(), q, hist, seq)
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
		st.history = st.history.Remember(st.turns[i].question, res, time.Now())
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
		if st.cancelScan() {
			m.asking = &st
			return m, nil // a first esc stops the scan; the answer comes from the older one
		}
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

// askLabel is the name above each answer: Dr. Mac, in the mood of turn (nil
// for the empty chat), and that the model runs on this Mac.
func (m TuiModel) askLabel(turn *askTurn) string {
	return " " + m.drMac(turn) + " " + m.t.brand.Render(askName) + m.t.faint.Render("  on-device")
}

// askBubbleMin is the narrowest page that shows questions in a bubble on the
// right; a narrower one keeps them on the left.
const askBubbleMin = 60

// askBubble draws the person's question: a rounded box on the right of the
// page, at most six tenths of its width, with the lines left-aligned inside.
// Its border is in the text color, so it reads as the person's own.
func (m TuiModel) askBubble(q string) string {
	t := m.t
	q = display(q)
	label := t.info.Render(youAvatar) + " " + t.text.Bold(t.color).Render("you")
	if m.w < askBubbleMin {
		return " " + label + "\n " + t.brand.Render("›") + " " + t.text.Render(q)
	}
	inner := min(lipgloss.Width(q), m.w*6/10-4)
	box := m.chatBox(t.text.Render(wrapANSI(q, inner)), colText)
	return lipgloss.PlaceHorizontal(m.w-1, lipgloss.Right, label) + "\n" + lipgloss.PlaceHorizontal(m.w-1, lipgloss.Right, box)
}

// chatBox is the rounded box both sides of the chat use: one space of padding
// and a border in color d (the text color for the person, violet for Dr.
// Mac). body is already wrapped to fit.
func (m TuiModel) chatBox(body string, d duo) string {
	return lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(m.t.fg(d).GetForeground()).
		Padding(0, 1).Render(body)
}

// answerBubble draws Dr. Mac's words on the left of the page in the same box
// as the person's question, at most eight tenths of the page wide. Each part
// (a warning, the answer) is wrapped on its own and they are a blank line
// apart. A narrow page gets the parts unboxed, as before.
func (m TuiModel) answerBubble(parts []string) string {
	if m.w < askBubbleMin {
		var out []string
		for _, p := range parts {
			out = append(out, "  "+m.t.Wrap(p, 2))
		}
		return strings.Join(out, "\n\n")
	}
	inner := 0
	for _, p := range parts {
		inner = max(inner, lipgloss.Width(p))
	}
	inner = min(inner, m.w*8/10-4)
	wrapped := make([]string, len(parts))
	for i, p := range parts {
		wrapped[i] = wrapANSI(p, inner)
	}
	box := m.chatBox(strings.Join(wrapped, "\n\n"), colBrand)
	return " " + strings.ReplaceAll(box, "\n", "\n ")
}

// youAvatar marks the person's own questions: a small bear, so it is never
// mistaken for Dr. Mac. One-column characters only, like Dr. Mac's frames.
const youAvatar = "ʕ•ᴥ•ʔ"

// askLines is the whole chat, one string per line.
func (m TuiModel) askLines() []string {
	t, st := m.t, m.asking
	var b strings.Builder
	if len(st.turns) == 0 {
		b.WriteString("\n" + m.askLabel(nil) + "\n\n")
		b.WriteString("  " + t.Wrap("Dr. Mac here. Ask about your disk, your memory or what is safe to clean. I look, you decide: I answer from your latest scan with Apple's on-device model, nothing leaves this Mac and nothing is changed.", 2) + "\n\n")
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
	b.WriteString("\n" + m.askBubble(turn.question) + "\n\n")
	// The steps, or the answer bubble, start right under the label.
	b.WriteString(m.askLabel(&turn) + "\n")
	running := m.askSteps(b, turn)
	if turn.done && len(turn.steps) > 0 {
		b.WriteString("\n")
	}
	switch {
	case !turn.done && turn.scanning:
		fmt.Fprintf(b, "  %s %s %s\n", m.spin.View(), t.Title.Render("Scanning your Mac first…"), t.faint.Render(fmtDur(time.Since(turn.scanStart))))
		b.WriteString("  " + t.muted.Render(scanNote(turn)) + "\n")
	case !turn.done && !running:
		fmt.Fprintf(b, "  %s %s %s\n", m.spin.View(), t.Title.Render("Thinking…"), t.faint.Render(fmtDur(time.Since(turn.started))))
	case !turn.done:
	case turn.err != nil:
		var u *ask.UnavailableError
		msg := "Couldn't answer: " + display(turn.err.Error())
		if errors.As(turn.err, &u) {
			msg = "The on-device model can't be used: " + display(u.Reason)
		}
		b.WriteString(m.answerBubble([]string{t.warn.Render(msg)}) + "\n")
	case turn.res != nil:
		res := display(*turn.res)
		var parts []string
		if res.ScanWarning != "" {
			parts = append(parts, t.warn.Render(res.ScanWarning))
		}
		parts = append(parts, t.text.Render(res.Answer))
		b.WriteString(m.answerBubble(parts) + "\n")
		if len(res.Suggestions) > 0 {
			b.WriteString("\n  " + t.heading("Suggestions it points to") + "\n")
			for _, s := range res.Suggestions {
				fmt.Fprintf(b, "   %s  %-9s  %s  %s\n", t.ID.Render(s.ID), askSize(s.Bytes), s.Title, t.riskStyle(s.Risk).Render(string(s.Risk)))
			}
		}
	}
}

// askSteps writes the steps of a turn, one line each: a finished step with a
// tick, how long it took and its note; a running one with the spinner. It
// reports whether a step is still running.
func (m TuiModel) askSteps(b *strings.Builder, turn askTurn) bool {
	t := m.t
	running := false
	for _, s := range turn.steps {
		label := display(s.Label)
		switch {
		case !s.Done && turn.done:
			continue // an answer came while it was still marked running
		case !s.Done:
			running = true
			fmt.Fprintf(b, "  %s %s %s\n", m.spin.View(), t.Title.Render(label+"…"), t.faint.Render(fmtDur(time.Since(s.start))))
		default:
			mark := t.Ok.Render("✓")
			if s.Failed {
				mark = t.warn.Render("✗")
			}
			note := fmtDur(s.end.Sub(s.start))
			if s.Note != "" {
				note = display(s.Note) + " · " + note
			}
			fmt.Fprintf(b, "  %s %s %s\n", mark, t.muted.Render(label), t.faint.Render(note))
		}
	}
	return running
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

// scanNote says why macdoc is scanning, how far it has got, and how to skip it.
func scanNote(t askTurn) string {
	why := "There is no scan yet."
	if t.scanAge != "" {
		why = "Your last scan was " + t.scanAge + ", over 12 hours."
	}
	files := ""
	if t.files > 0 {
		files = fmt.Sprintf(" %d files so far.", t.files)
	}
	return why + files + " esc skips the scan and uses the older one."
}

// askSize is a size for the list: unknown is never shown as 0.
func askSize(v model.Bytes) string {
	if v.Source == model.SourceUnknown {
		return "unknown"
	}
	return engine.DecimalBytes(v.Value)
}
