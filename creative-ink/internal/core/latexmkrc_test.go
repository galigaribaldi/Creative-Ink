package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseLatexmkrc(t *testing.T) {
	cases := []struct {
		name, text string
		want       LatexmkrcHints
	}{
		{"empty", "", LatexmkrcHints{BibtexUse: -1}},
		{"pdf mode", "$pdf_mode = 5;\n", LatexmkrcHints{Engine: "xelatex", EngineFrom: "$pdf_mode = 5", BibtexUse: -1}},
		{"last wins", "$pdf_mode = 1;\n$pdf_mode = 4;\n", LatexmkrcHints{Engine: "lualatex", EngineFrom: "$pdf_mode = 4", BibtexUse: -1}},
		{"commented", "# $pdf_mode = 5;\n$pdf_mode = 1; # no es 5\n", LatexmkrcHints{Engine: "pdflatex", EngineFrom: "$pdf_mode = 1", BibtexUse: -1}},
		{"dvi mode ignored", "$pdf_mode = 3;\n", LatexmkrcHints{BibtexUse: -1}},
		{"default options", "@default_options = ('-xelatex', '-synctex=1');\n",
			LatexmkrcHints{Engine: "xelatex", EngineFrom: "@default_options (-xelatex)", BibtexUse: -1}},
		{"shell escape", "$pdflatex = 'pdflatex --shell-escape %O %S';\n", LatexmkrcHints{ShellEscape: true, BibtexUse: -1}},
		{"write18 q{}", "$lualatex = q{lualatex -enable-write18 %O %S};\n", LatexmkrcHints{ShellEscape: true, BibtexUse: -1}},
		{"no shell escape", "$xelatex = 'xelatex -no-shell-escape %O %S';\n", LatexmkrcHints{BibtexUse: -1}},
		{"hash in quotes", "$out_dir = \"build#1\";\n", LatexmkrcHints{OutDir: "build#1", BibtexUse: -1}},
		{"bib and dirs", "$bibtex_use = 1.5;\n$biber = 'biber %O %S';\n$aux_dir = 'aux';\n$force_mode = 1;\n",
			LatexmkrcHints{BibtexUse: 1.5, Biber: true, AuxDir: "aux", ForceMode: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, ParseLatexmkrc(c.text))
		})
	}
}

func TestReadLatexmkrcHintsAndFailureHints(t *testing.T) {
	dir := t.TempDir()
	_, ok := ReadLatexmkrcHints(dir)
	assert.False(t, ok)
	assert.Empty(t, FailureHints(dir, false, false))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "latexmkrc"), []byte("$pdf_mode = 1;\n"), 0o644))
	h, ok := ReadLatexmkrcHints(dir)
	require.True(t, ok)
	assert.Equal(t, "latexmkrc", h.File)
	assert.Empty(t, FailureHints(dir, false, false), "nothing Creative-ink failed to do")
	assert.Contains(t, FailureHints(dir, true, false), "ci trust add")
	assert.Contains(t, FailureHints(dir, false, true), "ci compile no lee latexmkrc")

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".latexmkrc"), []byte("$pdflatex = 'pdflatex -shell-escape %O %S';\n$out_dir = 'build';\n"), 0o644))
	hints := FailureHints(dir, false, false)
	assert.Contains(t, hints, "Pistas del .latexmkrc (--shell-escape, salida en build)")
	assert.Contains(t, hints, "--shell-escape")
	assert.Contains(t, hints, "$out_dir")

	require.NoError(t, os.WriteFile(filepath.Join(dir, ".latexmkrc"), []byte("$force_mode = 1;\n"), 0o644))
	assert.Contains(t, FailureHints(dir, false, false), "-halt-on-error")
}
