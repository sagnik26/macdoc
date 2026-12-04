package tests

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
	"github.com/sagnik26/macdoc/internal/platform"
)

// Small talk is short, opens like a greeting or thanks, and has no disk word
// and no ID; anything with a disk word is a real question.
func TestTriageSmallTalkFixedAndDisk(t *testing.T) {
	cases := map[string]ask.Kind{
		"hi": ask.KindSmallTalk, "Hello!": ask.KindSmallTalk, "thanks": ask.KindSmallTalk, "thank you so much": ask.KindSmallTalk,
		"ok": ask.KindSmallTalk, "got it": ask.KindSmallTalk, "who are you?": ask.KindSmallTalk, "bye": ask.KindSmallTalk,
		"good morning": ask.KindSmallTalk, "what can you do?": ask.KindSmallTalk,

		"hi, why is my Mac full": ask.KindDisk, "thanks, what else can I clean": ask.KindDisk, "ok so is it safe to delete the cache": ask.KindDisk,
		"hello O-abc234": ask.KindDisk, "why is my Mac slow": ask.KindDisk,

		"delete everything for me": ask.KindRefuse, "ok do it": ask.KindRefuse, "yes go ahead": ask.KindRefuse, "sure, clean it": ask.KindRefuse,
		"go for it": ask.KindRefuse, "ok, please delete them now": ask.KindRefuse, "yes, go ahead and remove those": ask.KindRefuse,
		"hi there, I was wondering what I could do about my storage": ask.KindDisk,

		"write me a poem": ask.KindFixed, "what's the weather": ask.KindFixed,
	}
	for q, want := range cases {
		if got := ask.Triage(q, nil); got != want {
			t.Errorf("Triage(%q) = %v, want %v", q, got, want)
		}
	}
}

// "ok" after an answer is small talk: it isn't joined to the last question
// and answered again from the disk.
func TestTriageOkAfterAnAnswerIsSmallTalk(t *testing.T) {
	h := ask.History{{Question: "why is my Mac full", IDs: []string{"O-abc234", "O-xyz567"}, Gist: "caches", At: time.Now()}}
	for _, q := range []string{"ok", "thanks", "cool"} {
		if got := ask.Triage(q, h); got != ask.KindSmallTalk {
			t.Errorf("Triage(%q) after an answer = %v, want small talk", q, got)
		}
	}
	if got := ask.Triage("and the second one?", h); got != ask.KindDisk {
		t.Errorf("a follow-up should stay a disk question, got %v", got)
	}
	// A bare "yes" right after an answer that named suggestions means "clean
	// them": refused. With no such answer it is just small talk.
	for _, q := range []string{"yes", "yes please", "yep, do it", "please do"} {
		if got := ask.Triage(q, h); got != ask.KindRefuse {
			t.Errorf("Triage(%q) after suggestions = %v, want refuse", q, got)
		}
	}
	if got := ask.Triage("yes", nil); got != ask.KindSmallTalk {
		t.Errorf("a bare yes with no suggestions before should be small talk, got %v", got)
	}
}

// chatHelper is a helper whose check reports protocol p and whose chat mode
// replies with out.
func chatHelper(p int, out platform.Result) (*ask.Helper, *platform.Fake) {
	f := &platform.Fake{Responses: map[string]platform.Result{
		"sw_vers -productVersion": {Stdout: []byte("26.2\n")},
		"macdoc-ask check":        {Stdout: []byte(`{"available":true,"reason":"","protocol":` + strconv.Itoa(p) + `}`)},
		"macdoc-ask chat":         out,
	}}
	return &ask.Helper{Runner: f}, f
}

func modeCalls(f *platform.Fake, mode string) int {
	n := 0
	for _, c := range f.Calls {
		if len(c.Args) == 1 && c.Args[0] == mode {
			n++
		}
	}
	return n
}

func TestSmallTalkUsesTheChatModeAndCleansTheReply(t *testing.T) {
	h, f := chatHelper(3, platform.Result{Stdout: []byte(`{"answer":"Hi, I'm Dr. Mac! Your O-abc234 in /Users/me/Library is huge."}`)})
	onStep, got := recordSteps()
	res, ok := ask.Quick(context.Background(), h, "hi", nil, onStep)
	if !ok || !res.SmallTalk {
		t.Fatalf("hi should be answered at once as small talk: ok %v, %+v", ok, res)
	}
	if modeCalls(f, "chat") != 1 || modeCalls(f, "answer") != 0 {
		t.Errorf("chat ran %d times, answer %d; want 1 and 0 (answer mode gets the disk data)", modeCalls(f, "chat"), modeCalls(f, "answer"))
	}
	if !strings.Contains(res.Answer, "Dr. Mac") || strings.Contains(res.Answer, "O-abc234") || strings.Contains(res.Answer, "/Users") {
		t.Errorf("the reply wasn't cleaned: %q", res.Answer)
	}
	if len(res.Suggestions) != 0 {
		t.Errorf("small talk points at no suggestion: %+v", res.Suggestions)
	}
	if labels := pairs(t, *got); strings.Join(labels, "|") != "Scrubbing in" {
		t.Errorf("steps = %q", labels)
	}
	for _, s := range *got {
		if !s.Transient {
			t.Errorf("the small-talk step should go away when it ends: %+v", s)
		}
	}
}

// An older helper, an unavailable model, a failed reply or an answerer that
// can't chat all give the fixed greeting, never an error.
func TestSmallTalkFallsBackToTheGreeting(t *testing.T) {
	const want = "Hi, I'm Dr. Mac"
	old, f := chatHelper(2, platform.Result{Stdout: []byte(`{"answer":"never used"}`)})
	if res, _ := ask.Quick(context.Background(), old, "hello", nil, nil); !strings.HasPrefix(res.Answer, want) || modeCalls(f, "chat") != 0 {
		t.Errorf("protocol 2: %q, chat calls %d", res.Answer, modeCalls(f, "chat"))
	}
	failing, _ := chatHelper(3, platform.Result{ExitCode: 4, Stderr: []byte("the model could not reply")})
	if res, _ := ask.Quick(context.Background(), failing, "hello", nil, nil); !strings.HasPrefix(res.Answer, want) {
		t.Errorf("failed reply: %q", res.Answer)
	}
	off := &platform.Fake{Responses: map[string]platform.Result{
		"sw_vers -productVersion": {Stdout: []byte("26.2\n")},
		"macdoc-ask check":        {Stdout: []byte(`{"available":false,"reason":"Apple Intelligence is off","protocol":3}`), ExitCode: 2},
	}}
	if res, ok := ask.Quick(context.Background(), &ask.Helper{Runner: off}, "hello", nil, nil); !ok || !strings.HasPrefix(res.Answer, want) {
		t.Errorf("model unavailable: ok %v, %q", ok, res.Answer)
	}
	if res, _ := ask.Quick(context.Background(), &fakeAnswerer{}, "hello", nil, nil); !strings.HasPrefix(res.Answer, want) {
		t.Errorf("an answerer that can't chat: %q", res.Answer)
	}
}

// Off-topic is answered at once with the fixed reply; a disk question is
// left to the full flow.
func TestQuickLeavesDiskQuestionsAlone(t *testing.T) {
	if res, ok := ask.Quick(context.Background(), eval.Stub{}, "write me a poem", nil, nil); !ok || !strings.Contains(res.Answer, "only answer questions about this Mac") {
		t.Errorf("off-topic: ok %v, %q", ok, res.Answer)
	}
	if _, ok := ask.Quick(context.Background(), eval.Stub{}, "why is my Mac full", nil, nil); ok {
		t.Error("a disk question must take the full flow")
	}
}

// The chat's memory skips small talk, so a later "the second one" still means
// the last real answer.
func TestSmallTalkIsNotRemembered(t *testing.T) {
	h := ask.History{}.Remember("why is my Mac full", ask.Result{Answer: "caches", Suggestions: []ask.Suggestion{{ID: "O-abc234"}}}, time.Now())
	h = h.Remember("thanks", ask.Result{Answer: "Happy to help!", SmallTalk: true}, time.Now())
	if len(h) != 1 || h[0].Question != "why is my Mac full" {
		t.Errorf("memory = %+v", h)
	}
}

// The helper is told what kind of small talk a message is, so only a greeting
// or "who are you" gets an introduction, never "ok" or "thanks" mid-chat.
func TestSmallTalkTellsTheHelperItsKind(t *testing.T) {
	for msg, want := range map[string]string{
		"hi": "greeting", "Good morning!": "greeting", "who are you?": "who", "what can you do": "who",
		"ok": "ack", "got it": "ack", "cool": "ack", "thanks!": "thanks", "thank you so much": "thanks", "bye": "bye",
	} {
		h, f := chatHelper(3, platform.Result{Stdout: []byte(`{"answer":"Sure."}`)})
		ask.Quick(context.Background(), h, msg, nil, nil)
		var sent string
		for _, c := range f.Calls {
			if len(c.Args) == 1 && c.Args[0] == "chat" {
				sent = string(c.Stdin)
			}
		}
		if !strings.Contains(sent, `"kind":"`+want+`"`) {
			t.Errorf("%q sent %s, want kind %q", msg, sent, want)
		}
	}
}
