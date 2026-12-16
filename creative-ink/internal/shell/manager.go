// Package shell runs interactive shell sessions on a pseudo-terminal (a PTY on
// macOS and Linux, a ConPTY on Windows) for the integrated "Terminal" tab.
//
// It is arbitrary command execution by design: the only input a session ever
// receives is what the user typed into that terminal. Nothing here depends on
// Wails; the App facade injects the callbacks that turn output into events.
package shell

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	// MaxSessions is the number of terminals a window can have open at once.
	MaxSessions = 8
	// MaxWrite bounds one Write call (a large paste arrives as one call).
	MaxWrite = 1 << 20

	maxCols = 1000
	maxRows = 500

	// Output is batched: one event every batchDelay, or sooner once a batch
	// reaches maxChunk bytes. This keeps the IPC bridge from receiving one
	// event per byte when a program prints a lot.
	batchDelay = 16 * time.Millisecond
	maxChunk   = 64 << 10
	readBuffer = 32 << 10

	// Flow control: the reader stops once highWater bytes were emitted and not
	// acknowledged by the UI, and resumes below lowWater. If the UI stops
	// acknowledging (it was reloaded), reading resumes after ackTimeout so the
	// shell never stays blocked forever.
	highWater  = 256 << 10
	lowWater   = 64 << 10
	ackTimeout = 5 * time.Second

	// After the shell exits, wait this long for its remaining output before
	// releasing the terminal (a background job may keep it open).
	drainTimeout = 500 * time.Millisecond
)

var (
	ErrClosed          = errors.New("el gestor de terminales está cerrado")
	ErrTooManySessions = fmt.Errorf("como mucho %d terminales abiertas a la vez", MaxSessions)
	ErrNoSession       = errors.New("esa terminal ya no existe")
	ErrNoShell         = errors.New("no se encontró una shell para la terminal")
	ErrTooLarge        = fmt.Errorf("la entrada supera %d bytes", MaxWrite)
)

// Options describe the process to start in a new session.
type Options struct {
	Shell string   // absolute path of the shell
	Args  []string // arguments after the program name
	Dir   string   // working directory
	Env   []string // full environment ("KEY=value")
	Cols  uint16
	Rows  uint16
}

// Events receive a session's output and its end. They are called from the
// session goroutines, never while a Manager lock is held.
type Events struct {
	// Data carries UTF-8 text (never a split character). size is the number of
	// bytes the UI must acknowledge with Ack once it has written them.
	Data func(id, data string, size int)
	// Exit is called once per session, after its last Data.
	Exit func(id string, code int)
}

// process is a running shell attached to a pseudo-terminal.
type process interface {
	Read(p []byte) (int, error) // terminal output
	Write(p []byte) (int, error)
	Resize(cols, rows uint16) error
	Wait() int // blocks until the shell exits and returns its exit code
	Kill()     // terminates the shell and the processes it started
	Close()    // releases the terminal; unblocks Read
}

type startFunc func(Options) (process, error)

// Manager owns every shell session of one window.
type Manager struct {
	events Events
	start  startFunc

	mu       sync.Mutex
	sessions map[string]*session
	seq      int
	closed   bool
	wg       sync.WaitGroup
}

// NewManager returns a manager that starts real pseudo-terminals.
func NewManager(events Events) *Manager {
	return newManager(events, startProcess)
}

func newManager(events Events, start startFunc) *Manager {
	return &Manager{events: events, start: start, sessions: map[string]*session{}}
}

// Open starts a shell and returns the id of its session.
func (m *Manager) Open(opts Options) (string, error) {
	if opts.Shell == "" {
		return "", ErrNoShell
	}
	opts.Cols, opts.Rows = clampSize(opts.Cols, opts.Rows)

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return "", ErrClosed
	}
	if len(m.sessions) >= MaxSessions {
		return "", ErrTooManySessions
	}
	proc, err := m.start(opts)
	if err != nil {
		return "", fmt.Errorf("no se pudo abrir la terminal (%s): %w", opts.Shell, err)
	}
	m.seq++
	s := &session{id: "t" + strconv.Itoa(m.seq), proc: proc, events: m.events, room: make(chan struct{}, 1)}
	m.sessions[s.id] = s
	m.wg.Add(1)
	go m.run(s)
	return s.id, nil
}

// Write sends what the user typed to the session.
func (m *Manager) Write(id, data string) error {
	if len(data) > MaxWrite {
		return ErrTooLarge
	}
	s := m.get(id)
	if s == nil {
		return ErrNoSession
	}
	if data == "" {
		return nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.proc.Write([]byte(data))
	return err
}

// Resize changes the size of the session's terminal.
func (m *Manager) Resize(id string, cols, rows uint16) error {
	s := m.get(id)
	if s == nil {
		return ErrNoSession
	}
	cols, rows = clampSize(cols, rows)
	return s.proc.Resize(cols, rows)
}

// Ack tells the session that the UI has written size bytes of its output.
func (m *Manager) Ack(id string, size int) {
	if s := m.get(id); s != nil && size > 0 {
		s.ack(size)
	}
}

// Close terminates a session. Its Exit event still arrives.
func (m *Manager) Close(id string) error {
	s := m.get(id)
	if s == nil {
		return ErrNoSession
	}
	s.terminate()
	return nil
}

// CloseAll terminates every session and refuses new ones, waiting at most
// timeout for them to end (used when the app quits).
func (m *Manager) CloseAll(timeout time.Duration) {
	m.mu.Lock()
	m.closed = true
	list := make([]*session, 0, len(m.sessions))
	for _, s := range m.sessions {
		list = append(list, s)
	}
	m.mu.Unlock()

	for _, s := range list {
		s.terminate()
	}
	done := make(chan struct{})
	go func() { m.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(timeout):
	}
}

// Count returns how many sessions are open.
func (m *Manager) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.sessions)
}

func (m *Manager) get(id string) *session {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.sessions[id]
}

// run drives one session from start to its Exit event.
func (m *Manager) run(s *session) {
	defer m.wg.Done()

	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		s.readLoop()
	}()

	code := s.proc.Wait()
	select {
	case <-readDone:
	case <-time.After(drainTimeout):
	}
	s.proc.Close()
	select {
	case <-readDone:
	case <-time.After(drainTimeout):
	}
	s.flush(true)

	m.mu.Lock()
	delete(m.sessions, s.id)
	m.mu.Unlock()
	s.markExited()
	if m.events.Exit != nil {
		m.events.Exit(s.id, code)
	}
}

type session struct {
	id     string
	proc   process
	events Events

	writeMu sync.Mutex

	mu      sync.Mutex
	pending []byte
	timer   *time.Timer
	unacked int
	exited  bool
	killed  bool
	room    chan struct{} // signalled when unacked drops below lowWater

	emitMu sync.Mutex // keeps Data events in order
}

func (s *session) readLoop() {
	buf := make([]byte, readBuffer)
	for {
		s.waitForRoom()
		n, err := s.proc.Read(buf)
		if n > 0 {
			s.push(buf[:n])
		}
		if err != nil {
			return
		}
	}
}

func (s *session) waitForRoom() {
	s.mu.Lock()
	full := s.unacked >= highWater && !s.exited
	s.mu.Unlock()
	if !full {
		return
	}
	select {
	case <-s.room:
	case <-time.After(ackTimeout):
		s.mu.Lock()
		s.unacked = 0
		s.mu.Unlock()
	}
}

func (s *session) push(p []byte) {
	s.mu.Lock()
	s.pending = append(s.pending, p...)
	now := len(s.pending) >= maxChunk
	if !now && s.timer == nil {
		s.timer = time.AfterFunc(batchDelay, func() { s.flush(false) })
	}
	s.mu.Unlock()
	if now {
		s.flush(false)
	}
}

// flush emits the pending output. Unless final, an incomplete UTF-8 sequence
// at the end stays pending until its remaining bytes arrive.
func (s *session) flush(final bool) {
	s.emitMu.Lock()
	defer s.emitMu.Unlock()

	s.mu.Lock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	cut := len(s.pending)
	if !final {
		cut = completeUTF8(s.pending)
	}
	out := string(s.pending[:cut])
	s.pending = append(s.pending[:0], s.pending[cut:]...)
	if s.exited {
		out = ""
	}
	s.unacked += len(out)
	s.mu.Unlock()

	if out != "" && s.events.Data != nil {
		s.events.Data(s.id, toValidUTF8(out), len(out))
	}
}

func (s *session) ack(size int) {
	s.mu.Lock()
	s.unacked -= size
	if s.unacked < 0 {
		s.unacked = 0
	}
	below := s.unacked < lowWater
	s.mu.Unlock()
	if below {
		select {
		case s.room <- struct{}{}:
		default:
		}
	}
}

func (s *session) terminate() {
	s.mu.Lock()
	already := s.killed
	s.killed = true
	s.mu.Unlock()
	if !already {
		s.proc.Kill()
	}
}

// markExited stops any later output (a timer that fires after Exit).
func (s *session) markExited() {
	s.mu.Lock()
	s.exited = true
	s.mu.Unlock()
	select {
	case s.room <- struct{}{}:
	default:
	}
}

// completeUTF8 returns how many leading bytes of p end on a character
// boundary: at most the last 3 bytes are held back, and only when they start a
// multi-byte character that is still incomplete.
func completeUTF8(p []byte) int {
	n := len(p)
	for back := 1; back <= 3 && back <= n; back++ {
		b := p[n-back]
		if b < 0x80 { // ASCII: everything before it is complete
			return n
		}
		if b >= 0xC0 { // start of a multi-byte character
			need := 2
			if b >= 0xF0 {
				need = 4
			} else if b >= 0xE0 {
				need = 3
			}
			if back < need {
				return n - back
			}
			return n
		}
	}
	return n
}

// toValidUTF8 replaces invalid bytes (a program that prints Latin-1) so the
// event payload is always valid JSON text.
func toValidUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}

func clampSize(cols, rows uint16) (uint16, uint16) {
	if cols == 0 {
		cols = 80
	}
	if rows == 0 {
		rows = 24
	}
	if cols > maxCols {
		cols = maxCols
	}
	if rows > maxRows {
		rows = maxRows
	}
	return cols, rows
}
