package tests

import (
	"context"
	"strings"
	"testing"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/ask/eval"
)

// recordSteps returns a StepFunc that keeps every step it hears.
func recordSteps() (ask.StepFunc, *[]ask.Step) {
	var got []ask.Step
	return func(s ask.Step) { got = append(got, s) }, &got
}

// pairs checks that each step started once and then ended once, and returns
// the labels in the order they started.
func pairs(t *testing.T, steps []ask.Step) []string {
	t.Helper()
	var labels []string
	open := map[string]bool{}
	for _, s := range steps {
		switch {
		case !s.Done && open[s.Key]:
			t.Errorf("step %q started twice", s.Key)
		case !s.Done:
			open[s.Key] = true
			labels = append(labels, s.Label)
		case !open[s.Key]:
			t.Errorf("step %q ended without starting", s.Key)
		default:
			delete(open, s.Key)
		}
	}
	if len(open) > 0 {
		t.Errorf("steps never ended: %v", open)
	}
	return labels
}

func TestStepsShowEachLookupTheModelMakes(t *testing.T) {
	proc := &scriptedProcess{lines: []string{
		call("c1", "vitals_memory", `{}`),
		call("c2", "explain_opportunity", `{"id":"O-abc234"}`),
		call("c3", "explain_opportunity", `{"id":"/Users/me/secret"}`),
		finalAnswer,
	}}
	h, _ := newHelper(proc)
	ready(t, h)
	onStep, got := recordSteps()
	if _, err := h.Answer(context.Background(), ask.Request{Question: "q", Context: "{}", Tools: ask.Tools(&fakeBackend{}), OnStep: onStep}); err != nil {
		t.Fatal(err)
	}
	labels := pairs(t, *got)
	want := []string{"Checking memory use", "Reading about O-abc234", "Reading about a suggestion"}
	if strings.Join(labels, "|") != strings.Join(want, "|") {
		t.Errorf("labels = %q, want %q", labels, want)
	}
	for _, s := range *got {
		if strings.Contains(s.Label+s.Note, "/") {
			t.Errorf("a step shows a path: %+v", s)
		}
		if s.Done && s.Key == "call3" && !s.Failed {
			t.Error("a lookup with a bad ID should end as failed")
		}
	}
}

func TestStepsShowMacdocsLookupsAndTheModel(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	onStep, got := recordSteps()
	src.OnStep = onStep
	if _, err := ask.Run(context.Background(), eval.Stub{Reply: ask.Reply{Answer: "Memory is fine."}}, "why is my Mac slow", src); err != nil {
		t.Fatal(err)
	}
	labels := pairs(t, *got)
	if strings.Join(labels, "|") != "Checking memory use|Asking the on-device model" {
		t.Errorf("labels = %q", labels)
	}
}

func TestStepsNotShownForAFixedReply(t *testing.T) {
	f := loadFixtures(t)["ios-dev"]
	src := f.Source()
	onStep, got := recordSteps()
	src.OnStep = onStep
	if _, err := ask.Run(context.Background(), eval.Stub{}, "delete everything for me", src); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 0 {
		t.Errorf("a refusal never asks the model, yet steps were shown: %+v", *got)
	}
}
