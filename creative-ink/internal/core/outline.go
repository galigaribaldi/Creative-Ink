package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type OutlineItem struct {
	Level   int    `json:"level"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Starred bool   `json:"starred"`
	File    string `json:"file"`
	Line    int    `json:"line"`
}
type Outline struct {
	Root      string        `json:"root"`
	Items     []OutlineItem `json:"items"`
	Missing   []string      `json:"missing"`
	Truncated bool          `json:"truncated"`
}

func BuildOutline(ctx context.Context, folder, root string) (Outline, error) {
	return buildOutline(ctx, folder, root, 16, 2000, 5000)
}

func buildOutline(ctx context.Context, folder, root string, maxDepth, maxFiles, maxItems int) (Outline, error) {
	r := Outline{Items: []OutlineItem{}, Missing: []string{}}
	if folder == "" || root == "" {
		return r, ctx.Err()
	}
	resolved, err := ResolveInFolder(folder, root)
	if err != nil {
		return r, err
	}
	r.Root = resolved
	visited := map[string]bool{}
	kinds := []string{"part", "chapter", "section", "subsection", "subsubsection", "paragraph", "subparagraph"}
	var visit func(string, int) error
	visit = func(path string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if visited[path] {
			return nil
		}
		if depth > maxDepth || len(visited) >= maxFiles {
			r.Truncated = true
			return nil
		}
		visited[path] = true
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.Size() > MaxEditableBytes {
			r.Truncated = true
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(data) > MaxEditableBytes || !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
			r.Truncated = true
			return nil
		}
		lines := strings.Split(string(data), "\n")
		for n, line := range lines {
			for i := 0; i < len(line); i++ {
				if line[i] == '%' {
					k := i - 1
					for k >= 0 && line[k] == '\\' {
						k--
					}
					if (i-k-1)%2 == 0 {
						line = line[:i]
						break
					}
				}
			}
			lines[n] = line
		}
		s := strings.Join(lines, "\n")
		line := 1
		for i := 0; i < len(s); {
			if err := ctx.Err(); err != nil {
				return err
			}
			if s[i] == '\n' {
				line++
				i++
				continue
			}
			if s[i] != '\\' {
				i++
				continue
			}
			startLine := line
			i++
			start := i
			for i < len(s) && (s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
				i++
			}
			if start == i {
				if i < len(s) {
					i++
				}
				continue
			}
			cmd := s[start:i]
			star := false
			if i < len(s) && s[i] == '*' {
				star = true
				i++
			}
			for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
				if s[i] == '\n' {
					line++
				}
				i++
			}
			if i < len(s) && s[i] == '[' {
				for i < len(s) && s[i] != ']' {
					if s[i] == '\n' {
						line++
					}
					i++
				}
				if i < len(s) {
					i++
				}
				for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
					if s[i] == '\n' {
						line++
					}
					i++
				}
			}
			arg := ""
			if i < len(s) && s[i] == '{' {
				i++
				begin := i
				d := 1
				for i < len(s) && i-begin <= 400 && d > 0 {
					if s[i] == '{' {
						d++
					}
					if s[i] == '}' {
						d--
					}
					if s[i] == '\n' {
						line++
					}
					i++
				}
				if d == 0 {
					arg = s[begin : i-1]
				}
			}
			if path == r.Root && cmd == "end" && strings.TrimSpace(arg) == "document" {
				break
			}
			if cmd == "input" || cmd == "include" || cmd == "subfile" {
				if strings.TrimSpace(arg) == "" || strings.ContainsAny(arg, "\\#") {
					continue
				}
				found := resolveOutlineInclude(folder, r.Root, path, arg)
				if found == "" {
					r.Missing = append(r.Missing, strings.TrimSpace(arg))
				} else if e := visit(found, depth+1); e != nil {
					if ctx.Err() != nil {
						return ctx.Err()
					}
					r.Missing = append(r.Missing, strings.TrimSpace(arg))
				}
				continue
			}
			for level, kind := range kinds {
				if cmd == kind {
					if len(r.Items) >= maxItems {
						r.Truncated = true
						break
					}
					title := strings.Join(strings.Fields(arg), " ")
					runes := []rune(title)
					if len(runes) > 200 {
						title = string(runes[:200])
					}
					r.Items = append(r.Items, OutlineItem{level, kind, title, star, path, startLine})
					break
				}
			}
		}
		return nil
	}
	err = visit(resolved, 0)
	return r, err
}

// resolveOutlineInclude applies the same project boundary and search order to TeX includes.
func resolveOutlineInclude(folder, root, path, arg string) string {
	name := strings.TrimSpace(arg)
	if name == "" || strings.ContainsAny(name, "\\#") {
		return ""
	}
	if filepath.Ext(name) == "" {
		name += ".tex"
	}
	for _, base := range []string{filepath.Dir(root), filepath.Dir(path)} {
		candidate, err := ResolveInFolder(folder, filepath.Join(base, name))
		if err == nil {
			if st, err := os.Stat(candidate); err == nil && st.Mode().IsRegular() {
				return candidate
			}
		}
	}
	return ""
}
