package eval

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sync"

	"github.com/sagnik26/macdoc/internal/platform"
)

// Entry is one thing that happened between macdoc and the helper, in order:
// a command run to completion (sw_vers, the helper's check, a single-shot
// answer), or the lines of a conversation (start, send, recv, wait).
type Entry struct {
	Kind   string   `json:"kind"` // meta, run, start, send, recv or wait
	Name   string   `json:"name,omitempty"`
	Args   []string `json:"args,omitempty"`
	Data   string   `json:"data,omitempty"` // stdin of a run, or the line of a send or recv
	Out    string   `json:"out,omitempty"`  // stdout of a run
	Stderr string   `json:"stderr,omitempty"`
	Code   int      `json:"code,omitempty"`
	Err    string   `json:"err,omitempty"`
}

// Recorder passes everything to the real runner and streamer and writes down
// what went each way. A recording made on the dev Mac replays in CI with no
// model (Player).
type Recorder struct {
	Inner  platform.Runner
	Stream platform.Streamer

	mu      sync.Mutex
	Entries []Entry
}

func (r *Recorder) log(e Entry) {
	r.mu.Lock()
	r.Entries = append(r.Entries, e)
	r.mu.Unlock()
}

// Run implements platform.Runner.
func (r *Recorder) Run(ctx context.Context, cmd platform.Command) (platform.Result, error) {
	res, err := r.Inner.Run(ctx, cmd)
	e := Entry{Kind: "run", Name: cmd.Name, Args: cmd.Args, Data: string(cmd.Stdin), Out: string(res.Stdout), Stderr: string(res.Stderr), Code: res.ExitCode}
	if err != nil {
		e.Err = err.Error()
	}
	r.log(e)
	return res, err
}

// Start implements platform.Streamer.
func (r *Recorder) Start(ctx context.Context, cmd platform.Command) (platform.Process, error) {
	p, err := r.Stream.Start(ctx, cmd)
	e := Entry{Kind: "start", Name: cmd.Name, Args: cmd.Args}
	if err != nil {
		e.Err = err.Error()
	}
	r.log(e)
	if err != nil {
		return nil, err
	}
	return &recordedProc{inner: p, rec: r}, nil
}

type recordedProc struct {
	inner  platform.Process
	rec    *Recorder
	waited bool
	result platform.Result
	werr   error
}

func (p *recordedProc) Send(line []byte) error {
	p.rec.log(Entry{Kind: "send", Data: string(line)})
	return p.inner.Send(line)
}

func (p *recordedProc) Recv() ([]byte, error) {
	line, err := p.inner.Recv()
	switch {
	case errors.Is(err, io.EOF):
		p.rec.log(Entry{Kind: "recv", Err: "EOF"})
	case err != nil:
		p.rec.log(Entry{Kind: "recv", Err: err.Error()})
	default:
		p.rec.log(Entry{Kind: "recv", Data: string(line)})
	}
	return line, err
}

func (p *recordedProc) Wait() (platform.Result, error) {
	if !p.waited {
		p.result, p.werr = p.inner.Wait()
		p.waited = true
		e := Entry{Kind: "wait", Stderr: string(p.result.Stderr), Code: p.result.ExitCode}
		if p.werr != nil {
			e.Err = p.werr.Error()
		}
		p.rec.log(e)
	}
	return p.result, p.werr
}

func (p *recordedProc) Kill() { p.inner.Kill() }

// WriteRecord writes entries as one JSON document per line.
func WriteRecord(path string, entries []Entry) error {
	f, err := os.Create(path) //nolint:gosec // G304: a recording file the developer named
	if err != nil {
		return err
	}
	enc := json.NewEncoder(f)
	for _, e := range entries {
		if err := enc.Encode(e); err != nil {
			_ = f.Close()
			return err
		}
	}
	return f.Close()
}

// ReadRecord reads a recording.
func ReadRecord(path string) ([]Entry, error) {
	f, err := os.Open(path) //nolint:gosec // G304: a recording file the developer named
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var out []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 8<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out = append(out, e)
	}
	return out, sc.Err()
}

// Player plays a recording back as the helper: a Runner and a Streamer that
// hand out what the real helper said, in order. Anything macdoc sends that
// differs from the recording is noted in Mismatches, so a change to the
// context or to the protocol shows up as a failed replay.
type Player struct {
	mu         sync.Mutex
	entries    []Entry
	Mismatches []string
}

// NewPlayer returns a Player for a recording. The meta entry is skipped.
func NewPlayer(entries []Entry) *Player {
	return &Player{entries: slices.DeleteFunc(slices.Clone(entries), func(e Entry) bool { return e.Kind == "meta" })}
}

// next takes the next entry, which must be of kind.
func (p *Player) next(kind string) (Entry, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.entries) == 0 || p.entries[0].Kind != kind {
		got := "nothing"
		if len(p.entries) > 0 {
			got = p.entries[0].Kind
		}
		p.Mismatches = append(p.Mismatches, fmt.Sprintf("macdoc did a %s but the recording has %s next", kind, got))
		return Entry{}, false
	}
	e := p.entries[0]
	p.entries = p.entries[1:]
	return e, true
}

func (p *Player) mismatch(format string, args ...any) {
	p.mu.Lock()
	p.Mismatches = append(p.Mismatches, fmt.Sprintf(format, args...))
	p.mu.Unlock()
}

// Left reports how many recorded entries macdoc never used.
func (p *Player) Left() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.entries)
}

// Run implements platform.Runner.
func (p *Player) Run(_ context.Context, cmd platform.Command) (platform.Result, error) {
	e, ok := p.next("run")
	if !ok {
		return platform.Result{}, errors.New("not in the recording")
	}
	if e.Name != cmd.Name || !slices.Equal(e.Args, cmd.Args) || e.Data != string(cmd.Stdin) {
		p.mismatch("run %s %v with %d bytes of input differs from the recording (%s %v, %d bytes)", cmd.Name, cmd.Args, len(cmd.Stdin), e.Name, e.Args, len(e.Data))
	}
	if e.Err != "" {
		return platform.Result{}, errors.New(e.Err)
	}
	return platform.Result{Stdout: []byte(e.Out), Stderr: []byte(e.Stderr), ExitCode: e.Code}, nil
}

// Start implements platform.Streamer.
func (p *Player) Start(_ context.Context, cmd platform.Command) (platform.Process, error) {
	e, ok := p.next("start")
	if !ok {
		return nil, errors.New("not in the recording")
	}
	if e.Name != cmd.Name || !slices.Equal(e.Args, cmd.Args) {
		p.mismatch("start %s %v differs from the recording (%s %v)", cmd.Name, cmd.Args, e.Name, e.Args)
	}
	if e.Err != "" {
		return nil, errors.New(e.Err)
	}
	return &playedProc{p: p}, nil
}

type playedProc struct{ p *Player }

func (q *playedProc) Send(line []byte) error {
	e, ok := q.p.next("send")
	if ok && e.Data != string(line) {
		q.p.mismatch("macdoc sent %q but the recording has %q", trim(string(line)), trim(e.Data))
	}
	return nil
}

func (q *playedProc) Recv() ([]byte, error) {
	e, ok := q.p.next("recv")
	switch {
	case !ok || e.Err == "EOF":
		return nil, io.EOF
	case e.Err != "":
		return nil, errors.New(e.Err)
	}
	return []byte(e.Data), nil
}

func (q *playedProc) Wait() (platform.Result, error) {
	q.p.mu.Lock()
	if len(q.p.entries) == 0 || q.p.entries[0].Kind != "wait" {
		q.p.mu.Unlock()
		return platform.Result{}, nil
	}
	q.p.mu.Unlock()
	e, _ := q.p.next("wait")
	var err error
	if e.Err != "" {
		err = errors.New(e.Err)
	}
	return platform.Result{Stderr: []byte(e.Stderr), ExitCode: e.Code}, err
}

func (q *playedProc) Kill() {}

func trim(s string) string {
	if len(s) > 120 {
		return s[:120] + "…"
	}
	return s
}
