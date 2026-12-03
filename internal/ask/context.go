package ask

import (
	"encoding/json"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/model"
	"github.com/sagnik26/macdoc/internal/textsafe"
)

// Limits that keep the context small enough for the on-device model.
const (
	maxSuggestions = 25
	maxTitle       = 80
)

type ctxDoc struct {
	ScanAge string            `json:"scan_age"`
	Disk    map[string]string `json:"disk,omitempty"`
	// Largest names the biggest suggestion, so a space question doesn't
	// depend on the small model finding it in the list.
	Largest     string            `json:"largest_suggestion,omitempty"`
	ByRisk      map[string]string `json:"reclaimable_by_risk,omitempty"`
	ByCategory  []ctxCategory     `json:"reclaimable_by_category,omitempty"`
	Lookups     map[string]string `json:"lookups,omitempty"`
	Suggestions []ctxSuggestion   `json:"suggestions"`
	// Earlier is what the chat remembers (docs/architecture/on-device-ai/chat-memory.md): background for
	// words like "it", never a source of facts.
	Earlier []ctxTurn `json:"earlier_in_this_chat,omitempty"`
	Note    string    `json:"note"`
}

type ctxCategory struct {
	Name string `json:"name"`
	Size string `json:"size"`
}

type ctxSuggestion struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Size      string `json:"size"`
	Risk      string `json:"risk"`
	IdleDays  *int   `json:"idle_days,omitempty"`
	Restore   string `json:"if_removed"`
	Toolchain string `json:"toolchain,omitempty"`
}

// BuildContext turns macdoc's data into the compact JSON the model reads.
// It holds IDs, titles, sizes (an unknown size says "unknown", never 0),
// risk and what removal costs: no paths, and nothing that isn't already in
// `macdoc reclaim`. The suggestions are the largest ones, up to
// maxSuggestions.
func BuildContext(src Source) string {
	doc := ctxDoc{
		ScanAge: src.ScanAge,
		Note:    "Sizes are decimal. 'unknown' means macdoc could not measure it, not zero. Only the listed IDs exist.",
	}
	if d := src.Disk; d.ContainerTotalBytes > 0 {
		doc.Disk = map[string]string{
			"total": engine.DecimalBytes(d.ContainerTotalBytes),
			"free":  engine.DecimalBytes(d.ContainerFreeBytes),
		}
		if p := d.PurgeableBytes; p.Source != model.SourceUnknown && p.Value > 0 {
			doc.Disk["purgeable"] = engine.DecimalBytes(p.Value)
		}
	}

	doc.Lookups = src.Lookups
	ops := slices.Clone(src.Opportunities)
	doc.ByRisk, doc.ByCategory = totals(ops)
	doc.Suggestions = largest(ops)
	doc.Earlier = src.History.forContext()
	if src.Space && len(doc.Suggestions) > 0 && doc.Suggestions[0].Size != "unknown" {
		top := doc.Suggestions[0]
		doc.Largest = top.Title + " (" + top.ID + "), " + top.Size
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// totals sums the known bytes per risk tier and per category.
func totals(ops []model.Opportunity) (map[string]string, []ctxCategory) {
	byRisk := map[model.Risk]int64{}
	for _, op := range ops {
		if op.Bytes.Source != model.SourceUnknown {
			byRisk[op.Risk] += op.Bytes.Value
		}
	}
	risks := map[string]string{}
	for _, r := range engine.TierOrder {
		if byRisk[r] > 0 {
			risks[string(r)] = engine.DecimalBytes(byRisk[r])
		}
	}
	var cats []ctxCategory
	for _, c := range engine.Categories(ops) {
		if c.Bytes > 0 {
			cats = append(cats, ctxCategory{Name: clean(c.Category), Size: engine.DecimalBytes(c.Bytes)})
		}
	}
	return risks, cats
}

// largest returns up to maxSuggestions suggestions, the largest known size
// first; unknown sizes come after, so they still show.
func largest(ops []model.Opportunity) []ctxSuggestion {
	slices.SortStableFunc(ops, func(a, b model.Opportunity) int {
		ak, bk := a.Bytes.Source != model.SourceUnknown, b.Bytes.Source != model.SourceUnknown
		switch {
		case ak && !bk:
			return -1
		case bk && !ak:
			return 1
		}
		return int(b.Bytes.Value - a.Bytes.Value)
	})
	out := []ctxSuggestion{}
	for _, op := range ops[:min(len(ops), maxSuggestions)] {
		s := ctxSuggestion{ID: op.ID, Title: clean(op.Title), Risk: string(op.Risk), Restore: string(op.Restore.Kind), Toolchain: clean(op.Toolchain), Size: "unknown"}
		if op.Bytes.Source != model.SourceUnknown {
			s.Size = engine.DecimalBytes(op.Bytes.Value) + " (" + string(op.Bytes.Source) + ")"
		}
		if op.IdleDays >= 0 {
			d := op.IdleDays
			s.IdleDays = &d
		}
		out = append(out, s)
	}
	return out
}

// clean makes disk-sourced text safe to put in front of a model: escapes and
// invisible characters removed, paths replaced, and the length capped.
func clean(s string) string {
	s = strings.Join(strings.Fields(textsafe.Model(s)), " ")
	s = scrubPaths(s)
	if utf8.RuneCountInString(s) > maxTitle {
		s = string([]rune(s)[:maxTitle]) + "…"
	}
	return s
}
