package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMagicEngine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "main.tex")
	for _, tc := range []struct{ content, want string }{
		{"% !TEX program = pdflatex", "pdflatex"},
		{"%!TEX TS-program=LuaLaTeX", "lualatex"},
		{strings.Repeat("\n", 20) + "% !TEX program = xelatex", ""},
		{"% !TEX program = latex", ""},
		{strings.Repeat(" ", 4096) + "% !TEX program = xelatex", ""},
	} {
		if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		if got := MagicEngine(path); got != tc.want {
			t.Errorf("MagicEngine(%q) = %q, want %q", tc.content[:min(len(tc.content), 40)], got, tc.want)
		}
	}
	if got := MagicEngine(path + ".missing"); got != "" {
		t.Fatal(got)
	}
}

func TestChooseEngine(t *testing.T) {
	for _, tc := range []struct{ project, magic, fallback, scope, engine, source string }{
		{"pdflatex", "lualatex", "xelatex", "user", "pdflatex", "project"},
		{"", "lualatex", "xelatex", "user", "lualatex", "magic"},
		{"", "", "pdflatex", "user", "pdflatex", "user"},
		{"", "", "xelatex", "default", "xelatex", "default"},
		{"latex", "latex", "bad", "default", "xelatex", "default"},
	} {
		engine, source := ChooseEngine(tc.project, tc.magic, tc.fallback, tc.scope)
		if engine != tc.engine || source != tc.source {
			t.Errorf("got %s/%s, want %s/%s", engine, source, tc.engine, tc.source)
		}
	}
}
