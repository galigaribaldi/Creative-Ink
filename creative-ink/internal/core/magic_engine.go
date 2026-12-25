package core

import (
	"io"
	"os"
	"regexp"
	"strings"
)

var magicEnginePattern = regexp.MustCompile(`(?i)^\s*%\s*!\s*tex\s+(?:ts\s*-\s*)?program\s*=\s*([a-z]+)\s*$`)

// MagicEngine reads a bounded prefix of the root document for a TeX engine directive.
func MagicEngine(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 4096))
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) > 20 {
		lines = lines[:20]
	}
	for _, line := range lines {
		match := magicEnginePattern.FindStringSubmatch(line)
		if len(match) != 2 {
			continue
		}
		engine := strings.ToLower(match[1])
		if engine == "pdflatex" || engine == "xelatex" || engine == "lualatex" {
			return engine
		}
	}
	return ""
}

// ChooseEngine applies project, magic comment, and user/default precedence.
func ChooseEngine(projectValue, magic, fallback, fallbackScope string) (string, string) {
	valid := func(s string) bool { return s == "pdflatex" || s == "xelatex" || s == "lualatex" }
	if valid(projectValue) {
		return projectValue, "project"
	}
	if valid(magic) {
		return magic, "magic"
	}
	if !valid(fallback) {
		fallback = "xelatex"
	}
	if fallbackScope == "user" {
		return fallback, "user"
	}
	return fallback, "default"
}
