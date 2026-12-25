package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBibEntryLines(t *testing.T) {
	var lines []int
	err := bibEntries(context.Background(), "\n@article{one, title={A\nB}}\n\n@book{two, title={C}}", func(_, _, _ string, line int) {
		lines = append(lines, line)
	})
	if err != nil || len(lines) != 2 || lines[0] != 2 || lines[1] != 5 {
		t.Fatalf("lines = %v, error = %v", lines, err)
	}
}

func TestCompletionIndex(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.tex", "\\label{first}\n% \\label{ignored}\n\\% \\label{second}\n\\newcommand{\\R}{x}\n\\newcommand\\foo[2]{x}\n\\DeclareMathOperator{\\tr}{tr}\n\\newenvironment{teorema}{}{}")
	write("sub/b.tex", "\\label{third} \\label{first}")
	write("refs.bib", "@Article{Key, title={A title}}\n@comment{bad, title={No}}\n@string{bad2, title={No}}\n@book{Other, title=\"Another\"}")
	write("node_modules/x.tex", "\\label{bad}")
	write(".hidden/x.tex", "\\label{bad}")
	write(".git/x.tex", "\\label{bad}")
	write("build/aux/x.tex", "\\label{bad}")
	write("_minted-main/x.tex", "\\label{bad}")
	write("bad.tex", string([]byte{0xff}))
	r, err := BuildCompletionIndex(context.Background(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Labels) != 3 || len(r.Citations) != 2 || len(r.Commands) != 3 || len(r.Environments) != 1 || r.Citations[0].Type != "article" || r.Citations[0].Title != "A title" || r.Commands[1].Args != 2 {
		t.Fatalf("unexpected index: %+v", r)
	}
	r, err = BuildCompletionIndex(context.Background(), dir, filepath.Join(dir, "sub/b.tex"))
	if err != nil || len(r.Labels) != 2 {
		t.Fatalf("single file: %+v %v", r, err)
	}
	r, err = buildCompletionIndex(context.Background(), dir, "", 1, 1)
	if err != nil || !r.Truncated {
		t.Fatalf("limit: %+v %v", r, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = BuildCompletionIndex(ctx, dir, "")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
}

func TestBibEntries(t *testing.T) {
	s := `@comment{ignore @article{fake, title={wrong}}}
mail person@example.com between entries
@book{first, author={Someone}}
@article(second, title={A {nested  title} here})
@book{last, title="Unclosed entry"`
	var got []CompletionCitation
	err := bibEntries(context.Background(), s, func(typ, key, title string, _ int) {
		got = append(got, CompletionCitation{Key: key, Type: typ, Title: title})
	})
	if err != nil || len(got) != 3 || got[0].Key != "first" || got[0].Title != "" || got[1].Key != "second" || got[1].Title != "A nested title here" || got[2].Key != "last" || got[2].Title != "Unclosed entry" {
		t.Fatalf("entries: %+v, %v", got, err)
	}
}
