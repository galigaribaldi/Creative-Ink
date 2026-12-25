package core

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type CompletionLabel struct {
	Name string `json:"name"`
	File string `json:"file"`
	Line int    `json:"line"`
}
type CompletionCitation struct {
	Key   string `json:"key"`
	Type  string `json:"type"`
	Title string `json:"title"`
	File  string `json:"file"`
	Line  int    `json:"line"`
}
type CompletionCommand struct {
	Name string `json:"name"`
	Args int    `json:"args"`
}
type CompletionIndex struct {
	Labels       []CompletionLabel    `json:"labels"`
	Citations    []CompletionCitation `json:"citations"`
	Commands     []CompletionCommand  `json:"commands"`
	Environments []string             `json:"environments"`
	Truncated    bool                 `json:"truncated"`
}

var completionLabelRE = regexp.MustCompile(`\\label\s*\{([^{}]*)\}`)
var completionCommandRE = regexp.MustCompile(`\\(?:newcommand|renewcommand|DeclareMathOperator)\*?\s*(?:\{\\([a-zA-Z@]+)\}|\\([a-zA-Z@]+))\s*(?:\[([0-9]+)\])?`)
var completionEnvRE = regexp.MustCompile(`\\newenvironment\*?\s*\{([^{}]*)\}`)

func bibSpace(c byte) bool  { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }
func bibLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }

// bibEntries scans complete entries without treating their contents as entries.
func bibEntries(ctx context.Context, s string, emit func(string, string, string, int)) error {
	line, linePos := 1, 0
	for i := 0; i < len(s); {
		if err := ctx.Err(); err != nil {
			return err
		}
		if s[i] != '@' {
			i++
			continue
		}
		line += strings.Count(s[linePos:i], "\n")
		linePos = i
		entryLine := line
		i++
		start := i
		for i < len(s) && bibLetter(s[i]) {
			i++
		}
		typ := strings.ToLower(s[start:i])
		for i < len(s) && bibSpace(s[i]) {
			i++
		}
		if typ == "" || i == len(s) || (s[i] != '{' && s[i] != '(') {
			continue
		}
		open := s[i]
		close := byte('}')
		if open == '(' {
			close = ')'
		}
		i++
		bodyStart := i
		depth := 0
		quoted := false
		escaped := false
		for i < len(s) {
			c := s[i]
			if escaped {
				escaped = false
				i++
				continue
			}
			if c == '\\' {
				escaped = true
				i++
				continue
			}
			if c == '"' && depth == 0 {
				quoted = !quoted
				i++
				continue
			}
			if !quoted {
				if c == '{' {
					depth++
				} else if c == '}' && depth > 0 {
					depth--
				} else if c == close && depth == 0 {
					break
				}
			}
			i++
		}
		body := s[bodyStart:i]
		closed := i < len(s)
		if closed {
			i++
		}
		if typ != "comment" && typ != "string" && typ != "preamble" {
			if comma := strings.IndexByte(body, ','); comma >= 0 {
				key := strings.TrimSpace(body[:comma])
				if validCompletionName(key) {
					emit(typ, key, bibTitle(body[comma+1:]), entryLine)
				}
			}
		}
		if !closed {
			break
		}
	}
	return ctx.Err()
}

// bibTitle reads top-level fields and returns a normalized title value.
func bibTitle(s string) string {
	for i := 0; i < len(s); {
		for i < len(s) && (bibSpace(s[i]) || s[i] == ',') {
			i++
		}
		start := i
		for i < len(s) && (bibLetter(s[i]) || s[i] == '-' || s[i] == '_') {
			i++
		}
		if start == i {
			i++
			continue
		}
		name := s[start:i]
		for i < len(s) && bibSpace(s[i]) {
			i++
		}
		if i == len(s) || s[i] != '=' {
			for i < len(s) && s[i] != ',' {
				i++
			}
			continue
		}
		i++
		for i < len(s) && bibSpace(s[i]) {
			i++
		}
		if i == len(s) {
			break
		}
		var value strings.Builder
		if s[i] == '{' || s[i] == '"' {
			opening := s[i]
			i++
			depth := 0
			escaped := false
			for i < len(s) {
				c := s[i]
				i++
				if escaped {
					value.WriteByte(c)
					escaped = false
					continue
				}
				if c == '\\' {
					value.WriteByte(c)
					escaped = true
					continue
				}
				if c == '{' {
					depth++
					continue
				}
				if c == '}' {
					if opening == '{' && depth == 0 {
						break
					}
					if depth > 0 {
						depth--
						continue
					}
				}
				if c == '"' && opening == '"' && depth == 0 {
					break
				}
				value.WriteByte(c)
			}
		} else {
			start = i
			for i < len(s) && s[i] != ',' {
				i++
			}
			value.WriteString(s[start:i])
		}
		if strings.EqualFold(name, "title") {
			title := strings.Join(strings.Fields(value.String()), " ")
			runes := []rune(title)
			if len(runes) > 120 {
				title = string(runes[:120])
			}
			return title
		}
		for i < len(s) && s[i] != ',' {
			i++
		}
	}
	return ""
}

func validCompletionName(s string) bool {
	return len(s) > 0 && len(s) <= 200 && !strings.ContainsAny(s, "{},%") && strings.IndexFunc(s, unicode.IsSpace) < 0
}

// BuildCompletionIndex scans editable project files for completion candidates.
func BuildCompletionIndex(ctx context.Context, root, only string) (CompletionIndex, error) {
	return buildCompletionIndex(ctx, root, only, 20000, 5000)
}

func buildCompletionIndex(ctx context.Context, root, only string, fileLimit, itemLimit int) (CompletionIndex, error) {
	r := CompletionIndex{Labels: []CompletionLabel{}, Citations: []CompletionCitation{}, Commands: []CompletionCommand{}, Environments: []string{}}
	seenLabels, seenCitations, seenCommands, seenEnvs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	files := 0
	visit := func(path string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		files++
		if files > fileLimit {
			r.Truncated = true
			return filepath.SkipAll
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".tex" && ext != ".sty" && ext != ".cls" && ext != ".ltx" && ext != ".dtx" && ext != ".bib" {
			return nil
		}
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > MaxEditableBytes {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil || len(data) > MaxEditableBytes || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(data) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		add := func(seen map[string]bool, name string, count int) bool {
			if seen[name] {
				return false
			}
			seen[name] = true
			if count >= itemLimit {
				r.Truncated = true
				return false
			}
			return true
		}
		if ext == ".bib" {
			return bibEntries(ctx, string(data), func(typ, key, title string, line int) {
				if add(seenCitations, key, len(r.Citations)) {
					r.Citations = append(r.Citations, CompletionCitation{key, typ, title, rel, line})
				}
			})
		}
		lines := strings.Split(string(data), "\n")
		for n, line := range lines {
			if err := ctx.Err(); err != nil {
				return err
			}
			for i := 0; i < len(line); i++ {
				if line[i] == '%' {
					slashes := 0
					for j := i - 1; j >= 0 && line[j] == '\\'; j-- {
						slashes++
					}
					if slashes%2 == 0 {
						line = line[:i]
						break
					}
				}
			}
			for _, m := range completionLabelRE.FindAllStringSubmatch(line, -1) {
				if validCompletionName(m[1]) && add(seenLabels, m[1], len(r.Labels)) {
					r.Labels = append(r.Labels, CompletionLabel{m[1], rel, n + 1})
				}
			}
			for _, m := range completionCommandRE.FindAllStringSubmatch(line, -1) {
				name := m[1]
				if name == "" {
					name = m[2]
				}
				args, _ := strconv.Atoi(m[3])
				if add(seenCommands, name, len(r.Commands)) {
					r.Commands = append(r.Commands, CompletionCommand{name, args})
				}
			}
			for _, m := range completionEnvRE.FindAllStringSubmatch(line, -1) {
				if validCompletionName(m[1]) && add(seenEnvs, m[1], len(r.Environments)) {
					r.Environments = append(r.Environments, m[1])
				}
			}
		}
		return nil
	}
	if err := ctx.Err(); err != nil {
		return r, err
	}
	if root == "" {
		return r, nil
	}
	if only != "" {
		err := visit(only)
		if errors.Is(err, filepath.SkipAll) {
			err = nil
		}
		return r, err
	}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if path == root {
			return ctx.Err()
		}
		if isIgnoredEntry(d.Name(), d.IsDir()) || (d.IsDir() && (d.Name() == "build" || d.Name() == "aux" || strings.HasPrefix(d.Name(), "_minted-"))) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !d.Type().IsRegular() || !IsEditableFile(d.Name()) {
			return ctx.Err()
		}
		return visit(path)
	})
	return r, err
}
