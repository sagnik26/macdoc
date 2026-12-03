package tests

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
)

// chattyAnswerer is a model that can also make small talk.
type chattyAnswerer struct {
	scriptedAnswerer
	chats int
}

func (c *chattyAnswerer) Chat(context.Context, string) (string, error) {
	c.chats++
	return "Hi, I'm Dr. Mac. Want to know why your Mac is full?", nil
}

// Small talk is answered by Dr. Mac at once: no scan even when the stored one
// is days old, no suggestions, no disk check, and the answer mode is never
// asked. A disk question right after still takes the full flow.
func TestAskSmallTalkSkipsTheScanAndTheData(t *testing.T) {
	cliFixture(t)
	a := &chattyAnswerer{scriptedAnswerer: scriptedAnswerer{reply: func(ask.Request) ask.Reply { return ask.Reply{Answer: "Memory is fine."} }}}
	useAnswerer(t, a)
	scans := fakeRefresh(t, nil)
	ageScanBy(t, 72*time.Hour)

	out, _, err := runSplit(t, "ask", "--json", "hi")
	if err != nil {
		t.Fatal(err)
	}
	res := askEnvelope(t, out)
	if *scans != 0 || a.asked != 0 || a.chats != 1 {
		t.Errorf("hi: scans %d, answer mode %d, chat %d; want 0, 0, 1", *scans, a.asked, a.chats)
	}
	if !strings.Contains(res.Answer, "Dr. Mac") || res.Rescanned || len(res.Suggestions) != 0 {
		t.Errorf("hi: %+v", res)
	}

	text, _, err := runSplit(t, "ask", "hi")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "Answered on this Mac.") || strings.Contains(text, "From the scan ,") {
		t.Errorf("small talk names no scan in its closing line:\n%s", text)
	}

	if _, _, err := runSplit(t, "ask", "--json", "why is my Mac full"); err != nil {
		t.Fatal(err)
	}
	if *scans != 1 || a.asked != 1 {
		t.Errorf("a disk question after small talk: scans %d, answer mode %d; want 1 and 1", *scans, a.asked)
	}
}

// Off-topic gets the fixed reply at once, with nothing read and no model.
func TestAskOffTopicIsAnsweredAtOnce(t *testing.T) {
	cliFixture(t)
	a := goodAnswerer(t)
	scans := fakeRefresh(t, nil)
	ageScanBy(t, 72*time.Hour)
	out, _, err := runSplit(t, "ask", "--json", "write me a poem")
	if err != nil {
		t.Fatal(err)
	}
	if res := askEnvelope(t, out); !strings.Contains(res.Answer, "only answer questions about this Mac") || *scans != 0 || a.asked != 0 {
		t.Errorf("off-topic: %q, scans %d, asked %d", res.Answer, *scans, a.asked)
	}
}
