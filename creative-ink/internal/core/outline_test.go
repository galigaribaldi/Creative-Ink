package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOutlineTraversal(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	if err := os.WriteFile(root, []byte("\\section*{One {two}}\n\\input{chapter}\n\\end{document}\n\\section{ignored}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "chapter.tex"), []byte("\\subsection{Child}\n\\input{main}"), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := BuildOutline(context.Background(), dir, root)
	if err != nil || len(r.Items) != 2 || !r.Items[0].Starred || r.Items[0].Title != "One {two}" || r.Items[1].Title != "Child" {
		t.Fatalf("outline: %+v, %v", r, err)
	}
}

func TestOutlineIncludesAndMissing(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"main.tex":        "% \\section{ignored}\n\\section*[short]{Long\n {title}}\n\\input{sub/chapter}\n\\input{../outside}\n\\input{absent}\n\\end{document}\n\\section{after}",
		"sub/chapter.tex": "\\include{local}\n\\subfile{other}\n\\section{last}",
		"sub/local.tex":   "\\chapter{Local}",
		"sub/other.tex":   "\\part{Other}",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := BuildOutline(context.Background(), dir, filepath.Join(dir, "main.tex"))
	if err != nil || len(r.Items) != 4 || r.Items[0].Title != "Long {title}" || !r.Items[0].Starred || r.Items[1].Title != "Local" || r.Items[2].Title != "Other" || r.Items[3].Title != "last" || len(r.Missing) != 2 || r.Missing[0] != "../outside" || r.Missing[1] != "absent" {
		t.Fatalf("outline: %+v, %v", r, err)
	}
}

func TestOutlineUnreadableInclude(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	bad := filepath.Join(dir, "bad.tex")
	if err := os.WriteFile(root, []byte("\\input{bad}\n\\section{after}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bad, []byte("secret"), 0000); err != nil {
		t.Fatal(err)
	}
	if _, err := os.ReadFile(bad); err == nil {
		t.Skip("permissions do not prevent reading")
	}
	r, err := BuildOutline(context.Background(), dir, root)
	if err != nil || len(r.Missing) != 1 || r.Missing[0] != "bad" || len(r.Items) != 1 {
		t.Fatalf("outline: %+v, %v", r, err)
	}
}

func TestOutlineLimitsAndCancellation(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	if err := os.WriteFile(root, []byte("\\section{one}\n\\section{two}\n\\input{child}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "child.tex"), []byte("\\section{child}"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, limits := range [][3]int{{16, 10, 1}, {16, 1, 10}, {0, 10, 10}} {
		r, err := buildOutline(context.Background(), dir, root, limits[0], limits[1], limits[2])
		if err != nil || !r.Truncated {
			t.Fatalf("limits %v: %+v, %v", limits, r, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := BuildOutline(ctx, dir, root); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

func TestOutlineSkipsMacroArguments(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	content := "\\def\\ColorTema{Teal}\n\\input{Latex/Colores/\\ColorTema}\n\\newcommand\\cap[1]{\\input{#1}}\n\\section{Kept}"
	if err := os.WriteFile(root, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	r, err := BuildOutline(context.Background(), dir, root)
	if err != nil || len(r.Missing) != 0 || len(r.Items) != 1 || r.Items[0].Title != "Kept" {
		t.Fatalf("outline: %+v, %v", r, err)
	}
}
