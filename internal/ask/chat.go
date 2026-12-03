package ask

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// Kind is what a message needs, decided from its words alone before anything
// is read from disk (docs/decisions/0024-ask-routes-first-and-small-talk.md).
type Kind int

const (
	// KindDisk needs macdoc's data: the scan, the suggestions and the disk
	// reading.
	KindDisk Kind = iota
	// KindRefuse asks macdoc to clean or delete: the fixed refusal, with the
	// safest suggestions from the stored scan. It needs no model and no fresh
	// scan.
	KindRefuse
	// KindSmallTalk is a greeting, thanks or the like: Dr. Mac replies with
	// none of macdoc's data.
	KindSmallTalk
	// KindFixed gets a fixed reply that needs no data: off-topic, or "the
	// third one" when the last answer named two.
	KindFixed
)

// Triage decides what q needs, with the chat so far. It reads nothing; a
// message it can't place is KindDisk, so a real question always gets the full
// answer.
func Triage(q string, h History) Kind {
	rs := Resolve(q, h)
	switch {
	case rs.Reply != "":
		return KindFixed
	case rs.Refuse:
		return KindRefuse
	}
	// Any ID-shaped word counts here: whether it exists is checked later,
	// against the scan, on the disk path.
	r := Classify(rs.Routing, func(string) bool { return true })
	switch {
	case r.Refuse:
		return KindRefuse
	case r.SmallTalk:
		return KindSmallTalk
	case r.OffTopic:
		return KindFixed
	}
	return KindDisk
}

// Quick answers q when it needs none of macdoc's data, and reports whether it
// did. For KindDisk it returns false and the caller runs the full flow.
func Quick(ctx context.Context, a Answerer, q string, h History, onStep StepFunc) (Result, bool) {
	switch Triage(q, h) {
	case KindSmallTalk:
		return smallTalk(ctx, a, q, onStep), true
	case KindFixed:
		res, err := Run(ctx, a, q, Source{History: h, OnStep: onStep})
		return res, err == nil
	}
	return Result{}, false
}

// Chatter is an Answerer that can also make small talk: a short reply with no
// context and no tools. The helper is one; an Answerer without it gets the
// fixed greeting.
type Chatter interface {
	Chat(ctx context.Context, message string) (string, error)
}

// chatStep is the step label while Dr. Mac replies to small talk. It is
// transient: the line goes away when the reply comes.
const chatStep = "Scrubbing in"

// greeting is the reply to small talk when the model can't give one.
const greeting = "Hi, I'm Dr. Mac. Ask me why your Mac is full, why it's slow, or what's safe to clean."

// smallTalk replies to small talk. The model gets the message and nothing
// else; its words are checked like any answer (no ID, no path survives), and
// when it can't reply the fixed greeting is used.
func smallTalk(ctx context.Context, a Answerer, q string, onStep StepFunc) Result {
	res := Result{Question: q, Available: true, Suggestions: []Suggestion{}, ToolsUsed: []string{}, SmallTalk: true, Answer: greeting}
	c, ok := a.(Chatter)
	if !ok || a.Available(ctx) != nil {
		return res
	}
	if onStep != nil {
		onStep(Step{Key: "chat", Label: chatStep, Transient: true})
	}
	text, err := c.Chat(ctx, q)
	if err == nil {
		text, _, _ = Validate(Reply{Answer: text}, nil)
	}
	failed := err != nil || strings.TrimSpace(text) == ""
	if onStep != nil {
		onStep(Step{Key: "chat", Label: chatStep, Done: true, Failed: failed, Transient: true})
	}
	if !failed {
		res.Answer = text
	}
	return res
}

// chatTimeout bounds one small-talk reply.
const chatTimeout = 30 * time.Second

// Chat asks the helper's chat mode for a short reply to message, with no
// context and no tools. It needs a helper that reports protocol 3; an older
// one gets an error, and the caller falls back to the fixed greeting.
func (h *Helper) Chat(ctx context.Context, message string) (string, error) {
	if h.protocol < 3 {
		return "", errors.New("this " + HelperName + " helper has no chat mode")
	}
	// The kind tells the model whether to introduce itself: only for a
	// greeting or "who are you", never for "ok" or "thanks".
	body, err := json.Marshal(map[string]string{"question": message, "kind": smallTalkKind(message)})
	if err != nil {
		return "", err
	}
	out, err := h.Runner.Run(ctx, h.command(chatTimeout, body, "chat"))
	switch {
	case err != nil:
		return "", err
	case out.ExitCode == helperUnavailable:
		return "", &UnavailableError{Reason: strings.TrimSpace(string(out.Stderr))}
	case out.ExitCode != 0:
		return "", errors.New("the on-device model couldn't reply: " + strings.TrimSpace(string(out.Stderr)))
	}
	var r struct {
		Answer string `json:"answer"`
	}
	if err := json.Unmarshal(out.Stdout, &r); err != nil {
		return "", errors.New("the on-device model gave a reply macdoc couldn't read")
	}
	return r.Answer, nil
}
