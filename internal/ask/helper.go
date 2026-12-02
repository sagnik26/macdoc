package ask

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sagnik26/macdoc/internal/platform"
)

// HelperName is the helper's file name. It is built from helper/ask by
// scripts/helper.sh and shipped beside the macdoc binary (ADR 0018).
const HelperName = "macdoc-ask"

// Timeouts for the helper. The model can take a while on the first request.
const (
	checkTimeout  = 15 * time.Second
	answerTimeout = 90 * time.Second
)

// helperUnavailable is the helper's own exit code for "the model can't be
// used" (see helper/ask/main.swift); it is not macdoc's exit code.
const helperUnavailable = 2

// MinMacOS is the first macOS with the Foundation Models framework.
const MinMacOS = 26

// Helper is the Answerer backed by Apple's on-device Foundation Models,
// reached through the macdoc-ask helper over stdin and stdout JSON. It runs
// the helper only through platform.Runner, with a fixed argv and no shell.
type Helper struct {
	Runner platform.Runner
	// Streamer talks to the helper over several messages, which tools need.
	// Nil (a fake Runner has none) means no tools: the single-shot flow.
	Streamer platform.Streamer
	// Path is the helper's absolute path; empty means look HelperName up on
	// PATH.
	Path string

	protocol int // from the helper's check; 0 until Available has run
}

// NewHelper returns a Helper that looks for macdoc-ask next to the running
// macdoc binary, then in ../libexec, then on PATH.
func NewHelper(r platform.Runner) *Helper {
	h := &Helper{Runner: r, Path: Locate(os.Executable)}
	h.Streamer, _ = r.(platform.Streamer)
	return h
}

// Locate returns the absolute path of the helper next to the macdoc binary
// that exe names (symlinks followed), or "" when there is none there.
func Locate(exe func() (string, error)) string {
	self, err := exe()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(self); err == nil {
		self = real
	}
	dir := filepath.Dir(self)
	for _, p := range []string{filepath.Join(dir, HelperName), filepath.Join(dir, "..", "libexec", HelperName)} {
		if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
			return filepath.Clean(p)
		}
	}
	return ""
}

// checkReply is the helper's `check` output.
type checkReply struct {
	Available bool   `json:"available"`
	Reason    string `json:"reason"`
	Protocol  int    `json:"protocol"` // 2 when the helper can run tools; absent in older helpers
}

// answerReply is the helper's `answer` output.
type answerReply struct {
	Answer        string   `json:"answer"`
	SuggestionIDs []string `json:"suggestion_ids"`
}

// answerRequest is what the helper reads on stdin.
type answerRequest struct {
	Question string `json:"question"`
	Context  string `json:"context"`
}

func (h *Helper) command(timeout time.Duration, stdin []byte, arg string) platform.Command {
	return platform.Command{Name: HelperName, Args: []string{arg}, Path: h.Path, Stdin: stdin, Timeout: timeout}
}

// Available checks the macOS version and then asks the helper whether the
// model is ready.
func (h *Helper) Available(ctx context.Context) error {
	if v, ok := h.macOSMajor(ctx); ok && v < MinMacOS {
		return &UnavailableError{Reason: "macdoc ask needs macOS " + strconv.Itoa(MinMacOS) + " or later (Apple Intelligence's on-device model); this Mac has macOS " + strconv.Itoa(v)}
	}
	res, err := h.Runner.Run(ctx, h.command(checkTimeout, nil, "check"))
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return &UnavailableError{Reason: "the " + HelperName + " helper isn't installed next to macdoc. Build it with make helper, or install a macdoc release that includes it"}
		}
		return &UnavailableError{Reason: "the " + HelperName + " helper couldn't be run: " + err.Error()}
	}
	var cr checkReply
	if jerr := json.Unmarshal(res.Stdout, &cr); jerr != nil {
		return &UnavailableError{Reason: "the " + HelperName + " helper couldn't start (it needs macOS " + strconv.Itoa(MinMacOS) + " or later)"}
	}
	if !cr.Available {
		reason := cr.Reason
		if reason == "" {
			reason = "the on-device model is unavailable"
		}
		return &UnavailableError{Reason: reason}
	}
	h.protocol = max(cr.Protocol, 1)
	return nil
}

// macOSMajor reads the major macOS version with sw_vers. ok is false when it
// can't be read; the helper's own check then decides.
func (h *Helper) macOSMajor(ctx context.Context) (int, bool) {
	res, err := h.Runner.Run(ctx, platform.Command{Name: "sw_vers", Args: []string{"-productVersion"}})
	if err != nil || res.ExitCode != 0 {
		return 0, false
	}
	major, _, _ := strings.Cut(strings.TrimSpace(string(res.Stdout)), ".")
	v, err := strconv.Atoi(major)
	return v, err == nil
}

// Answer sends the request to the helper and returns its reply, unvalidated.
func (h *Helper) Answer(ctx context.Context, req Request) (Reply, error) {
	if len(req.Tools) > 0 && h.Streamer != nil && h.protocol >= 2 {
		return h.answerWithTools(ctx, req)
	}
	body, err := json.Marshal(answerRequest{Question: req.Question, Context: req.Context})
	if err != nil {
		return Reply{}, err
	}
	res, err := h.Runner.Run(ctx, h.command(answerTimeout, body, "answer"))
	if err != nil {
		return Reply{}, errors.New("the on-device model didn't answer: " + err.Error())
	}
	if res.ExitCode == helperUnavailable {
		return Reply{}, &UnavailableError{Reason: strings.TrimSpace(string(res.Stderr))}
	}
	if res.ExitCode != 0 {
		return Reply{}, errors.New("the on-device model couldn't answer: " + strings.TrimSpace(string(res.Stderr)))
	}
	var ar answerReply
	if err := json.Unmarshal(res.Stdout, &ar); err != nil {
		return Reply{}, errors.New("the on-device model gave an answer macdoc couldn't read")
	}
	return Reply{Answer: ar.Answer, SuggestionIDs: ar.SuggestionIDs}, nil
}
