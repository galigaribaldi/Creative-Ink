package shell

import (
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeProcess is a process whose output the test feeds through out.
type fakeProcess struct {
	out      chan []byte
	exit     chan int
	exitOnce sync.Once

	mu      sync.Mutex
	written strings.Builder
	size    [2]uint16
	read    int // bytes handed to the session
	killed  bool
	closed  chan struct{}
	cOnce   sync.Once
}

func newFake() *fakeProcess {
	return &fakeProcess{out: make(chan []byte, 64), exit: make(chan int, 1), closed: make(chan struct{})}
}

func (f *fakeProcess) Read(p []byte) (int, error) {
	select {
	case b, ok := <-f.out:
		if !ok {
			return 0, io.EOF
		}
		n := copy(p, b)
		f.mu.Lock()
		f.read += n
		f.mu.Unlock()
		return n, nil
	case <-f.closed:
		return 0, io.EOF
	}
}

func (f *fakeProcess) Write(p []byte) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.written.Write(p)
	return len(p), nil
}

func (f *fakeProcess) Resize(cols, rows uint16) error {
	f.mu.Lock()
	f.size = [2]uint16{cols, rows}
	f.mu.Unlock()
	return nil
}

func (f *fakeProcess) Wait() int { return <-f.exit }

func (f *fakeProcess) Kill() {
	f.mu.Lock()
	f.killed = true
	f.mu.Unlock()
	f.finish(137)
}

func (f *fakeProcess) finish(code int) {
	f.exitOnce.Do(func() { f.exit <- code })
}

func (f *fakeProcess) Close() { f.cOnce.Do(func() { close(f.closed) }) }

func (f *fakeProcess) bytesRead() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.read
}

// recorder collects the events of a manager.
type recorder struct {
	mu    sync.Mutex
	data  map[string]*strings.Builder
	sizes map[string]int
	exits map[string][]int
	gotEx chan string
}

func newRecorder() *recorder {
	return &recorder{data: map[string]*strings.Builder{}, sizes: map[string]int{}, exits: map[string][]int{}, gotEx: make(chan string, 16)}
}

func (r *recorder) events() Events {
	return Events{
		Data: func(id, data string, size int) {
			r.mu.Lock()
			defer r.mu.Unlock()
			if r.data[id] == nil {
				r.data[id] = &strings.Builder{}
			}
			r.data[id].WriteString(data)
			r.sizes[id] += size
		},
		Exit: func(id string, code int) {
			r.mu.Lock()
			r.exits[id] = append(r.exits[id], code)
			r.mu.Unlock()
			r.gotEx <- id
		},
	}
}

func (r *recorder) text(id string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.data[id] == nil {
		return ""
	}
	return r.data[id].String()
}

func (r *recorder) emitted(id string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sizes[id]
}

func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

func fakeManager(rec *recorder) (*Manager, *[]*fakeProcess) {
	var mu sync.Mutex
	procs := []*fakeProcess{}
	m := newManager(rec.events(), func(Options) (process, error) {
		f := newFake()
		mu.Lock()
		procs = append(procs, f)
		mu.Unlock()
		return f, nil
	})
	return m, &procs
}

var fakeOpts = Options{Shell: "/bin/fake", Cols: 80, Rows: 24}

func TestCompleteUTF8(t *testing.T) {
	e := []byte("é") // 2 bytes
	k := []byte("€") // 3 bytes
	g := []byte("😀") // 4 bytes
	cases := []struct {
		in   []byte
		want int
	}{
		{nil, 0},
		{[]byte("abc"), 3},
		{e, 2},
		{e[:1], 0},
		{append([]byte("ab"), e[:1]...), 2},
		{append([]byte("a"), k[:2]...), 1},
		{append([]byte("a"), k...), 4},
		{append([]byte("a"), g[:3]...), 1},
		{g, 4},
		{[]byte{0x80, 0x80, 0x80, 0x80}, 4}, // stray continuation bytes are not held
	}
	for _, c := range cases {
		if got := completeUTF8(c.in); got != c.want {
			t.Errorf("completeUTF8(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestSplitCharacterArrivesWhole(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, err := m.Open(fakeOpts)
	if err != nil {
		t.Fatal(err)
	}
	f := (*procs)[0]
	e := []byte("é")
	f.out <- append([]byte("caf"), e[0])
	time.Sleep(3 * batchDelay) // the first half is flushed alone…
	if got := rec.text(id); got != "caf" {
		t.Fatalf("before the second byte: %q, want %q", got, "caf")
	}
	f.out <- []byte{e[1], '\n'}
	waitFor(t, "the whole character", func() bool { return rec.text(id) == "café\n" })
	m.CloseAll(time.Second)
}

func TestInvalidUTF8IsReplaced(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, _ := m.Open(fakeOpts)
	(*procs)[0].out <- []byte{'a', 0xE9, 'b'} // Latin-1 "é"
	waitFor(t, "output", func() bool { return rec.text(id) == "a�b" })
	if got := rec.emitted(id); got != 3 {
		t.Fatalf("size = %d, want the 3 bytes read", got)
	}
	m.CloseAll(time.Second)
}

func TestFlowControlStopsReadingUntilAck(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, _ := m.Open(fakeOpts)
	f := (*procs)[0]

	chunk := []byte(strings.Repeat("x", readBuffer))
	stop := make(chan struct{})
	go func() {
		for {
			select {
			case f.out <- chunk:
			case <-stop:
				return
			}
		}
	}()
	defer close(stop)

	waitFor(t, "the high watermark", func() bool { return rec.emitted(id) >= highWater })
	time.Sleep(100 * time.Millisecond)
	stalled := f.bytesRead()
	time.Sleep(100 * time.Millisecond)
	if got := f.bytesRead(); got != stalled {
		t.Fatalf("kept reading without acks: %d → %d bytes", stalled, got)
	}
	if stalled > highWater+2*readBuffer {
		t.Fatalf("read %d bytes before stopping, want about %d", stalled, highWater)
	}

	m.Ack(id, rec.emitted(id))
	waitFor(t, "reading again after the ack", func() bool { return f.bytesRead() > stalled })
	m.CloseAll(time.Second)
}

func TestWriteResizeAndLimits(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, _ := m.Open(fakeOpts)
	f := (*procs)[0]

	if err := m.Write(id, "ls -la\r"); err != nil {
		t.Fatal(err)
	}
	if err := m.Write(id, strings.Repeat("a", MaxWrite+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("oversized write: %v, want ErrTooLarge", err)
	}
	if err := m.Resize(id, 0, 9999); err != nil {
		t.Fatal(err)
	}
	f.mu.Lock()
	written, size := f.written.String(), f.size
	f.mu.Unlock()
	if written != "ls -la\r" {
		t.Fatalf("written %q", written)
	}
	if size != [2]uint16{80, maxRows} {
		t.Fatalf("size %v, want clamped to 80×%d", size, maxRows)
	}
	if err := m.Write("t999", "x"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("unknown session: %v", err)
	}
	if _, err := m.Open(Options{}); !errors.Is(err, ErrNoShell) {
		t.Fatalf("no shell: %v", err)
	}
	m.CloseAll(time.Second)
}

func TestMaxSessions(t *testing.T) {
	rec := newRecorder()
	m, _ := fakeManager(rec)
	for i := 0; i < MaxSessions; i++ {
		if _, err := m.Open(fakeOpts); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := m.Open(fakeOpts); !errors.Is(err, ErrTooManySessions) {
		t.Fatalf("session %d: %v, want ErrTooManySessions", MaxSessions+1, err)
	}
	m.CloseAll(time.Second)
	if n := m.Count(); n != 0 {
		t.Fatalf("%d sessions left after CloseAll", n)
	}
	if _, err := m.Open(fakeOpts); !errors.Is(err, ErrClosed) {
		t.Fatalf("open after CloseAll: %v, want ErrClosed", err)
	}
}

func TestExitIsReportedOnceAfterTheLastOutput(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, _ := m.Open(fakeOpts)
	f := (*procs)[0]
	f.out <- []byte("adiós")
	close(f.out)
	f.finish(3)

	select {
	case got := <-rec.gotEx:
		if got != id {
			t.Fatalf("exit for %s, want %s", got, id)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no exit event")
	}
	if got := rec.text(id); got != "adiós" {
		t.Fatalf("output before exit: %q", got)
	}
	rec.mu.Lock()
	codes := rec.exits[id]
	rec.mu.Unlock()
	if len(codes) != 1 || codes[0] != 3 {
		t.Fatalf("exit codes %v, want [3]", codes)
	}
	if err := m.Write(id, "x"); !errors.Is(err, ErrNoSession) {
		t.Fatalf("write after exit: %v", err)
	}
}

func TestCloseKillsTheProcess(t *testing.T) {
	rec := newRecorder()
	m, procs := fakeManager(rec)
	id, _ := m.Open(fakeOpts)
	if err := m.Close(id); err != nil {
		t.Fatal(err)
	}
	<-rec.gotEx
	f := (*procs)[0]
	f.mu.Lock()
	killed := f.killed
	f.mu.Unlock()
	if !killed {
		t.Fatal("Close did not kill the process")
	}
	if err := m.Close(id); !errors.Is(err, ErrNoSession) {
		t.Fatalf("second Close: %v", err)
	}
}

func TestEnvironment(t *testing.T) {
	base := []string{"HOME=/home/ana", "TERM=dumb", "NO_COLOR=1", "PATH=/usr/bin", "LANG=es_MX.UTF-8", "broken"}
	env := Environment(base, "/usr/bin:/Library/TeX/texbin")
	got := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if _, dup := got[k]; dup {
			t.Fatalf("%s appears twice", k)
		}
		got[k] = v
	}
	want := map[string]string{
		"HOME": "/home/ana", "TERM": "xterm-256color", "COLORTERM": "truecolor",
		"TERM_PROGRAM": "Creative-ink", "PATH": "/usr/bin:/Library/TeX/texbin", "LANG": "es_MX.UTF-8",
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	if _, ok := got["NO_COLOR"]; ok {
		t.Error("NO_COLOR must not reach an interactive terminal")
	}
}
