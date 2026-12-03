// Package platform wraps access to macOS commands and APIs.
//
// All external commands used for *reading* system state go through Runner so
// they can be faked in tests. Commands that change anything are run only by
// internal/executor, never through this package.
package platform

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
	"time"
)

// DefaultTimeout bounds every external command unless overridden.
const DefaultTimeout = 10 * time.Second

// Command is a fixed argv invocation. There is no shell.
type Command struct {
	Name    string
	Args    []string
	Timeout time.Duration // zero means DefaultTimeout
	// Stdin is written to the command's standard input (nil: none).
	Stdin []byte
	// Path, when set, is the absolute path of a macdoc helper program to run
	// instead of looking Name up on PATH. It gets the same ownership and
	// permission checks as a tool found on PATH (ResolveFile). Name is then
	// only a label: it keys the timeout variable and the fake runner.
	Path string
}

// Result is the captured outcome of a command.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner runs read-only external commands.
type Runner interface {
	Run(ctx context.Context, cmd Command) (Result, error)
}

// ExecRunner runs commands with os/exec.
type Exec struct{}

// Run executes cmd and returns its output. A non-zero exit is reported in
// Result.ExitCode, not as an error; errors mean the command could not run or
// timed out.
func (Exec) Run(ctx context.Context, cmd Command) (Result, error) {
	timeout := TimeoutFor(cmd.Name, cmd.Timeout, envLookup)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tool, err := resolve(cmd)
	if err != nil {
		return Result{}, err
	}
	c := exec.CommandContext(ctx, tool, cmd.Args...) //nolint:gosec // G204: read-only Runner; fixed argv from recipes, no shell (forbidcheck enforces); the path was checked by ResolveTool or ResolveFile.
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	if cmd.Stdin != nil {
		c.Stdin = bytes.NewReader(cmd.Stdin)
	}
	err = c.Run()
	res := Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

// resolve returns the program to execute for cmd, after the ownership and
// permission checks of ResolveTool or ResolveFile.
func resolve(cmd Command) (string, error) {
	if cmd.Path != "" {
		return ResolveFile(cmd.Path)
	}
	return ResolveTool(cmd.Name)
}

// Process is a running helper program that is talked to one line at a time.
type Process interface {
	// Send writes one line (a newline is added) to the program's stdin.
	Send(line []byte) error
	// Recv reads the next line from its stdout, without the newline. It returns
	// io.EOF when the program has closed its output.
	Recv() ([]byte, error)
	// Wait closes stdin, waits for the program to exit and returns its exit
	// code and stderr.
	Wait() (Result, error)
	// Kill stops the program.
	Kill()
}

// Streamer starts helper programs that are talked to over several messages.
// It is separate from Runner, which only runs a command to completion; a
// fake Runner therefore has no Streamer and callers fall back.
type Streamer interface {
	Start(ctx context.Context, cmd Command) (Process, error)
}

// maxLine is the longest line Recv accepts.
const maxLine = 4 << 20

type liveProcess struct {
	cmd    *exec.Cmd
	cancel context.CancelFunc
	ctx    context.Context
	in     io.WriteCloser
	out    *bufio.Reader
	stderr *bytes.Buffer
}

// Start runs cmd with the same checks and fixed argv as Run (no shell) and
// returns it for line-by-line talk. cmd.Timeout bounds the whole conversation.
func (Exec) Start(ctx context.Context, cmd Command) (Process, error) {
	timeout := TimeoutFor(cmd.Name, cmd.Timeout, envLookup)
	ctx, cancel := context.WithTimeout(ctx, timeout)
	tool, err := resolve(cmd)
	if err != nil {
		cancel()
		return nil, err
	}
	c := exec.CommandContext(ctx, tool, cmd.Args...) //nolint:gosec // G204: read-only helper; fixed argv, no shell (forbidcheck enforces); the path was checked by ResolveTool or ResolveFile.
	p := &liveProcess{cmd: c, cancel: cancel, ctx: ctx, stderr: &bytes.Buffer{}}
	c.Stderr = p.stderr
	if p.in, err = c.StdinPipe(); err != nil {
		cancel()
		return nil, err
	}
	stdout, err := c.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	p.out = bufio.NewReaderSize(stdout, 64<<10)
	if err := c.Start(); err != nil {
		cancel()
		return nil, err
	}
	return p, nil
}

func (p *liveProcess) Send(line []byte) error {
	_, err := p.in.Write(append(bytes.Clone(line), '\n'))
	return err
}

func (p *liveProcess) Recv() ([]byte, error) {
	var line []byte
	for {
		chunk, err := p.out.ReadSlice('\n')
		line = append(line, chunk...)
		switch {
		case err == nil:
			return bytes.TrimRight(line, "\r\n"), nil
		case errors.Is(err, bufio.ErrBufferFull):
			if len(line) > maxLine {
				return nil, errors.New("a line from the helper was too long")
			}
		case errors.Is(err, io.EOF) && len(line) > 0:
			return bytes.TrimRight(line, "\r\n"), nil
		default:
			if p.ctx.Err() != nil {
				return nil, p.ctx.Err()
			}
			return nil, err
		}
	}
}

func (p *liveProcess) Wait() (Result, error) {
	defer p.cancel()
	_ = p.in.Close()
	err := p.cmd.Wait()
	res := Result{Stderr: p.stderr.Bytes()}
	if p.ctx.Err() != nil {
		return res, p.ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		res.ExitCode = exitErr.ExitCode()
		return res, nil
	}
	return res, err
}

func (p *liveProcess) Kill() { p.cancel() }
