//go:build !windows

package shell

import (
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// Closing a terminal hangs up its shell, which must end its background jobs
// as when a terminal window closes. bash only forwards the hangup if it gets
// a single SIGHUP (see unixProcess.Kill).
func TestPTYCloseEndsBackgroundJobs(t *testing.T) {
	for _, sh := range []string{"/bin/sh", "/bin/bash", "/bin/zsh"} {
		t.Run(sh, func(t *testing.T) {
			if !isExecutable(sh) {
				t.Skipf("%s is not installed", sh)
			}
			rec := newRecorder()
			m := NewManager(rec.events())
			defer m.CloseAll(3 * time.Second)
			id, err := m.Open(Options{Shell: sh, Args: []string{"-l"}, Dir: t.TempDir(), Env: Environment(nil, "/usr/bin:/bin"), Cols: 80, Rows: 24})
			if err != nil {
				t.Fatal(err)
			}
			if err := m.Write(id, "sleep 300 & echo BG=$!\n"); err != nil {
				t.Fatal(err)
			}
			re := regexp.MustCompile(`BG=(\d+)`)
			var pid int
			waitFor(t, "the background pid", func() bool {
				if x := re.FindStringSubmatch(rec.text(id)); x != nil {
					pid, _ = strconv.Atoi(x[1])
					return true
				}
				return false
			})
			defer syscall.Kill(pid, syscall.SIGKILL)

			if err := m.Close(id); err != nil {
				t.Fatal(err)
			}
			select {
			case <-rec.gotEx:
			case <-time.After(5 * time.Second):
				t.Fatal("no exit event after Close")
			}
			waitFor(t, "the background job to end", func() bool { return syscall.Kill(pid, 0) != nil })
		})
	}
}
