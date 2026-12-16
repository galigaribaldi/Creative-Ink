//go:build !windows

package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/creack/pty"
)

// killGrace is how long the shell gets after SIGHUP before SIGKILL.
const killGrace = time.Second

type unixProcess struct {
	cmd  *exec.Cmd
	tty  *os.File // PTY master
	done chan struct{}
	code int

	closeOnce sync.Once
	killOnce  sync.Once
}

func startProcess(opts Options) (process, error) {
	cmd := exec.Command(opts.Shell, opts.Args...)
	cmd.Dir = opts.Dir
	cmd.Env = opts.Env
	// pty.Start makes the shell a session leader with the PTY as its
	// controlling terminal (Setsid + Setctty): its process group id is its pid.
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: opts.Cols, Rows: opts.Rows})
	if err != nil {
		return nil, err
	}
	p := &unixProcess{cmd: cmd, tty: tty, done: make(chan struct{})}
	go func() {
		_ = cmd.Wait()
		p.code = cmd.ProcessState.ExitCode()
		close(p.done)
	}()
	return p, nil
}

func (p *unixProcess) Read(b []byte) (int, error) {
	n, err := p.tty.Read(b)
	// Linux reports EIO on the master once the last slave descriptor closes.
	if err != nil && errors.Is(err, syscall.EIO) {
		err = os.ErrClosed
	}
	return n, err
}

func (p *unixProcess) Write(b []byte) (int, error) { return p.tty.Write(b) }

func (p *unixProcess) Resize(cols, rows uint16) error {
	return pty.Setsize(p.tty, &pty.Winsize{Cols: cols, Rows: rows})
}

func (p *unixProcess) Wait() int {
	<-p.done
	return p.code
}

// Kill hangs up the terminal like closing a terminal window: one SIGHUP to
// the shell, which forwards it to its jobs (they live in other process
// groups), and SIGKILL to the shell's group if it is still alive after
// killGrace. Only one SIGHUP: bash quits without forwarding it when a second
// one arrives while it is handling the first.
func (p *unixProcess) Kill() {
	p.killOnce.Do(func() {
		pid := p.cmd.Process.Pid
		_ = syscall.Kill(pid, syscall.SIGHUP)
		go func() {
			select {
			case <-p.done:
			case <-time.After(killGrace):
				_ = syscall.Kill(-pid, syscall.SIGKILL)
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}()
	})
}

func (p *unixProcess) Close() {
	p.closeOnce.Do(func() { _ = p.tty.Close() })
}

// DefaultShell returns the user's login shell ($SHELL) or, if it is not an
// executable absolute path, the system default, run as a login shell so the
// user's profile (PATH, aliases) is loaded as in their own terminal.
func DefaultShell() (string, []string) {
	if sh := os.Getenv("SHELL"); filepath.IsAbs(sh) && isExecutable(sh) {
		return sh, []string{"-l"}
	}
	candidates := []string{"/bin/bash", "/bin/sh"}
	if runtime.GOOS == "darwin" {
		candidates = []string{"/bin/zsh", "/bin/bash", "/bin/sh"}
	}
	for _, sh := range candidates {
		if isExecutable(sh) {
			return sh, []string{"-l"}
		}
	}
	return "", nil
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}
