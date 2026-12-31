package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseDiagnostics(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"main.tex", "one.tex", "two.tex"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	log := "(./main.tex (./one.tex) (see the transcript file) (./two.tex\n" +
		"LaTeX Warning: Reference `x' on page 1 undefined on input line 3.\n" +
		"LaTeX Warning: Reference `x' on page 1 undefined on input line 3.\n" +
		"Package natbib Warning: Citation `y' undefined\n(natbib) on input line 4.\n" +
		"LaTeX Warning: Label `z' multiply defined.\n" +
		"! Undefined control sequence.\nl.12 \\foo\nOverfull \\hbox\n))\n"
	d := ParseDiagnostics([]byte(log), dir, dir)
	if len(d) != 4 {
		t.Fatalf("diagnostics: %+v", d)
	}
	if d[0].Kind != "error" || d[0].Line != 12 || d[0].File != filepath.Join(dir, "two.tex") {
		t.Errorf("error: %+v", d[0])
	}
	for i, kind := range []string{"undefined-ref", "undefined-cite", "multiply-defined"} {
		if d[i+1].Kind != kind || d[i+1].Key != []string{"x", "y", "z"}[i] {
			t.Errorf("warning: %+v", d[i+1])
		}
	}
	if got := ParseDiagnostics(nil, dir, dir); got == nil || len(got) != 0 {
		t.Fatalf("empty: %v", got)
	}
	if got := ParseDiagnostics([]byte(strings.Repeat("! Error.\n", 510)+string([]byte{0xff})), dir, dir); len(got) != 500 {
		t.Fatal(fmt.Sprint(len(got)))
	}
}

func TestParseDiagnosticsWrappedAndOutside(t *testing.T) {
	dir := t.TempDir()
	name := strings.Repeat("a", 74) + ".tex"
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	opening := "(./" + name
	log := opening[:79] + "\n" + opening[79:] + "\n! Bad.\nl.4 text\n)\n" +
		"(/usr/local/texlive/no-such-article.cls\n! External.\nl.8 text\n)"
	d := ParseDiagnostics([]byte(log), dir, dir)
	if len(d) != 2 || d[0].File != path || d[1].File != "" {
		t.Fatalf("diagnostics: %+v", d)
	}
}

func TestDiagnosticsTextParenthesesAndMalformedLogs(t *testing.T) {
	dir := t.TempDir()
	input := strings.Repeat("(see the transcript file)\n", 20000) + "! Undefined control sequence.\nl.12 \\foo\n"
	got := ParseDiagnostics([]byte(input), dir, dir)
	if len(got) != 1 || got[0].Line != 12 || got[0].File != "" {
		t.Fatalf("unexpected diagnostics: %+v", got)
	}
	for _, data := range [][]byte{nil, []byte("! cut"), {0xff, '(', ')'}} {
		_ = ParseDiagnostics(data, dir, dir)
	}
}

// A 79-byte line that simply ends there keeps the next error apart, and
// TeX's "==> Fatal error occurred" summary is not a second error.
func TestParseDiagnosticsFullLineAndFatalSummary(t *testing.T) {
	dir := t.TempDir()
	log := strings.Repeat("x", 79) + "\n! Undefined control sequence.\nl.7 \\foo\n" +
		"! Emergency stop.\nl.7 \\foo\n! ==> Fatal error occurred, no output PDF file produced!\n"
	d := ParseDiagnostics([]byte(log), dir, dir)
	if len(d) != 2 || d[0].Message == "" || d[0].Line != 7 || strings.Contains(d[1].Message, "Fatal") {
		t.Fatalf("diagnostics: %+v", d)
	}
}
