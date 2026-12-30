package core

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// AI agents (Claude Code…) keep their memory of a project outside it, under
// a folder named after the project's absolute path. A copy of the project
// lives at another path, so the agent would start without it. The exact
// copy of an import (docs/MAP.md §4.7) also copies that memory to the
// folder of the new path; the partial copy does not.

// AgentMemory is the memory one agent keeps of a folder.
type AgentMemory struct {
	Agent  string `json:"agent"`  // "Claude Code"
	Source string `json:"source"` // the memory folder
	Files  int    `json:"files"`
	Bytes  int64  `json:"bytes"`
}

// agentMemoryLayout says where an agent keeps the memory of a project.
type agentMemoryLayout struct {
	name string
	dir  func(home, project string) string
}

// agentMemoryLayouts: one per supported agent.
var agentMemoryLayouts = []agentMemoryLayout{
	{name: "Claude Code", dir: func(home, project string) string {
		return filepath.Join(home, ".claude", "projects", ClaudeProjectSlug(project), "memory")
	}},
}

// maxAgentMemoryFiles bounds what is counted and copied (a memory folder
// holds a few Markdown notes).
const maxAgentMemoryFiles = 2000

// ClaudeProjectSlug is the folder name Claude Code uses for a project: the
// absolute path with every character that is not an ASCII letter or digit
// replaced by "-" (/Users/ana/Mi_Tesis → -Users-ana-Mi-Tesis).
func ClaudeProjectSlug(path string) string {
	b := []byte(path)
	for i, c := range b {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			b[i] = '-'
		}
	}
	return string(b)
}

// FindAgentMemories lists the agent memories of the folder src (its path as
// given and, if different, its real path). Never fails: what cannot be read
// is left out.
func FindAgentMemories(home, src string) []AgentMemory {
	out := []AgentMemory{}
	if home == "" || src == "" {
		return out
	}
	for _, l := range agentMemoryLayouts {
		if m, ok := findAgentMemory(home, src, l); ok {
			out = append(out, m)
		}
	}
	return out
}

func findAgentMemory(home, src string, l agentMemoryLayout) (AgentMemory, bool) {
	candidates := []string{src}
	if real, err := filepath.EvalSymlinks(src); err == nil && real != src {
		candidates = append(candidates, real)
	}
	for _, c := range candidates {
		dir := l.dir(home, c)
		files, bytes := 0, int64(0)
		err := walkMemory(dir, func(_ string, info fs.FileInfo) error {
			files++
			bytes += info.Size()
			return nil
		})
		if err == nil && files > 0 {
			return AgentMemory{Agent: l.name, Source: dir, Files: files, Bytes: bytes}, true
		}
	}
	return AgentMemory{}, false
}

// walkMemory calls fn for every regular file of dir (never through a
// symlink), up to maxAgentMemoryFiles.
func walkMemory(dir string, fn func(rel string, info fs.FileInfo) error) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s no es una carpeta", dir)
	}
	n := 0
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if n++; n > maxAgentMemoryFiles {
			return fmt.Errorf("más de %d archivos", maxAgentMemoryFiles)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		return fn(rel, info)
	})
}

// CopyAgentMemories copies the agent memories of src to the memory folders
// of dst (the new project). It merges: a file that already exists there is
// kept, never replaced. The copies are private (0700 folders, 0600 files).
// Returns warnings for people; a failure never undoes the import.
func CopyAgentMemories(home, src, dst string) []string {
	warnings := []string{}
	if home == "" {
		return warnings
	}
	for _, l := range agentMemoryLayouts {
		m, ok := findAgentMemory(home, src, l)
		if !ok {
			continue
		}
		target := l.dir(home, dst)
		copied, kept, cites := 0, 0, false
		err := walkMemory(m.Source, func(rel string, _ fs.FileInfo) error {
			to := filepath.Join(target, rel)
			if err := os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
				return err
			}
			data, err := readMemoryFile(filepath.Join(m.Source, rel))
			if err != nil {
				return err
			}
			if strings.Contains(string(data), src) {
				cites = true
			}
			f, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
			if errors.Is(err, fs.ErrExist) {
				kept++
				return nil
			}
			if err != nil {
				return err
			}
			_, werr := f.Write(data)
			if err := f.Close(); werr == nil {
				werr = err
			}
			if werr == nil {
				copied++
			}
			return werr
		})
		switch {
		case err != nil:
			warnings = append(warnings, fmt.Sprintf("No se pudo copiar toda la memoria de %s (%d archivos copiados): %v", l.name, copied, err))
		default:
			text := fmt.Sprintf("Se copió la memoria de %s (%d archivos) a %s.", l.name, copied, target)
			if kept > 0 {
				text += fmt.Sprintf(" %d ya existían y se conservaron.", kept)
			}
			warnings = append(warnings, text)
		}
		if cites {
			warnings = append(warnings, fmt.Sprintf("La memoria de %s menciona la ruta original (%s): revisa esas notas, ahora el proyecto está en %s.", l.name, src, dst))
		}
	}
	return warnings
}

// readMemoryFile reads a memory note (bounded: they are small).
func readMemoryFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, MaxEditableBytes))
}
