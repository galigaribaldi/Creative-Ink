//go:build windows

package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// conProcess is a shell attached to a Windows pseudo-console (ConPTY,
// Windows 10 1809 or later) and placed in a Job Object, so terminating the
// session also terminates every process the shell started.
type conProcess struct {
	console windows.Handle // HPCON
	process windows.Handle
	job     windows.Handle
	input   *os.File // we write, the console reads
	output  *os.File // the console writes, we read
	done    chan struct{}
	code    int

	mu        sync.Mutex // guards job and process against Kill during release
	closeOnce sync.Once
	killOnce  sync.Once
}

func startProcess(opts Options) (proc process, err error) {
	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		return nil, err
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		windows.CloseHandle(inRead)
		windows.CloseHandle(inWrite)
		return nil, err
	}
	p := &conProcess{
		input:  os.NewFile(uintptr(inWrite), "conpty-in"),
		output: os.NewFile(uintptr(outRead), "conpty-out"),
		done:   make(chan struct{}),
	}
	defer func() {
		if err != nil {
			p.release()
		}
	}()

	size := windows.Coord{X: int16(opts.Cols), Y: int16(opts.Rows)}
	err = windows.CreatePseudoConsole(size, inRead, outWrite, 0, &p.console)
	// The console holds its own duplicates of these ends.
	windows.CloseHandle(inRead)
	windows.CloseHandle(outWrite)
	if err != nil {
		p.console = 0
		return nil, err
	}

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		return nil, err
	}
	defer attrs.Delete()
	// The attribute value is the HPCON itself, not a pointer to it.
	if err = attrs.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&p.console)), unsafe.Sizeof(p.console)); err != nil {
		return nil, err
	}

	si := &windows.StartupInfoEx{ProcThreadAttributeList: attrs.List()}
	si.Cb = uint32(unsafe.Sizeof(*si))
	// No standard handles: without this flag the shell could inherit the app's
	// own handles instead of the pseudo-console.
	si.Flags = windows.STARTF_USESTDHANDLES

	cmdLine, err := windows.UTF16PtrFromString(windows.ComposeCommandLine(append([]string{opts.Shell}, opts.Args...)))
	if err != nil {
		return nil, err
	}
	app, err := windows.UTF16PtrFromString(opts.Shell)
	if err != nil {
		return nil, err
	}
	var dir *uint16
	if opts.Dir != "" {
		if dir, err = windows.UTF16PtrFromString(opts.Dir); err != nil {
			return nil, err
		}
	}
	env, err := environmentBlock(opts.Env)
	if err != nil {
		return nil, err
	}

	if p.job, err = windows.CreateJobObject(nil, nil); err != nil {
		return nil, err
	}
	limits := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err = windows.SetInformationJobObject(p.job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		return nil, err
	}

	var pi windows.ProcessInformation
	flags := uint32(windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_UNICODE_ENVIRONMENT | windows.CREATE_SUSPENDED)
	if err = windows.CreateProcess(app, cmdLine, nil, nil, false, flags, env, dir, &si.StartupInfo, &pi); err != nil {
		return nil, err
	}
	p.process = pi.Process
	// In the job before its first instruction, so no child escapes it.
	if err = windows.AssignProcessToJobObject(p.job, pi.Process); err != nil {
		windows.TerminateProcess(pi.Process, 1)
		windows.CloseHandle(pi.Thread)
		return nil, err
	}
	if _, err = windows.ResumeThread(pi.Thread); err != nil {
		windows.TerminateProcess(pi.Process, 1)
		windows.CloseHandle(pi.Thread)
		return nil, err
	}
	windows.CloseHandle(pi.Thread)

	go func() {
		windows.WaitForSingleObject(p.process, windows.INFINITE)
		var code uint32
		if windows.GetExitCodeProcess(p.process, &code) == nil {
			p.code = int(code)
		}
		close(p.done)
	}()
	return p, nil
}

// environmentBlock is the UTF-16 "KEY=value\0…\0\0" block CreateProcess takes.
func environmentBlock(env []string) (*uint16, error) {
	if len(env) == 0 {
		return nil, nil
	}
	var block []uint16
	for _, kv := range env {
		for _, r := range kv {
			if r == 0 {
				return nil, errors.New("variable de entorno con un carácter nulo")
			}
		}
		block = append(block, utf16.Encode([]rune(kv))...)
		block = append(block, 0)
	}
	block = append(block, 0)
	return &block[0], nil
}

func (p *conProcess) Read(b []byte) (int, error)  { return p.output.Read(b) }
func (p *conProcess) Write(b []byte) (int, error) { return p.input.Write(b) }

func (p *conProcess) Resize(cols, rows uint16) error {
	return windows.ResizePseudoConsole(p.console, windows.Coord{X: int16(cols), Y: int16(rows)})
}

func (p *conProcess) Wait() int {
	<-p.done
	return p.code
}

// Kill terminates the shell and everything in its job.
func (p *conProcess) Kill() {
	p.killOnce.Do(func() {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.job != 0 {
			windows.TerminateJobObject(p.job, 1)
		} else if p.process != 0 {
			windows.TerminateProcess(p.process, 1)
		}
	})
}

// Close releases the pseudo-console. Closing it ends the output pipe, which
// unblocks Read. ClosePseudoConsole can wait for the output to be drained, so
// the session keeps reading while it closes.
func (p *conProcess) Close() {
	p.closeOnce.Do(p.release)
}

func (p *conProcess) release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.console != 0 {
		windows.ClosePseudoConsole(p.console)
		p.console = 0
	}
	if p.input != nil {
		p.input.Close()
	}
	if p.output != nil {
		p.output.Close()
	}
	if p.process != 0 {
		windows.CloseHandle(p.process)
		p.process = 0
	}
	if p.job != 0 {
		// KILL_ON_JOB_CLOSE: whatever is still alive in the job ends here.
		windows.CloseHandle(p.job)
		p.job = 0
	}
}

// DefaultShell returns PowerShell 7 (pwsh) if it is installed, or Windows
// PowerShell from System32, without its banner.
func DefaultShell() (string, []string) {
	if path, err := exec.LookPath("pwsh.exe"); err == nil && filepath.IsAbs(path) {
		return path, []string{"-NoLogo"}
	}
	if sys, err := windows.GetSystemDirectory(); err == nil {
		path := filepath.Join(sys, "WindowsPowerShell", "v1.0", "powershell.exe")
		if _, err := os.Stat(path); err == nil {
			return path, []string{"-NoLogo"}
		}
		return filepath.Join(sys, "cmd.exe"), nil
	}
	return "", nil
}
