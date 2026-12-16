//go:build !windows

package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// TestManualShellSession types commands in a real terminal session with the
// user's own shell ($SHELL -l, or terminal.shell) and prints what the
// terminal showed. It is a manual check of the "Terminal" tab without the UI:
//
//	CREATIVE_INK_PTY_MANUAL=1 \
//	CREATIVE_INK_PTY_DIR="$HOME/Documents/My-Creative-Ink-Repository/<Proyecto>" \
//	CREATIVE_INK_PTY_SCRIPT=$'git status --short\nls' \
//	CREATIVE_INK_PTY_TIMEOUT=10m \
//	go test -run TestManualShellSession -v -count=1 .
//
// Each line of CREATIVE_INK_PTY_SCRIPT is typed followed by Enter, in the
// project folder (as OpenShellSession does with the open folder).
func TestManualShellSession(t *testing.T) {
	if os.Getenv("CREATIVE_INK_PTY_MANUAL") != "1" {
		t.Skip("manual: CREATIVE_INK_PTY_MANUAL=1 (see the comment)")
	}
	dir := os.Getenv("CREATIVE_INK_PTY_DIR")
	if dir == "" || !dirExists(dir) {
		t.Fatalf("CREATIVE_INK_PTY_DIR=%q is not a folder", dir)
	}
	timeout := 2 * time.Minute
	if v := os.Getenv("CREATIVE_INK_PTY_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			t.Fatalf("CREATIVE_INK_PTY_TIMEOUT: %v", err)
		}
		timeout = d
	}

	a, rec, _ := newShellApp(t, "") // "" = the user's shell, as in the app
	a.mu.Lock()
	a.folder, a.docPath = dir, ""
	a.mu.Unlock()

	id, err := a.OpenShellSession(120, 40)
	if err != nil {
		t.Fatal(err)
	}
	// One command at a time, as a person types: each line waits for the
	// previous one to finish (a pager or a prompt would otherwise receive the
	// next lines as keystrokes). The typed marker echoes "$((40+n))"
	// literally; only the shell's output has the sum, so the echo never matches.
	deadline := time.Now().Add(timeout)
	n := 0
	for _, line := range strings.Split(os.Getenv("CREATIVE_INK_PTY_SCRIPT"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n++
		marker := fmt.Sprintf("echo \"__FIN%d__:$?:$((40+%d))\"", n, n)
		if err := a.WriteShell(id, line+"\r"+marker+"\r"); err != nil {
			t.Fatal(err)
		}
		done := regexp.MustCompile(fmt.Sprintf(`__FIN%d__:(\d+):%d`, n, 40+n))
		for !done.MatchString(rec.text(id)) {
			if time.Now().After(deadline) {
				t.Logf("transcript so far:\n%s", plain(rec.text(id)))
				t.Fatalf("command %d (%q) not finished after %v", n, line, timeout)
			}
			time.Sleep(50 * time.Millisecond)
		}
		code, _ := strconv.Atoi(done.FindStringSubmatch(rec.text(id))[1])
		t.Logf("[%d] %s → exit %d", n, line, code)
	}
	out := rec.text(id)
	t.Logf("transcript (%d bytes, ANSI sequences removed):\n%s", len(out), plain(out))
}

// ansi matches CSI/OSC escape sequences and lone control characters so the
// transcript is readable in a test log.
var ansi = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(\x07|\x1b\\)|\x1b[()][0-9A-B]|\x1b[=>78]|[\x00-\x08\x0b-\x0c\x0e-\x1f]`)

func plain(s string) string {
	s = ansi.ReplaceAllString(s, "")
	return strings.ReplaceAll(s, "\r\n", "\n")
}
