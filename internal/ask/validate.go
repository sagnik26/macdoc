package ask

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/textsafe"
)

// maxAnswer caps the answer text, in characters.
const maxAnswer = 1500

// idPattern finds suggestion IDs ("O-qgqse7"): the lowercase base32 body the
// engine builds IDs from, 6 characters or longer.
var idPattern = regexp.MustCompile(`(?i)\bO-[a-z2-7]{6,}\b`)

// pathPattern finds what looks like a file path in the model's words: a word
// that starts with "/" or "~/" (ADR 0002: IDs, not paths).
var pathPattern = regexp.MustCompile(`(^|[\s(\["'])(~?/[A-Za-z0-9._~@+-][^\s)\]"',;]*)`)

// Validate checks a model reply against macdoc's own suggestions. known maps
// each existing suggestion ID to its suggestion.
//
// The returned IDs are the ones the reply names, in order, that exist in
// known (each once). The returned text has every ID that does not exist
// taken out, every path replaced with "[path]", and terminal escapes and
// invisible characters removed. dropped counts the unknown IDs removed from
// both the list and the text.
func Validate(reply Reply, known map[string]model.Opportunity) (text string, ids []string, dropped int) {
	seen := map[string]bool{}
	add := func(raw string) {
		id := normalizeID(raw)
		switch {
		case id == "":
		case seen[id]:
		case !has(known, id):
			seen[id] = true
			dropped++
		default:
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, raw := range reply.SuggestionIDs {
		add(raw)
	}

	text = textsafe.Terminal(reply.Answer)
	for _, m := range idPattern.FindAllString(text, -1) {
		add(m)
	}
	text = idPattern.ReplaceAllStringFunc(text, func(m string) string {
		id := normalizeID(m)
		if has(known, id) {
			return id
		}
		return "[unknown ID removed]"
	})
	text = scrubPaths(text)
	text = strings.Join(strings.Fields(text), " ")
	if utf8.RuneCountInString(text) > maxAnswer {
		text = string([]rune(text)[:maxAnswer]) + "…"
	}
	return text, ids, dropped
}

func has(known map[string]model.Opportunity, id string) bool {
	_, ok := known[id]
	return ok
}

// normalizeID returns raw as "O-xxxxxx" in macdoc's own spelling (lowercase
// body), or "" if it isn't shaped like an ID.
func normalizeID(raw string) string {
	raw = strings.TrimSpace(raw)
	if !idPattern.MatchString(raw) || len(idPattern.FindString(raw)) != len(raw) {
		return ""
	}
	return "O-" + strings.ToLower(raw[2:])
}

// scrubPaths replaces file paths in s with "[path]".
func scrubPaths(s string) string {
	return pathPattern.ReplaceAllString(s, "${1}[path]")
}
