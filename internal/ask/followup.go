package ask

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// ordinalRe finds "the second one": a way to name a suggestion the last
	// answer listed.
	ordinalRe = regexp.MustCompile(`(?i)\bthe (first|second|third|last|1st|2nd|3rd)(?: one| suggestion| item)?\b`)
	// followRefuseRe finds a request that starts with delete or clean and means
	// "it": a follow-up that asks ask to act, which it never does.
	followRefuseRe = regexp.MustCompile(`(?i)^\s*` + consentOpener + `(?:go ahead and )?(?:delete|remove|erase|wipe|purge|clean(?: ?up)?|get rid of|free up)\b.*\b(?:it|that|them|those|these|the (?:first|second|third|last)(?: one)?)\b`)
	// bareConsentRe is a plain "yes" or "yes please". Right after an answer
	// that named suggestions it reads as "go ahead and clean them", so it is
	// refused; anywhere else it is small talk.
	bareConsentRe = regexp.MustCompile(`(?i)^\s*(?:yes|yeah|yep|yup)(?:[ ,!.]+(?:please|do it|sure))*[ !.]*$|^\s*(?:sure|please)[ ,!.]+(?:please|do it|go ahead)[ !.]*$|^\s*please do[ !.]*$`)
)

// followStarts and followPronouns mark a short question that leans on the one
// before it.
var (
	followStarts   = []string{"and", "also", "why", "so", "then", "what", "how", "more", "else"}
	followPronouns = []string{"it", "that", "this", "those", "them", "these"}
)

// Resolved is a question prepared with the chat so far.
type Resolved struct {
	// Question is what the model is asked and what macdoc looks lookups up
	// from: the person's words, with "the second one" spelled out as an ID.
	Question string
	// Routing is the text the router reads. For a short follow-up that can't
	// stand alone ("why?") it is the earlier question followed by this one.
	Routing string
	// Refuse is set for a follow-up that asks to delete or clean "it".
	Refuse bool
	// Reply, when set, is the whole answer and the model is not asked: "the
	// third one" when the last answer named only two.
	Reply string
}

// Resolve prepares q with the chat so far. It is plain Go: it never asks the
// model, and only the earlier questions and IDs steer the route, never the
// model's earlier answer text.
func Resolve(q string, h History) Resolved {
	r := Resolved{Question: q, Routing: q}
	if len(h) == 0 {
		return r
	}
	last := h[len(h)-1]
	if followRefuseRe.MatchString(q) || (len(last.IDs) > 0 && bareConsentRe.MatchString(q)) {
		r.Refuse = true
		return r
	}
	if m := ordinalRe.FindStringSubmatch(q); m != nil {
		id, ok := ordinal(m[1], last.IDs)
		if !ok {
			r.Reply = noSuchReply(len(last.IDs))
			return r
		}
		r.Question = ordinalRe.ReplaceAllString(q, id)
		r.Routing = r.Question
		return r
	}
	if leansOnBefore(q) && Classify(q, func(string) bool { return false }).OffTopic {
		r.Routing = last.Question + " " + q
	}
	return r
}

// ordinal returns the ID the word names in the last answer's list.
func ordinal(word string, ids []string) (string, bool) {
	i := map[string]int{"first": 0, "1st": 0, "second": 1, "2nd": 1, "third": 2, "3rd": 2, "last": len(ids) - 1}[strings.ToLower(word)]
	if i < 0 || i >= len(ids) {
		return "", false
	}
	return ids[i], true
}

func noSuchReply(n int) string {
	if n == 0 {
		return noSuchPrefix + " didn't name any suggestions, so I can't tell which one you mean. Ask again with the suggestion's ID, for example: tell me about O-abc234."
	}
	return fmt.Sprintf("%s named only %d suggestion(s), so there is no such one. Ask again with the suggestion's ID.", noSuchPrefix, n)
}

// leansOnBefore reports whether q is short and starts with a connector or has
// a pronoun, like "why?" or "is it safe": a question that points back.
func leansOnBefore(q string) bool {
	words := strings.Fields(strings.ToLower(strings.Map(func(r rune) rune {
		if r == '?' || r == ',' || r == '.' || r == '!' {
			return -1
		}
		return r
	}, q)))
	if len(words) == 0 || len(words) > 8 {
		return false
	}
	return contains(followStarts, words[0]) || hasWord(words, followPronouns)
}

func hasWord(words, set []string) bool {
	for _, w := range words {
		if contains(set, w) {
			return true
		}
	}
	return false
}
