package tests

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/sagnik26/macdoc/internal/platform"
)

// A helper program given by absolute path gets its stdin and is run by the
// same read-only Runner as any other tool.
func TestRunnerPathAndStdin(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "echoer")
	if err := os.WriteFile(prog, []byte("#!/bin/sh\ncat\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	res, err := platform.Exec{}.Run(context.Background(), platform.Command{Name: "echoer", Path: prog, Stdin: []byte("hello")})
	if err != nil || string(res.Stdout) != "hello" {
		t.Fatalf("got %q, %v", res.Stdout, err)
	}
}

func TestResolveFileRefusals(t *testing.T) {
	dir := t.TempDir()
	plain := filepath.Join(dir, "plain")
	writable := filepath.Join(dir, "writable")
	for p, mode := range map[string]os.FileMode{plain: 0o644, writable: 0o757} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, mode); err != nil {
			t.Fatal(err)
		}
	}
	for name, p := range map[string]string{"relative": "bin/tool", "missing": filepath.Join(dir, "none"), "not executable": plain, "writable by others": writable, "directory": dir} {
		if _, err := platform.ResolveFile(p); err == nil {
			t.Errorf("%s: %s was accepted", name, p)
		} else if name == "relative" && !strings.Contains(err.Error(), "absolute") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A helper started with Start is talked to one line at a time and can be
// stopped; it runs under the same checks as Run.
func TestStreamerConversation(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "talker")
	script := "#!/bin/sh\nread a\necho \"got:$a\"\nread b\necho \"got:$b\"\nexit 3\n"
	if err := os.WriteFile(prog, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := platform.Exec{}.Start(context.Background(), platform.Command{Name: "talker", Path: prog})
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range []string{"one", "two"} {
		if err := p.Send([]byte(msg)); err != nil {
			t.Fatal(err)
		}
		line, err := p.Recv()
		if err != nil || string(line) != "got:"+msg {
			t.Fatalf("got %q, %v", line, err)
		}
	}
	if _, err := p.Recv(); err == nil {
		t.Error("expected the end of the output")
	}
	res, err := p.Wait()
	if err != nil || res.ExitCode != 3 {
		t.Errorf("exit = %d, err = %v", res.ExitCode, err)
	}
}

func TestStreamerKillStopsTheProgram(t *testing.T) {
	dir := t.TempDir()
	prog := filepath.Join(dir, "sleeper")
	if err := os.WriteFile(prog, []byte("#!/bin/sh\nread a\nsleep 30\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	p, err := platform.Exec{}.Start(context.Background(), platform.Command{Name: "sleeper", Path: prog})
	if err != nil {
		t.Fatal(err)
	}
	_ = p.Send([]byte("go"))
	p.Kill()
	done := make(chan struct{})
	go func() { _, _ = p.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("Kill didn't stop the program")
	}
	if _, err := (platform.Exec{}).Start(context.Background(), platform.Command{Name: "x", Path: "relative/tool"}); err == nil {
		t.Error("Start accepted a relative path")
	}
}
