package compiler

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"creative-ink/internal/core"
)

// Diagnostic describes a TeX error or warning in the project.
type Diagnostic struct {
	Severity string `json:"severity"`
	Kind     string `json:"kind"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
	Key      string `json:"key,omitempty"`
}

var diagnosticWarning = regexp.MustCompile(`^(?:LaTeX|Package\s+\S+) Warning:\s*(.*)$`)
var diagnosticKey = regexp.MustCompile("(?i)(Reference|Citation|Label) [`']([^']+)' (.*)")
var diagnosticLine = regexp.MustCompile(`(?i)on input line\s+(\d+)`)
var diagnosticSource = regexp.MustCompile(`^l\.(\d+)`)

// ParseDiagnostics parses TeX log output, limiting locations to the open folder.
func ParseDiagnostics(log []byte, workdir, folder string) []Diagnostic {
	physical := strings.Split(strings.ReplaceAll(string(log), "\r\n", "\n"), "\n")
	lines := make([]string, 0, len(physical))
	for i := 0; i < len(physical); i++ {
		line := physical[i]
		// TeX wraps at 79 bytes; a full line that just ends there must not
		// swallow the error that follows it.
		for len(physical[i]) == 79 && i+1 < len(physical) && !strings.HasPrefix(physical[i+1], "! ") {
			i++
			line += physical[i]
		}
		lines = append(lines, strings.ToValidUTF8(line, "�"))
	}
	errors := []Diagnostic{}
	warnings := []Diagnostic{}
	stack := []string{}
	seen := map[string]bool{}
	statCount := 0
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		file := ""
		if len(stack) > 0 {
			file = stack[len(stack)-1]
		}
		if strings.HasPrefix(line, "! ==> Fatal error occurred") {
			continue // TeX's closing summary of the error already reported
		}
		if strings.HasPrefix(line, "! ") {
			d := Diagnostic{Severity: "error", Kind: "error", File: file, Message: cleanDiagnostic(line[2:])}
			for j := i + 1; j < len(lines) && j <= i+errorContextLines && !strings.HasPrefix(lines[j], "! "); j++ {
				if match := diagnosticSource.FindStringSubmatch(lines[j]); len(match) == 2 {
					d.Line, _ = strconv.Atoi(match[1])
					break
				}
			}
			if len(errors) < 500 {
				errors = append(errors, d)
			}
			continue
		}
		if match := diagnosticWarning.FindStringSubmatch(line); len(match) == 2 {
			message := match[1]
			for i+1 < len(lines) {
				next := lines[i+1]
				if strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t") {
					message += " " + strings.TrimSpace(next)
					i++
					continue
				}
				if strings.HasPrefix(next, "(") {
					if end := strings.Index(next, ")"); end > 0 && !strings.ContainsAny(next[1:end], "/\\ ") {
						message += " " + strings.TrimSpace(next[end+1:])
						i++
						continue
					}
				}
				break
			}
			d := Diagnostic{Severity: "warning", Kind: "warning", File: file, Message: cleanDiagnostic(message)}
			if m := diagnosticLine.FindStringSubmatch(message); len(m) == 2 {
				d.Line, _ = strconv.Atoi(m[1])
			}
			if m := diagnosticKey.FindStringSubmatch(message); len(m) == 4 {
				switch {
				case strings.EqualFold(m[1], "Reference") && strings.Contains(strings.ToLower(m[3]), "undefined"):
					d.Kind = "undefined-ref"
				case strings.EqualFold(m[1], "Citation") && strings.Contains(strings.ToLower(m[3]), "undefined"):
					d.Kind = "undefined-cite"
				case strings.EqualFold(m[1], "Label") && strings.Contains(strings.ToLower(m[3]), "multiply defined"):
					d.Kind = "multiply-defined"
				}
				if d.Kind != "warning" {
					d.Key = m[2]
				}
			}
			if d.Line == 0 && d.Kind == "warning" {
				continue
			}
			id := d.Kind + "\x00" + d.Key + "\x00" + d.File + "\x00" + strconv.Itoa(d.Line)
			if d.Key == "" {
				id += "\x00" + d.Message
			}
			if !seen[id] && len(warnings) < 500 {
				warnings = append(warnings, d)
				seen[id] = true
			}
			continue
		}
		// Parentheses are structural only when they open an existing file.
		for pos := 0; pos < len(line); pos++ {
			if line[pos] == '(' {
				end := pos + 1
				for end < len(line) && !strings.ContainsRune("() \t\r\n", rune(line[end])) {
					end++
				}
				name := line[pos+1 : end]
				plausible := strings.HasPrefix(name, "./") || strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") || len(name) >= 2 && name[1] == ':' || filepath.Ext(name) != ""
				if !plausible {
					if close := strings.IndexByte(line[pos+1:], ')'); close >= 0 {
						pos += close + 1
					}
					continue
				}
				if statCount >= 2000 {
					stack = append(stack, "")
					pos = end - 1
					continue
				}
				statCount++
				candidate := name
				if !filepath.IsAbs(candidate) {
					candidate = filepath.Join(workdir, candidate)
				}
				info, statErr := os.Stat(candidate)
				if name != "" && (filepath.IsAbs(name) || statErr == nil && info.Mode().IsRegular()) {
					resolved, err := core.ResolveInFolder(folder, candidate)
					if err != nil {
						resolved = ""
					}
					stack = append(stack, resolved)
					pos = end - 1
				} else if end > pos+1 { // Ignore balanced textual parentheses.
					if close := strings.IndexByte(line[pos+1:], ')'); close >= 0 {
						pos += close + 1
					}
				}
			} else if line[pos] == ')' {
				if len(stack) > 0 {
					stack = stack[:len(stack)-1]
				} else {
					stack = nil
				}
			}
		}
	}
	if len(errors) >= 500 {
		return errors[:500]
	}
	if len(warnings) > 500-len(errors) {
		warnings = warnings[:500-len(errors)]
	}
	return append(errors, warnings...)
}

func cleanDiagnostic(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsControl(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	s = strings.Join(strings.Fields(b.String()), " ")
	if utf8.RuneCountInString(s) > 300 {
		s = string([]rune(s)[:300])
	}
	return s
}
