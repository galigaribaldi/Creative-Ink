//go:build !windows

package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"creative-ink/internal/shell"
)

// shellRecorder collects shell:data and shell:exit and acks the output as
// the UI does after drawing it.
type shellRecorder struct {
	mu    sync.Mutex
	out   map[string]*strings.Builder
	exits map[string]int
}

func (r *shellRecorder) text(id string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.out[id] == nil {
		return ""
	}
	return r.out[id].String()
}

func (r *shellRecorder) exit(id string) (int, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	code, ok := r.exits[id]
	return code, ok
}

// newShellApp is an App whose open folder is a temp project, with
// terminal.shell set to sh (a plain shell keeps the tests independent of the
// user's profile) and a recording emitter.
func newShellApp(t *testing.T, program string) (*App, *shellRecorder, string) {
	t.Helper()
	folder := t.TempDir()
	doc := filepath.Join(folder, "main.tex")
	if err := os.WriteFile(doc, []byte("\\documentclass{article}"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := newApp(folder, doc, okCompile)
	a.settingsPath = filepath.Join(t.TempDir(), "settings.json")
	rec := &shellRecorder{out: map[string]*strings.Builder{}, exits: map[string]int{}}
	a.emit = func(name string, data ...any) {
		switch ev := data[0].(type) {
		case ShellDataEvent:
			rec.mu.Lock()
			if rec.out[ev.ID] == nil {
				rec.out[ev.ID] = &strings.Builder{}
			}
			rec.out[ev.ID].WriteString(ev.Data)
			rec.mu.Unlock()
			if name != EventShellData {
				t.Errorf("ShellDataEvent sent as %q", name)
			}
			a.AckShell(ev.ID, ev.Size)
		case ShellExitEvent:
			rec.mu.Lock()
			rec.exits[ev.ID] = ev.Code
			rec.mu.Unlock()
		}
	}
	if program != "" {
		if _, err := a.SetConfig("terminal.shell", program, "user"); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		a.shells.CloseAll(3 * time.Second)
		a.compiles.Close(time.Second)
	})
	return a, rec, folder
}

func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func TestShellSessionStartsInTheOpenFolder(t *testing.T) {
	a, rec, folder := newShellApp(t, "/bin/sh")
	id, err := a.OpenShellSession(100, 30)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.WriteShell(id, "pwd -P; echo \"prog=$TERM_PROGRAM\"; stty size\n"); err != nil {
		t.Fatal(err)
	}
	real, _ := filepath.EvalSymlinks(folder)
	waitUntil(t, "pwd, TERM_PROGRAM and the size", func() bool {
		out := rec.text(id)
		return strings.Contains(out, real) && strings.Contains(out, "prog=Creative-ink") && strings.Contains(out, "30 100")
	})

	if err := a.ResizeShell(id, 132, 40); err != nil {
		t.Fatal(err)
	}
	if err := a.WriteShell(id, "stty size\n"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the new size", func() bool { return strings.Contains(rec.text(id), "40 132") })

	if err := a.CloseShellSession(id); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "shell:exit", func() bool { _, ok := rec.exit(id); return ok })
	if err := a.CloseShellSession(id); err != nil {
		t.Fatalf("closing an ended session must not fail: %v", err)
	}
	if err := a.WriteShell(id, "x"); !errors.Is(err, shell.ErrNoSession) {
		t.Fatalf("write after exit: %v", err)
	}
}

func TestShellSessionWithoutFolderStartsInHome(t *testing.T) {
	a, rec, _ := newShellApp(t, "/bin/sh")
	a.mu.Lock()
	a.folder, a.docPath = "", ""
	a.mu.Unlock()
	home, _ := os.UserHomeDir()
	real, _ := filepath.EvalSymlinks(home)
	id, err := a.OpenShellSession(80, 24)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.WriteShell(id, "pwd -P\n"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the home folder", func() bool { return strings.Contains(rec.text(id), real) })
}

func TestShellSessionReportsTheExitCode(t *testing.T) {
	a, rec, _ := newShellApp(t, "/bin/sh")
	id, err := a.OpenShellSession(80, 24)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.WriteShell(id, "exit 5\n"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "shell:exit", func() bool { _, ok := rec.exit(id); return ok })
	if code, _ := rec.exit(id); code != 5 {
		t.Fatalf("exit code %d, want 5", code)
	}
}

// A wrong terminal.shell is reported; it never falls back to another shell.
func TestShellSessionRejectsAMissingShell(t *testing.T) {
	a, _, _ := newShellApp(t, filepath.Join(t.TempDir(), "no-such-shell"))
	if _, err := a.OpenShellSession(80, 24); !errors.Is(err, shell.ErrNoShell) {
		t.Fatalf("missing shell: %v, want ErrNoShell", err)
	}
	notExec := filepath.Join(t.TempDir(), "script")
	if err := os.WriteFile(notExec, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := a.SetConfig("terminal.shell", notExec, "user"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.OpenShellSession(80, 24); !errors.Is(err, shell.ErrNoShell) {
		t.Fatalf("non-executable shell: %v, want ErrNoShell", err)
	}
	if a.shells.Count() != 0 {
		t.Fatal("a session was started")
	}
}

// A project can never choose the shell (a cloned repository would run any
// program the moment the user opens a terminal).
func TestTerminalShellCannotBeSetByAProject(t *testing.T) {
	a, _, _ := newShellApp(t, "")
	if _, err := a.SetConfig("terminal.shell", "/bin/sh", "project"); err == nil {
		t.Fatal("terminal.shell was written to the project layer")
	}
}

func TestShutdownClosesEveryShell(t *testing.T) {
	a, rec, _ := newShellApp(t, "/bin/sh")
	ids := make([]string, 3)
	for i := range ids {
		id, err := a.OpenShellSession(80, 24)
		if err != nil {
			t.Fatal(err)
		}
		ids[i] = id
	}
	a.shutdown(context.Background())
	for _, id := range ids {
		if _, ok := rec.exit(id); !ok {
			t.Fatalf("%s still running after shutdown", id)
		}
	}
	if _, err := a.OpenShellSession(80, 24); !errors.Is(err, shell.ErrClosed) {
		t.Fatalf("open after shutdown: %v, want ErrClosed", err)
	}
}
