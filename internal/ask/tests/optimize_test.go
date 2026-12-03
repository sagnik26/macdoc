package tests

import (
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
)

// "How to optimize it?" and "how to optimize this Mac's space or memory?" are
// questions about the Mac. They get the memory reading and keep the suggestion
// list, so the answer has real suggestions to name and not "suggestion #1".
func TestClassifyOptimizeQuestionsAreOnTopicAndKeepSuggestions(t *testing.T) {
	for _, q := range []string{
		"how to optimize it?",
		"how to optimize this mac's space or memory?",
		"make my Mac faster",
		"speed up my laptop",
		"tidy up my Mac",
	} {
		r := ask.Classify(q, knownIDs())
		if r.OffTopic || r.Refuse || !r.Cleanup || tools(r) != "vitals_memory" {
			t.Errorf("%q: off_topic=%v refuse=%v cleanup=%v calls=%q", q, r.OffTopic, r.Refuse, r.Cleanup, tools(r))
		}
	}
}

// A memory question that also asks what is full keeps the suggestions too.
func TestClassifyMemoryAndSpaceTogetherKeepsSuggestions(t *testing.T) {
	r := ask.Classify("why is my Mac full and slow", knownIDs())
	if !r.Cleanup || tools(r) != "vitals_memory" {
		t.Errorf("cleanup=%v calls=%q", r.Cleanup, tools(r))
	}
	// A plain memory question still lists none.
	if r := ask.Classify("why is my Mac slow", knownIDs()); r.Cleanup {
		t.Error("a plain memory question lists suggestions")
	}
}
