package core

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
	"unicode/utf8"
)

// FileManager reads and writes documents on disk.
//
// Writes are serialised (one at a time) and atomic: content goes to a
// sibling temp file that is then renamed over the target. An autosave
// interrupted mid-write never leaves a truncated .tex behind.
type FileManager struct {
	mu sync.Mutex
}

// NewFileManager creates a FileManager.
func NewFileManager() *FileManager {
	return &FileManager{}
}

// SaveDocument writes content to path, creating parent directories if needed.
func (m *FileManager) SaveDocument(content string, path string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory %q: %w", dir, err)
	}

	// Keep the file's permissions (a script stays executable, a private
	// file stays private), and flush before the rename: after a power cut
	// the file is either the old one or the new one, never empty.
	mode := fs.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	tmp := path + ".tmp"
	if err := writeSynced(tmp, []byte(content), mode); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("write %q: %w", tmp, err)
	}
	if err := renameRetry(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace %q: %w", path, err)
	}
	return nil
}

// renameRetry is os.Rename, retried briefly on Windows: there, replacing a
// file fails while another process (another window reading settings.json,
// an antivirus, the indexer) has it open for a moment.
func renameRetry(from, to string) error {
	err := os.Rename(from, to)
	for i := 0; err != nil && runtime.GOOS == "windows" && i < 5; i++ {
		time.Sleep(20 * time.Millisecond)
		err = os.Rename(from, to)
	}
	return err
}

func writeSynced(path string, data []byte, mode fs.FileMode) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if err := f.Chmod(mode); err != nil { // O_CREATE applies the umask; a reused .tmp keeps its old mode
		f.Close()
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// MaxEditableBytes is the largest file the editor opens: CodeMirror and the
// IPC bridge carry the whole text, and no LaTeX source is this big.
const MaxEditableBytes = 8 << 20

var (
	// ErrFileTooLarge is returned by LoadText for files over MaxEditableBytes.
	ErrFileTooLarge = errors.New("el archivo es demasiado grande para el editor (más de 8 MB)")
	// ErrNotUTF8 is returned by LoadText for binary or non-UTF-8 files. They
	// are never opened: the bridge would replace the invalid bytes and the
	// next autosave would corrupt the file (e.g. an old Latin-1 .bib).
	ErrNotUTF8 = errors.New("el archivo no es texto UTF-8; conviértelo antes de editarlo (por ejemplo, iconv -f latin1 -t utf-8)")
)

// LoadText reads an existing plain-text file for the editor. Unlike
// LoadDocument, a missing file is an error, and files that are too large,
// binary or not valid UTF-8 are rejected so an autosave can never mangle them.
func (m *FileManager) LoadText(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("el archivo %q no existe", filepath.Base(path))
	}
	if info.Size() > MaxEditableBytes {
		return "", ErrFileTooLarge
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %q: %w", path, err)
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", ErrNotUTF8
	}
	return string(data), nil
}

// LoadDocument returns the content of path, or "" if the file does not exist yet.
func (m *FileManager) LoadDocument(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %q: %w", path, err)
	}
	return string(data), nil
}
