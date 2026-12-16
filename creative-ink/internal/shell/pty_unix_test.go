//go:build !windows

package shell

import (
	"os"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func openSh(t *testing.T) (*Manager, *recorder, string) {
	t.Helper()
	rec := newRecorder()
	m := NewManager(rec.events())
	// A plain sh without the user's profile keeps the test independent of the
	// machine; PS1 is fixed so the prompt is easy to recognise.
	env := Environment(append(os.Environ(), "PS1=$ ", "ENV="), "")
	id, err := m.Open(Options{Shell: "/bin/sh", Dir: t.TempDir(), Env: env, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { m.CloseAll(3 * time.Second) })
	return m, rec, id
}

func TestPTYRunsCommands(t *testing.T) {
	m, rec, id := openSh(t)
	if err := m.Write(id, "echo hola-$((40+2)) && echo $TERM && tty\n"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the command output", func() bool {
		out := rec.text(id)
		return strings.Contains(out, "hola-42") && strings.Contains(out, "xterm-256color") && strings.Contains(out, "/dev/")
	})
}

func TestPTYResize(t *testing.T) {
	m, rec, id := openSh(t)
	if err := m.Resize(id, 123, 45); err != nil {
		t.Fatal(err)
	}
	if err := m.Write(id, "stty size\n"); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the new size", func() bool { return strings.Contains(rec.text(id), "45 123") })
}

func TestPTYExitReportsCode(t *testing.T) {
	m, rec, id := openSh(t)
	if err := m.Write(id, "exit 7\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-rec.gotEx:
	case <-time.After(5 * time.Second):
		t.Fatal("no exit event after `exit 7`")
	}
	rec.mu.Lock()
	codes := rec.exits[id]
	rec.mu.Unlock()
	if len(codes) != 1 || codes[0] != 7 {
		t.Fatalf("exit codes %v, want [7]", codes)
	}
}

// Closing a terminal must not leave the program that was running in it alive.
func TestPTYCloseKillsRunningProgram(t *testing.T) {
	m, rec, id := openSh(t)
	if err := m.Write(id, "sh -c 'echo PID=$$; exec sleep 300'\n"); err != nil {
		t.Fatal(err)
	}
	pidRe := regexp.MustCompile(`PID=(\d+)`)
	var pid int
	waitFor(t, "the sleep pid", func() bool {
		if m := pidRe.FindStringSubmatch(rec.text(id)); m != nil {
			pid, _ = strconv.Atoi(m[1])
			return true
		}
		return false
	})
	if err := m.Close(id); err != nil {
		t.Fatal(err)
	}
	select {
	case <-rec.gotEx:
	case <-time.After(5 * time.Second):
		t.Fatal("no exit event after Close")
	}
	waitFor(t, "sleep to die", func() bool { return syscall.Kill(pid, 0) != nil })
}

func TestDefaultShell(t *testing.T) {
	sh, args := DefaultShell()
	if sh == "" || !strings.HasPrefix(sh, "/") {
		t.Fatalf("DefaultShell() = %q", sh)
	}
	if len(args) != 1 || args[0] != "-l" {
		t.Fatalf("args %v, want a login shell", args)
	}

	t.Setenv("SHELL", "relative/zsh")
	if sh, _ := DefaultShell(); !strings.HasPrefix(sh, "/bin/") {
		t.Fatalf("a relative $SHELL must be ignored, got %q", sh)
	}
}
