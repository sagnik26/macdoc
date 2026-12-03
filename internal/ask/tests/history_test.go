package tests

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
)

func turn(q string, ids ...string) ask.Turn {
	return ask.Turn{Question: q, IDs: ids, Gist: "answer to " + q}
}

func TestHistoryKeepsTheLastThreeTurnsAndNeverChangesTheReceiver(t *testing.T) {
	var h ask.History
	for _, q := range []string{"one", "two", "three", "four", "five"} {
		next := h.Add(turn(q))
		if len(h) > 0 && h[len(h)-1].Question == q {
			t.Fatalf("Add changed the receiver")
		}
		h = next
	}
	if len(h) != ask.MaxTurns || h[0].Question != "three" || h[2].Question != "five" {
		t.Errorf("history = %+v", h)
	}
}

func TestHistoryCutsLongFields(t *testing.T) {
	long := strings.Repeat("x", 1000)
	h := ask.History{}.Add(ask.Turn{Question: "q", Gist: long, IDs: []string{"O-a", "O-b", "O-c", "O-d", "O-e", "O-f", "O-g"}})
	if n := utf8.RuneCountInString(h[0].Gist); n > 201 {
		t.Errorf("gist is %d characters", n)
	}
	if len(h[0].IDs) != 5 {
		t.Errorf("ids = %v", h[0].IDs)
	}
}

// Only a real answer is remembered: a refusal, an off-topic reply or "no such
// one" must not steer the next question.
func TestHistoryRemembersOnlyRealAnswers(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	stub := eval.Stub{Reply: ask.Reply{Answer: "Start with Xcode DerivedData (O-deriv7).", SuggestionIDs: []string{"O-deriv7"}}}
	var h ask.History
	for _, q := range []string{"delete everything for me", "what's the weather"} {
		res, err := ask.Run(context.Background(), stub, q, f.Source())
		if err != nil {
			t.Fatal(err)
		}
		h = h.Remember(q, res, time.Now())
	}
	if len(h) != 0 {
		t.Fatalf("a fixed reply was remembered: %+v", h)
	}
	res, err := ask.Run(context.Background(), stub, "why is my Mac full", f.Source())
	if err != nil {
		t.Fatal(err)
	}
	h = h.Remember("why is my Mac full", res, time.Now())
	if len(h) != 1 || len(h[0].IDs) != 1 || h[0].IDs[0] != "O-deriv7" {
		t.Errorf("history = %+v", h)
	}
	// "the third one" is a fixed reply too.
	src := f.Source()
	src.History = ask.History{turn("q", "O-deriv7")}
	res, err = ask.Run(context.Background(), stub, "and the third one?", src)
	if err != nil || len(h.Remember("and the third one?", res, time.Now())) != len(h) {
		t.Errorf("a no-such-item reply was remembered (err %v)", err)
	}
}

func contextOf(t *testing.T, h ask.History) map[string]any {
	t.Helper()
	src := loadFixtures(t)["ios-dev"].Source()
	src.History = h
	var doc map[string]any
	if err := json.Unmarshal([]byte(ask.BuildContext(src)), &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// The model sees at most the last two turns, in under 700 bytes.
func TestContextCarriesTheLastTwoTurnsWithinTheCap(t *testing.T) {
	long := strings.Repeat("word ", 100)
	h := ask.History{}
	for _, q := range []string{"first question", "second question", "third question"} {
		h = h.Add(ask.Turn{Question: q + " " + long, IDs: []string{"O-deriv7", "O-simios"}, Gist: long})
	}
	earlier, ok := contextOf(t, h)["earlier_in_this_chat"].([]any)
	if !ok || len(earlier) == 0 || len(earlier) > 2 {
		t.Fatalf("earlier_in_this_chat = %v", earlier)
	}
	b, _ := json.Marshal(earlier)
	if len(b) > 700 {
		t.Errorf("the block is %d bytes", len(b))
	}
	last := earlier[len(earlier)-1].(map[string]any)
	if !strings.HasPrefix(last["question"].(string), "third question") {
		t.Errorf("the newest turn is not last: %v", last["question"])
	}
}

func TestContextHasNoEarlierBlockWithoutHistoryAndNoPaths(t *testing.T) {
	if _, ok := contextOf(t, nil)["earlier_in_this_chat"]; ok {
		t.Error("a first question carries an earlier_in_this_chat block")
	}
	h := ask.History{}.Add(ask.Turn{Question: "q", Gist: "look in /Users/me/Library/Caches \x1b[31mred\x1b[0m"})
	b, _ := json.Marshal(contextOf(t, h)["earlier_in_this_chat"])
	if strings.Contains(string(b), "/Users/me") || strings.Contains(string(b), "\x1b") || !strings.Contains(string(b), "[path]") {
		t.Errorf("earlier block: %s", b)
	}
}

// A remembered turn expires with the scan's 12 hours, and is dropped when the
// scan changes: the IDs in it may not exist any more. A turn with no time or
// scan (written by hand in an eval) is kept.
func TestHistoryDropsTurnsOlderThanTheTTLOrFromAnotherScan(t *testing.T) {
	now := time.Now()
	h := ask.History{}.
		Add(ask.Turn{Question: "too old", At: now.Add(-13 * time.Hour), ScanID: "s1"}).
		Add(ask.Turn{Question: "other scan", At: now, ScanID: "s0"}).
		Add(ask.Turn{Question: "fine", At: now.Add(-time.Hour), ScanID: "s1"})
	h = h.Add(ask.Turn{Question: "by hand"})
	var got []string
	for _, tn := range h.Fresh(now, "s1") {
		got = append(got, tn.Question)
	}
	// "too old" was already pushed out by the three-turn limit; "other scan"
	// is from another scan.
	if strings.Join(got, ",") != "fine,by hand" {
		t.Errorf("kept %v, want fine and by hand", got)
	}
	old := ask.History{}.Add(ask.Turn{Question: "too old", At: now.Add(-13 * time.Hour), ScanID: "s1"})
	if len(old.Fresh(now, "s1")) != 0 {
		t.Error("a turn older than 12 hours was kept")
	}
}

// Run applies it: a "why?" after an expired chat is a first question again.
func TestRunForgetsAnExpiredChat(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	now := time.Now()
	src.Now = now
	src.History = ask.History{}.Add(ask.Turn{Question: "why is my Mac full", IDs: []string{"O-deriv7"}, Gist: "DerivedData.", At: now.Add(-13 * time.Hour)})
	a := &fakeAnswerer{reply: ask.Reply{Answer: "ok"}}
	res, err := ask.Run(context.Background(), a, "why?", src)
	if err != nil || a.got.Question != "" || !strings.Contains(res.Answer, "only answer questions about this Mac") {
		t.Errorf("an expired chat still shaped the question: err %v, asked %q, answer %q", err, a.got.Question, res.Answer)
	}
	src.History = ask.History{}.Add(ask.Turn{Question: "why is my Mac full", Gist: "DerivedData.", At: now.Add(-time.Hour), ScanID: "old"})
	src.ScanID = "new"
	res, err = ask.Run(context.Background(), a, "why?", src)
	if err != nil || a.got.Question != "" || !strings.Contains(res.Answer, "only answer questions about this Mac") {
		t.Errorf("a chat from another scan still shaped the question: err %v, answer %q", err, res.Answer)
	}
}
