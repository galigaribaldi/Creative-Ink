package core

import (
	"context"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

type WordCount struct {
	Root      string `json:"root"`
	Words     int    `json:"words"`
	Files     int    `json:"files"`
	Truncated bool   `json:"truncated"`
}

// CountWords counts prose in the document and its included files.
func CountWords(ctx context.Context, folder, root string) (WordCount, error) {
	var result WordCount
	if err := ctx.Err(); err != nil {
		return result, err
	}
	if folder == "" || root == "" {
		return result, nil
	}
	resolved, err := ResolveInFolder(folder, root)
	if err != nil {
		return result, err
	}
	result.Root = resolved
	visited := map[string]bool{}
	body := false
	mathEnv := ""
	mathEnd := ""
	var visit func(string, int) error
	visit = func(path string, depth int) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if visited[path] {
			return nil
		}
		if depth > 16 || len(visited) >= 2000 {
			result.Truncated = true
			return nil
		}
		visited[path] = true
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.Size() > MaxEditableBytes {
			result.Truncated = true
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(data) > MaxEditableBytes || !utf8.Valid(data) || strings.ContainsRune(string(data), 0) {
			result.Truncated = true
			return nil
		}
		result.Files++
		s := string(data)
		for i := 0; i < len(s); {
			if err := ctx.Err(); err != nil {
				return err
			}
			if s[i] == '%' {
				for i < len(s) && s[i] != '\n' {
					i++
				}
				continue
			}
			if mathEnd != "" {
				if strings.HasPrefix(s[i:], mathEnd) {
					i += len(mathEnd)
					mathEnd = ""
				} else {
					i++
				}
				continue
			}
			if s[i] == '\\' {
				i++
				if i >= len(s) {
					break
				}
				if s[i] == '(' || s[i] == '[' {
					if s[i] == '(' {
						mathEnd = "\\)"
					} else {
						mathEnd = "\\]"
					}
					i++
					continue
				}
				start := i
				for i < len(s) && (s[i] >= 'a' && s[i] <= 'z' || s[i] >= 'A' && s[i] <= 'Z') {
					i++
				}
				if start == i {
					i++
					continue
				}
				cmd := s[start:i]
				if i < len(s) && s[i] == '*' {
					i++
				}
				skip := cmd == "label" || cmd == "ref" || cmd == "eqref" || cmd == "pageref" || strings.HasPrefix(cmd, "cite") || cmd == "input" || cmd == "include" || cmd == "subfile" || cmd == "includegraphics" || cmd == "usepackage" || cmd == "documentclass" || cmd == "begin" || cmd == "end" || strings.HasPrefix(cmd, "bibliography")
				if !skip {
					continue
				}
				for i < len(s) && unicode.IsSpace(rune(s[i])) {
					i++
				}
				for i < len(s) && s[i] == '[' {
					i++
					for i < len(s) && s[i] != ']' {
						i++
					}
					if i < len(s) {
						i++
					}
					for i < len(s) && unicode.IsSpace(rune(s[i])) {
						i++
					}
				}
				arg := ""
				if i < len(s) && s[i] == '{' {
					i++
					start = i
					d := 1
					for i < len(s) && d > 0 {
						if s[i] == '{' {
							d++
						}
						if s[i] == '}' {
							d--
						}
						i++
					}
					if d == 0 {
						arg = s[start : i-1]
					}
				}
				arg = strings.TrimSpace(arg)
				if cmd == "begin" && arg == "document" && path == resolved {
					body = true
					continue
				}
				if cmd == "end" && arg == "document" && path == resolved {
					body = false
					break
				}
				env := strings.TrimSuffix(arg, "*")
				isMath := env == "equation" || env == "align" || env == "gather" || env == "multline" || env == "eqnarray" || env == "math" || env == "displaymath"
				if cmd == "begin" && isMath {
					mathEnv = arg
				}
				if cmd == "end" && arg == mathEnv {
					mathEnv = ""
				}
				if body && mathEnv == "" && (cmd == "input" || cmd == "include" || cmd == "subfile") {
					if child := resolveOutlineInclude(folder, resolved, path, arg); child != "" {
						if err := visit(child, depth+1); err != nil && ctx.Err() != nil {
							return err
						}
					}
				}
				continue
			}
			if s[i] == '$' {
				if strings.HasPrefix(s[i:], "$$") {
					mathEnd = "$$"
					i += 2
				} else {
					mathEnd = "$"
					i++
				}
				continue
			}
			r, n := utf8.DecodeRuneInString(s[i:])
			if body && mathEnv == "" && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				result.Words++
				i += n
				for i < len(s) {
					r, n = utf8.DecodeRuneInString(s[i:])
					if unicode.IsLetter(r) || unicode.IsDigit(r) {
						i += n
						continue
					}
					if (r == '-' || r == '\'') && i+n < len(s) {
						next, _ := utf8.DecodeRuneInString(s[i+n:])
						if unicode.IsLetter(next) || unicode.IsDigit(next) {
							i += n
							continue
						}
					}
					break
				}
				continue
			}
			i += n
		}
		return nil
	}
	err = visit(resolved, 0)
	return result, err
}
