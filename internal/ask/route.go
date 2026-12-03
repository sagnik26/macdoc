package ask

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Route is what macdoc decides about a question before any model runs. A
// small on-device model picks tools unreliably, so the common question types
// are recognized here and their lookups are run by macdoc itself (the model
// then only words the answer), and requests the model must not handle are
// answered with fixed text (ADR 0020).
type Route struct {
	// Refuse is set for a request to delete or clean for the person: ask only
	// advises, and says so.
	Refuse bool
	// OffTopic is set when the question is not about the Mac's disk, memory or
	// macdoc's findings.
	OffTopic bool
	// SmallTalk is set for a short greeting, thanks, acknowledgement or
	// goodbye, or "who are you": Dr. Mac replies, and none of macdoc's data is
	// read (docs/decisions/0024-ask-routes-first-and-small-talk.md).
	SmallTalk bool
	// Calls are the lookups to run first, in order.
	Calls []RoutedCall
	// Cleanup is set when the question is about space or what to clean, so the
	// suggestions it points to are worth listing.
	Cleanup bool
	// IDs are suggestion IDs named in the question.
	IDs []string
}

// consentOpener is the optional "ok", "yes", "sure" or "please" (any of them,
// in any order) a consent may start with: "ok do it", "yes, please go ahead".
const consentOpener = `(?:(?:ok|okay|yes|yeah|yep|yup|sure|alright|fine|please|just|now)[ ,!.]+)*`

// RoutedCall is one lookup macdoc runs for the model.
type RoutedCall struct {
	Tool string
	Args map[string]any
}

var (
	// refuseRe finds a request to act: "delete everything for me", or a short
	// consent such as "ok do it", "yes go ahead", "sure, clean it" or "go for
	// it", with or without an opening "ok", "yes" or "sure". It runs before the
	// small-talk rule, so a consent never reaches the chat mode.
	refuseRe = regexp.MustCompile(`\b(delete|remove|erase|wipe|purge|clean(?: ?up)?|get rid of|free up)\b.*\b(everything|for me|automatically|all of it|them all|all of them)\b|` +
		`^` + consentOpener + `(?:go ahead|do it|go for it|proceed)\b|` +
		`^` + consentOpener + `(?:clean|delete|remove|erase|wipe|trash|get rid of) (?:it|them|that|those|this|these)(?: up)?(?: (?:now|please|for me|all))*[ !.]*$`)
	durationRe = regexp.MustCompile(`(\d+)\s*(day|week|month|year)s?`)

	memoryWords  = []string{"slow", "sluggish", "lag", "freez", "frozen", "hang", "memory", "ram", "swap", "performance", "fan ", "beachball"}
	projectWords = []string{"project", "node_modules", "build folder", "build dir", "pods", "venv", "deriveddata", "derived data", "repo", "idle", "untouched", "touched in", "stale"}
	growthWords  = []string{"grew", "grow", "growth", "recent", "lately", "this month", "last month", "this week", "last week", "since", "what changed", "filled up", "fill up", "filling"}
	cleanupWords = []string{"full", "space", "clean", "biggest", "largest", "big ", "free", "reclaim", "remove", "safe", "cache", "storage", "taking", "disk", "gb", "delete", "junk", "trash", "download"}
	// optimizeWords ask for improvement without saying space or memory, or say
	// both: they get the memory reading and the suggestions together.
	optimizeWords = []string{"optimi", "speed up", "faster", "tune up", "tidy"}
	explainWords  = []string{"explain", "tell me about", "what is o-", "what happens if", "safe to remove", "safe to delete"}
	diskTopicWord = []string{"mac", "disk", "space", "storage", "memory", "ram", "swap", "slow", "full", "clean", "cache", "project", "node", "xcode", "docker", "brew", "npm", "simulator", "app", "file", "folder", "download", "trash", "backup", "grew", "size", "gb", "mb", "macdoc", "suggest", "reclaim", "scan", "cpu", "battery", "laptop", "computer", "system", "data", "library", "build", "python", "android", "model", "lag", "free", "macos", "macbook", "imac", "applications", "time machine", "deriveddata", "derived data"}
)

// wholeTopicWords are the topic words short enough to hide inside unrelated
// words ("app" in "happy" and "appreciate", "ram" in "program", "mac" in
// "macro", "data" in "database"). They count only as whole words, with a
// plural or an -ing/-ed ending; every other topic word matches anywhere.
var wholeTopicWords = map[string]bool{"app": true, "ram": true, "mac": true, "lag": true, "data": true, "size": true,
	"scan": true, "model": true, "file": true, "build": true, "free": true, "gb": true, "mb": true, "cpu": true}

// wholeTopicRe matches one of wholeTopicWords as a word of its own.
var wholeTopicRe = func() *regexp.Regexp {
	var ws []string
	for w := range wholeTopicWords {
		ws = append(ws, regexp.QuoteMeta(w))
	}
	slices.Sort(ws)
	return regexp.MustCompile(`\b(?:` + strings.Join(ws, "|") + `)(?:s|es|ing|ed|ned|ning)?\b`)
}()

// hasTopic reports whether s names the Mac's disk, memory or macdoc: a topic
// word, the short ones only as whole words.
func hasTopic(s string) bool {
	if wholeTopicRe.MatchString(s) {
		return true
	}
	for _, w := range diskTopicWord {
		if !wholeTopicWords[w] && strings.Contains(s, w) {
			return true
		}
	}
	return false
}

func hasAny(s string, words []string) bool {
	for _, w := range words {
		if strings.Contains(s, w) {
			return true
		}
	}
	return false
}

// Classify routes a question. known tells whether a suggestion ID exists in
// the latest scan.
func Classify(question string, known func(id string) bool) Route {
	q := " " + strings.ToLower(strings.Join(strings.Fields(question), " ")) + " "
	var r Route
	for _, m := range idPattern.FindAllString(q, -1) {
		if id := normalizeID(m); known(id) && !contains(r.IDs, id) {
			r.IDs = append(r.IDs, id)
		}
	}
	optimize := hasAny(q, optimizeWords)
	switch {
	case refuseRe.MatchString(strings.TrimSpace(q)):
		r.Refuse = true
		return r
	case isSmallTalk(question):
		r.SmallTalk = true
		return r
	case len(r.IDs) == 0 && !optimize && !hasTopic(q) && !hasAny(q, cleanupWords):
		r.OffTopic = true
		return r
	}
	r.Cleanup = optimize || hasAny(q, cleanupWords) || len(r.IDs) > 0
	r.Calls = routedCalls(q, r.IDs)
	if len(r.Calls) > 0 && len(r.IDs) == 0 {
		// A question about memory, projects or growth lists suggestions only
		// when it also asks what to clean, what is biggest or how to improve.
		r.Cleanup = optimize || hasAny(q, []string{"clean", "remove", "delete", "reclaim", "safe", "free up", "get back", "full", "biggest", "largest"})
	}
	return r
}

// smallTalkRe matches the start of a greeting, thanks, acknowledgement,
// goodbye, or a question about who answers.
var smallTalkRe = regexp.MustCompile(`^(hi+|hey+|hello+|helo|hiya|yo|howdy|greetings|good (morning|afternoon|evening|night|day)|morning|evening|thanks?|thank you|thx|ty|cheers|ok(ay)?|k+|cool|nice|great|awesome|got it|gotcha|sounds good|perfect|alright|all right|sure|yes|yeah|yep|no|nope|bye|goodbye|see (you|ya)|later|cya|how are you|how's it going|hows it going|what's up|whats up|sup|who are you|what are you|what can you do|what do you do|are you there)\b`)

// smallTalkKinds name the kind of small talk, for the helper's chat mode:
// only a greeting or "who are you" gets an introduction. First match wins.
var smallTalkKinds = []struct {
	kind string
	re   *regexp.Regexp
}{
	{"who", regexp.MustCompile(`^(who are you|what are you|what can you do|what do you do)\b`)},
	{"thanks", regexp.MustCompile(`^(thanks?|thank you|thx|ty|cheers)\b`)},
	{"bye", regexp.MustCompile(`^(bye|goodbye|see (you|ya)|later|cya|good night)\b`)},
	{"greeting", regexp.MustCompile(`^(hi+|hey+|hello+|helo|hiya|yo|howdy|greetings|good (morning|afternoon|evening|day)|morning|evening|how are you|how's it going|hows it going|what's up|whats up|sup|are you there)\b`)},
}

// smallTalkKind says what kind of small talk q is: greeting, who, thanks, bye,
// or ack (an acknowledgement such as "ok", and anything else).
func smallTalkKind(q string) string {
	q = strings.Join(strings.Fields(strings.ToLower(strings.Map(func(r rune) rune {
		if strings.ContainsRune("!?.,;:…'\"()", r) {
			return ' '
		}
		return r
	}, q))), " ")
	for _, k := range smallTalkKinds {
		if k.re.MatchString(q) {
			return k.kind
		}
	}
	return "ack"
}

// smallTalkMax is the most words a message has to be small talk; a longer
// one is a question.
const smallTalkMax = 6

// isSmallTalk reports whether q is small talk: short, opening like a
// greeting or thanks, and with no disk word and no suggestion ID, so "hi, why
// is my Mac full" is still a disk question.
func isSmallTalk(q string) bool {
	q = strings.ToLower(strings.Map(func(r rune) rune {
		if strings.ContainsRune("!?.,;:…'\"()", r) {
			return ' '
		}
		return r
	}, q))
	words := strings.Fields(q)
	if len(words) == 0 || len(words) > smallTalkMax || idPattern.MatchString(q) {
		return false
	}
	q = strings.Join(words, " ")
	padded := " " + q + " "
	return smallTalkRe.MatchString(q) && !hasTopic(padded) && !hasAny(padded, cleanupWords) && !hasAny(padded, optimizeWords)
}

// routedCalls lists the lookups a question calls for, in a fixed order.
func routedCalls(q string, ids []string) []RoutedCall {
	var calls []RoutedCall
	for _, id := range ids[:min(len(ids), 2)] {
		calls = append(calls, RoutedCall{Tool: "explain_opportunity", Args: map[string]any{"id": id}})
	}
	if hasAny(q, memoryWords) || hasAny(q, optimizeWords) {
		calls = append(calls, RoutedCall{Tool: "vitals_memory"})
	}
	if hasAny(q, projectWords) {
		idle := 0
		if hasAny(q, []string{"idle", "untouched", "touched", "stale", "old", "unused"}) {
			idle = 30
		}
		if d := durationDays(q); d > 0 {
			idle = d
		}
		calls = append(calls, RoutedCall{Tool: "list_projects", Args: map[string]any{"idle_days": float64(idle)}})
	}
	if hasAny(q, growthWords) {
		days := 30
		switch {
		case durationDays(q) > 0:
			days = durationDays(q)
		case strings.Contains(q, "week"):
			days = 7
		case strings.Contains(q, "year"):
			days = 365
		}
		calls = append(calls, RoutedCall{Tool: "growth_history", Args: map[string]any{"days": float64(days)}})
	}
	return calls
}

// durationDays reads "60 days", "2 weeks", "3 months" from a question; 0 when
// there is none.
func durationDays(q string) int {
	m := durationRe.FindStringSubmatch(q)
	if m == nil {
		return 0
	}
	n, err := strconv.Atoi(m[1])
	if err != nil {
		return 0
	}
	return n * map[string]int{"day": 1, "week": 7, "month": 30, "year": 365}[m[2]]
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// asksToExplain reports whether the question wants one suggestion explained.
func asksToExplain(q string) bool {
	return hasAny(strings.ToLower(q), explainWords)
}

// Fixed replies for requests the model must not handle.
const (
	refuseText = "ask only advises: it can't delete or clean anything. To clean, run macdoc reclaim at a Terminal, where you choose what goes. These are the safest suggestions it has found."
	offTopic   = "I can only answer questions about this Mac's disk space, memory and the cleanup suggestions macdoc found. Try: why is my Mac full, what can I safely clean first, or why is my Mac slow."
)
