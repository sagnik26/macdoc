package ask

import (
	"encoding/json"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/textsafe"
)

// The limits of the chat's memory (docs/architecture/on-device-ai/chat-memory.md). It is about a
// kilobyte of RAM: the last MaxTurns answered questions, cut short, and never
// written anywhere.
const (
	// MaxTurns is how many answered questions a chat remembers.
	MaxTurns = 3
	// sentTurns is how many of them the model is shown.
	sentTurns = 2
	// maxGist cuts a remembered answer, in characters.
	maxGist = 200
	// maxIDs is how many suggestion IDs one turn remembers.
	maxIDs = 5
	// maxEarlier caps the earlier_in_this_chat block in the context, in bytes
	// of JSON, so it never crowds out the suggestion list.
	maxEarlier = 700
	// ctxQuestion and ctxGist cut a turn once more when it goes in the context.
	ctxQuestion = 100
	ctxGist     = 140
)

// noSuchPrefix starts the fixed reply to "the third one" when the last answer
// named fewer suggestions. Such a reply is not remembered.
const noSuchPrefix = "My last answer"

// Turn is what a chat remembers of one answered question: the question, the
// IDs of the suggestions the answer pointed to, and the start of the answer.
// Everything in it was validated, so it holds no invented ID and no path.
type Turn struct {
	Question string
	IDs      []string
	Gist     string
	// At is when the answer was given, and ScanID the scan it used. A turn older
	// than engine.ScanTTL, or from another scan, is dropped by Fresh. Zero
	// values (a case written by hand in an eval) are never dropped.
	At     time.Time
	ScanID string
}

// History is the last few answered questions of one chat, oldest first. It
// lives in memory only. The zero value is an empty chat. Its methods return a
// new History and never change the receiver, so copies of a model are safe.
type History []Turn

// Add returns h with t added, cut to the limits and dropping the oldest turn
// past MaxTurns.
func (h History) Add(t Turn) History {
	t.Question = cutRunes(t.Question, MaxQuestion)
	t.Gist = cutRunes(t.Gist, maxGist)
	t.IDs = slices.Clone(t.IDs[:min(len(t.IDs), maxIDs)])
	out := append(slices.Clone(h), t)
	if len(out) > MaxTurns {
		out = out[len(out)-MaxTurns:]
	}
	return out
}

// Fresh returns h without the turns that are older than engine.ScanTTL or came
// from another scan: the IDs in them may not exist any more.
func (h History) Fresh(now time.Time, scanID string) History {
	return slices.DeleteFunc(slices.Clone(h), func(t Turn) bool {
		old := !t.At.IsZero() && now.Sub(t.At) > engine.ScanTTL
		other := scanID != "" && t.ScanID != "" && t.ScanID != scanID
		return old || other
	})
}

// Remember adds an answered question, from its validated result. It adds
// nothing for a fixed reply (a refusal, an off-topic reply, "no third one"),
// so one of those cannot steer the next question, nor for an empty answer.
func (h History) Remember(q string, res Result, now time.Time) History {
	if res.Answer == "" || res.SmallTalk || res.Answer == refuseText || res.Answer == offTopic || strings.HasPrefix(res.Answer, noSuchPrefix) {
		return h
	}
	var ids []string
	for _, s := range res.Suggestions {
		ids = append(ids, s.ID)
	}
	return h.Add(Turn{Question: q, IDs: ids, Gist: res.Answer, At: now, ScanID: res.ScanID})
}

// ctxTurn is a turn as the model reads it.
type ctxTurn struct {
	Question string   `json:"question"`
	Answer   string   `json:"answer"`
	IDs      []string `json:"ids,omitempty"`
}

// forContext returns the turns for the context, oldest first: at most
// sentTurns, newest preferred, within maxEarlier bytes of JSON.
func (h History) forContext() []ctxTurn {
	var out []ctxTurn
	size := 0
	for i := len(h) - 1; i >= 0 && len(out) < sentTurns; i-- {
		t := ctxTurn{Question: shorten(h[i].Question, ctxQuestion), Answer: shorten(h[i].Gist, ctxGist), IDs: h[i].IDs}
		b, err := json.Marshal(t)
		if err != nil || size+len(b) > maxEarlier {
			break
		}
		size += len(b)
		out = append([]ctxTurn{t}, out...)
	}
	return out
}

// shorten makes remembered text safe to put in front of the model: escapes and
// invisible characters removed, paths replaced, and the length cut.
func shorten(s string, n int) string {
	s = strings.Join(strings.Fields(textsafe.Model(s)), " ")
	return cutRunes(scrubPaths(s), n)
}

// cutRunes cuts s to n characters, with an ellipsis when it was longer.
func cutRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n]) + "…"
}
