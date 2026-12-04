package ask

import "fmt"

// Step is one thing macdoc does while it answers a question, reported as it
// happens so the person can see what is taking the time. A step names what is
// being done, never a path, and reporting it changes nothing.
type Step struct {
	// Key is the same for a step's start and its end, and unique in one answer.
	Key string
	// Label says what macdoc is doing, in a few words.
	Label string
	// Note is set when the step ended: a short result, or why it failed.
	Note string
	// Done is set when the step ended; Failed when it ended without a result.
	Done, Failed bool
	// Transient marks a step that is shown only while it runs and disappears
	// when it ends, such as Dr. Mac's "Scrubbing in" before a small-talk reply.
	Transient bool
}

// StepFunc receives steps as they happen. A nil StepFunc ignores them.
type StepFunc func(Step)

// Start reports that a step began.
func (f StepFunc) Start(key, label string) {
	if f != nil {
		f(Step{Key: key, Label: label})
	}
}

// End reports that a step ended, with a short note; failed says it gave no
// result.
func (f StepFunc) End(key, label, note string, failed bool) {
	if f != nil {
		f(Step{Key: key, Label: label, Note: note, Done: true, Failed: failed})
	}
}

// lookupLabel says what a lookup does, for a step. The ID, when shown, is one
// already checked to be an ID; any other argument is left out.
func lookupLabel(name string, args map[string]any) string {
	switch name {
	case "explain_opportunity":
		if id := normalizeID(strArg(args, "id")); id != "" {
			return "Reading about " + id
		}
		return "Reading about a suggestion"
	case "list_projects":
		return "Looking at your projects"
	case "vitals_memory":
		return "Checking memory use"
	case "growth_history":
		return "Comparing with an older scan"
	}
	return "Looking something up"
}

// runStep runs one lookup as a step.
func runStep(f StepFunc, key string, name string, args map[string]any, run func() (string, error)) (string, error) {
	label := lookupLabel(name, args)
	f.Start(key, label)
	text, err := run()
	if err != nil {
		f.End(key, label, "not available", true)
	} else {
		f.End(key, label, "", false)
	}
	return text, err
}

// lookupKey is the step key of the n-th lookup of an answer.
func lookupKey(prefix string, n int) string { return fmt.Sprintf("%s%d", prefix, n) }
