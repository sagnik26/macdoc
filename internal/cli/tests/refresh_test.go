package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/ask"
	"github.com/sagnik26/macdoc/internal/cli"
	"github.com/sagnik26/macdoc/internal/scanner"
	"github.com/sagnik26/macdoc/internal/store"
)

// ageScanBy moves the clock `macdoc ask` uses forward, so the fixture's scan
// (2 hours old) looks older without any waiting.
func ageScanBy(t *testing.T, d time.Duration) {
	t.Helper()
	old := cli.AskNow
	cli.AskNow = func() time.Time { return time.Now().Add(d) }
	t.Cleanup(func() { cli.AskNow = old })
}

// fakeRefresh replaces the scan with one that counts its calls and fails with err.
func fakeRefresh(t *testing.T, err error) *int {
	t.Helper()
	old := cli.RefreshScan
	n := 0
	cli.RefreshScan = func(_ context.Context, _ string, progress func(scanner.Progress)) error {
		n++
		if progress != nil {
			progress(scanner.Progress{Files: 5})
		}
		return err
	}
	t.Cleanup(func() { cli.RefreshScan = old })
	return &n
}

// runSplit runs a command with stdout and stderr apart, so a progress line on
// stderr can't be mistaken for part of --json.
func runSplit(t *testing.T, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	cmd := cli.NewRootCmd()
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func askEnvelope(t *testing.T, out string) ask.Result {
	t.Helper()
	var env struct {
		Data ask.Result `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("stdout is not JSON: %v\n%s", err, out)
	}
	return env.Data
}

func goodAnswerer(t *testing.T) *scriptedAnswerer {
	t.Helper()
	a := &scriptedAnswerer{reply: func(ask.Request) ask.Reply { return ask.Reply{Answer: "Memory is fine."} }}
	useAnswerer(t, a)
	return a
}

// A scan inside the 12-hour limit is used as it is.
func TestAskKeepsAScanThatIsYoungEnough(t *testing.T) {
	cliFixture(t)
	goodAnswerer(t)
	n := fakeRefresh(t, nil)
	ageScanBy(t, 9*time.Hour) // the scan is about 11 hours old
	out, _, err := runSplit(t, "ask", "why is my Mac full", "--json")
	if err != nil || *n != 0 || askEnvelope(t, out).Rescanned {
		t.Fatalf("err %v, scans %d, out:\n%s", err, *n, out)
	}
}

// A scan past 12 hours is redone before the answer, and the progress goes to
// stderr so --json on stdout stays clean.
func TestAskScansFirstWhenTheScanIsOlderThanTwelveHours(t *testing.T) {
	cliFixture(t)
	goodAnswerer(t)
	n := fakeRefresh(t, nil)
	ageScanBy(t, 11*time.Hour) // the scan is about 13 hours old
	out, errOut, err := runSplit(t, "ask", "why is my Mac full", "--json")
	if err != nil || *n != 1 {
		t.Fatalf("err %v, scans %d", err, *n)
	}
	res := askEnvelope(t, out)
	if !res.Rescanned || res.ScanWarning != "" || res.Answer != "Memory is fine." {
		t.Errorf("result = %+v", res)
	}
	if !strings.Contains(errOut, "Your last scan was") || !strings.Contains(errOut, "scanning your Mac first") {
		t.Errorf("stderr = %q", errOut)
	}
	if strings.Contains(out, "scanning") {
		t.Errorf("a progress line reached stdout:\n%s", out)
	}
	human, _, err := runSplit(t, "ask", "why is my Mac full")
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, human, "Scanned again first, because the last scan was over 12 hours old", "Nothing else has been changed")
}

// When the scan fails, the answer comes from the older scan and says so.
func TestAskUsesTheOldScanWithAWarningWhenTheRefreshFails(t *testing.T) {
	cliFixture(t)
	goodAnswerer(t)
	fakeRefresh(t, errors.New("boom"))
	ageScanBy(t, 11*time.Hour)
	out, _, err := runSplit(t, "ask", "why is my Mac full", "--json")
	if err != nil {
		t.Fatal(err)
	}
	res := askEnvelope(t, out)
	if res.Rescanned || !strings.Contains(res.ScanWarning, "Couldn't refresh the scan (boom)") || !strings.Contains(res.ScanWarning, "h ago") || res.Answer == "" {
		t.Errorf("result = %+v", res)
	}
	human, _, err := runSplit(t, "ask", "why is my Mac full")
	if err != nil {
		t.Fatal(err)
	}
	if i, j := strings.Index(human, "Couldn't refresh the scan"), strings.Index(human, "Memory is fine."); i < 0 || j < i {
		t.Errorf("the warning should come before the answer:\n%s", human)
	}
}

// With no scan at all, a failed scan is an error: there is nothing to fall back on.
func TestAskFailsWhenThereIsNoScanAndTheScanFails(t *testing.T) {
	home := cliFixture(t)
	goodAnswerer(t)
	fakeRefresh(t, errors.New("no permission"))
	if err := os.Remove(store.DefaultPath(home)); err != nil {
		t.Fatal(err)
	}
	_, _, err := runSplit(t, "ask", "why is my Mac full")
	if err == nil || !strings.Contains(err.Error(), "there is no scan yet") || !strings.Contains(err.Error(), "no permission") {
		t.Errorf("err = %v", err)
	}
}

// A model that can't answer never costs a scan.
func TestAskDoesNotScanWhenTheModelIsUnavailable(t *testing.T) {
	cliFixture(t)
	useAnswerer(t, &scriptedAnswerer{unavailable: "Apple Intelligence is off"})
	n := fakeRefresh(t, nil)
	ageScanBy(t, 11*time.Hour)
	_, _, err := runSplit(t, "ask", "why is my Mac full")
	var exit *cli.ExitError
	if !errors.As(err, &exit) || exit.Code != ask.ExitUnavailable || *n != 0 {
		t.Errorf("err %v, scans %d", err, *n)
	}
}
