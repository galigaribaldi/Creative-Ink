package core

import (
	"bufio"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Checks of an import that protect the user beyond the document itself
// (docs/MAP.md §4.7, 2026-12-30): secrets that should not travel to the copy,
// files that still point to the original folder, and Git LFS.

// sensitiveNames are files that usually hold secrets (lowercase).
var sensitiveNames = map[string]bool{
	".netrc": true, "_netrc": true, ".npmrc": true, ".pypirc": true, ".git-credentials": true,
	".pgpass": true, "id_rsa": true, "id_ed25519": true, "id_ecdsa": true, "id_dsa": true,
	"credentials.json": true, "secrets.json": true, "secrets.yaml": true, "secrets.yml": true,
	".htpasswd": true,
}

// sensitiveDirs are folders whose every file is a secret (lowercase).
var sensitiveDirs = map[string]bool{".aws": true, ".ssh": true, ".gnupg": true}

// sensitiveExts are extensions of keys and certificate stores. Never ".key":
// Keynote presentations use it.
var sensitiveExts = map[string]bool{
	".pem": true, ".p12": true, ".pfx": true, ".jks": true, ".keystore": true, ".ppk": true,
	".kdbx": true,
}

// IsSensitiveFile reports whether rel (relative to the imported folder)
// looks like a file with secrets: .env files (not .env.example and the
// like), Claude Code's personal settings (.claude/settings.local.json),
// credentials of git, npm, PyPI or PostgreSQL, SSH private keys and key
// stores. Nothing inside .git is checked (it is copied as is).
func IsSensitiveFile(rel string) bool {
	name := strings.ToLower(filepath.Base(rel))
	parent := strings.ToLower(filepath.Base(filepath.Dir(rel)))
	for _, dir := range strings.Split(strings.ToLower(filepath.ToSlash(filepath.Dir(rel))), "/") {
		if sensitiveDirs[dir] {
			return true
		}
	}
	switch {
	case name == "config.json" && parent == ".docker":
		return true
	case sensitiveNames[name], sensitiveExts[filepath.Ext(name)]:
		return true
	case name == ".env":
		return true
	case strings.HasPrefix(name, ".env."):
		switch strings.TrimPrefix(name, ".env.") {
		case "example", "sample", "template", "dist", "defaults":
			return false
		}
		return true
	case name == "settings.local.json":
		return parent == ".claude"
	case strings.HasPrefix(name, "client_secret") && strings.HasSuffix(name, ".json"),
		strings.Contains(name, "service-account") && strings.HasSuffix(name, ".json"):
		return true
	}
	return false
}

// OriginRef is a line of a file that cites the absolute path of the
// imported folder (hooks of .claude/settings.json, a Makefile, a script…):
// in the copy it would still read or run the original's files.
type OriginRef struct {
	File string `json:"file"` // relative with "/"
	Line int    `json:"line"`
}

// Bounds of the origin scan: it reads text files of the exact copy, never
// more than these.
const (
	originScanMaxFiles     = 5000
	originScanMaxBytes     = 64 << 20
	originScanMaxFileBytes = 1 << 20
)

// originNeedles are the ways a file can write the folder src: its path, its
// real path and, under home, "~/…", "$HOME/…" and "${HOME}/…".
func originNeedles(src, home string) []string {
	paths := []string{src}
	if real, err := filepath.EvalSymlinks(src); err == nil && real != src {
		paths = append(paths, real)
	}
	var out []string
	for _, p := range paths {
		out = append(out, p)
		if filepath.Separator == '\\' {
			out = append(out, filepath.ToSlash(p))
		}
		if home != "" && isInside(home, p) && p != home {
			rel, _ := filepath.Rel(home, p)
			rel = filepath.ToSlash(rel)
			out = append(out, "~/"+rel, "$HOME/"+rel, "${HOME}/"+rel)
		}
	}
	return out
}

// originScanner collects the origin references of the files it is given.
type originScanner struct {
	src     string
	needles [][]byte
	files   int
	bytes   int64
	refs    []OriginRef
	count   int
}

func newOriginScanner(src, home string) *originScanner {
	s := &originScanner{src: src, refs: []OriginRef{}}
	for _, n := range originNeedles(src, home) {
		s.needles = append(s.needles, []byte(n))
	}
	return s
}

// scan reads one file (rel, of size bytes) if it is small text and records
// every line that cites the folder.
func (s *originScanner) scan(rel string, size int64) {
	if size == 0 || size > originScanMaxFileBytes || s.files >= originScanMaxFiles || s.bytes+size > originScanMaxBytes {
		return
	}
	f, err := os.Open(filepath.Join(s.src, rel))
	if err != nil {
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, originScanMaxFileBytes))
	if err != nil || bytes.IndexByte(data[:min(len(data), 8192)], 0) >= 0 {
		return // binary
	}
	s.files++
	s.bytes += int64(len(data))
	if !s.cites(data) {
		return
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64<<10), originScanMaxFileBytes)
	for line := 1; sc.Scan(); line++ {
		if s.cites(sc.Bytes()) {
			s.count++
			if len(s.refs) < maxListed {
				s.refs = append(s.refs, OriginRef{File: filepath.ToSlash(rel), Line: line})
			}
		}
	}
}

// cites reports whether b contains the folder as a whole path component
// (/a/Tesis matches "/a/Tesis/x" and "/a/Tesis", not "/a/Tesis-2").
func (s *originScanner) cites(b []byte) bool {
	for _, n := range s.needles {
		for rest := b; ; {
			i := bytes.Index(rest, n)
			if i < 0 {
				break
			}
			end := i + len(n)
			if end == len(rest) || !isPathNameByte(rest[end]) {
				return true
			}
			rest = rest[end:]
		}
	}
	return false
}

func isPathNameByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c >= 0x80
}

// usesGitLFS reports whether the .gitattributes at path sends files to Git
// LFS (filter=lfs outside comments).
func usesGitLFS(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(io.LimitReader(f, 1<<20))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "#") && strings.Contains(line, "filter=lfs") {
			return true
		}
	}
	return false
}
