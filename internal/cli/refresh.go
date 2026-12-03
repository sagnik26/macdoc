package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/engine"
	"github.com/sagnik26/macdoc/internal/scanner"
	"github.com/sagnik26/macdoc/internal/store"
	"github.com/sagnik26/macdoc/internal/textsafe"
)

// RefreshScan runs a fresh scan for `macdoc ask` and the dashboard's /ask
// chat. Tests replace it with a fake, so no test scans a real disk.
var RefreshScan = func(ctx context.Context, home string, progress func(scanner.Progress)) error {
	_, err := engine.Scan(ctx, engine.ScanOptions{
		Home: home, Version: version, Workers: 4, Runner: Runner, Root: ScanRoot, Progress: progress,
	})
	return err
}

// AskNow is the clock `macdoc ask` uses to judge how old the stored scan is.
// Tests move it to age a scan without waiting.
var AskNow = time.Now

// scanHooks lets the caller show that macdoc is scanning before it answers.
// The zero value shows nothing.
type scanHooks struct {
	// Started is called before a scan begins: how old the last scan is (empty
	// when there is none) and a function that cancels the scan.
	Started func(age string, cancel context.CancelFunc)
	// Progress reports the scan as it goes.
	Progress func(scanner.Progress)
	// Finished is called when the scan ends, however it ends.
	Finished func()
	// Step hears every other step of the answer as it happens: finding the
	// suggestions, each lookup, the model's turn.
	Step ask.StepFunc
}

// freshness is what the refresh step did.
type freshness struct {
	// Rescanned is set when macdoc scanned again.
	Rescanned bool
	// Warning is set when it tried and could not: the answer uses the older
	// scan, and this says so.
	Warning string
}

// ensureRecentScan scans again when the stored scan is older than
// engine.ScanTTL, or when there is none (docs/decisions/0023). The decision is
// plain Go on the scan's age; the model never triggers it.
//
// When the scan fails or is canceled and an older scan exists, it returns a
// Warning and no error: the answer is given from the old data, never
// silently. With no scan at all, a failure is an error.
func ensureRecentScan(ctx context.Context, home string, now time.Time, h scanHooks) (freshness, error) {
	_, age, err := engine.LastScanAge(home, now)
	had := err == nil
	switch {
	case errors.Is(err, store.ErrNoScan):
	case err != nil:
		return freshness{}, err
	case age <= engine.ScanTTL:
		return freshness{}, nil
	}
	ageText := ""
	if had {
		ageText = engine.FormatAge(age)
	}
	sctx, cancel := context.WithCancel(ctx)
	defer cancel()
	if h.Started != nil {
		h.Started(ageText, cancel)
	}
	serr := RefreshScan(sctx, home, h.Progress)
	if h.Finished != nil {
		h.Finished()
	}
	switch {
	case serr == nil:
		return freshness{Rescanned: true}, nil
	case ctx.Err() != nil:
		return freshness{}, ctx.Err() // the whole question was canceled
	case !had:
		return freshness{}, fmt.Errorf("there is no scan yet, and macdoc couldn't scan: %s", scanFailure(serr))
	}
	return freshness{Warning: fmt.Sprintf("Couldn't refresh the scan (%s), so this answer uses the scan from %s.", scanFailure(serr), ageText)}, nil
}

// scanFailure is why a scan stopped, in a few words and safe to show.
func scanFailure(err error) string {
	if errors.Is(err, context.Canceled) {
		return "canceled"
	}
	s := strings.Join(strings.Fields(textsafe.Terminal(err.Error())), " ")
	if len([]rune(s)) > 120 {
		s = string([]rune(s)[:120]) + "…"
	}
	return s
}
