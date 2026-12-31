package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanTeXStructureFollowsIncludesAndTikz(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(dir, filepath.FromSlash(rel))
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte(text), 0o644))
	}
	write("main.tex", "\\documentclass{book}\n\\input{preambulo}\n\\begin{document}\n"+
		"\\include{./caps/uno.tex}\n% \\include{comentado}\n\\include{caps/dos}\n\\include{caps/uno}\n\\end{document}\n")
	write("preambulo.tex", "\\usetikzlibrary{external}\n\\tikzexternalize[mode=list and make, prefix={figs/ext-}]\n")
	write("caps/uno.tex", "Texto\n")
	write("caps/dos.tex", "\\tikzsetexternalprefix{otra/}\n")

	st, err := ScanTeXStructure(context.Background(), dir, filepath.Join(dir, "main.tex"))
	require.NoError(t, err)
	assert.Equal(t, []string{"caps/uno", "caps/dos"}, st.Includes)
	assert.True(t, st.TikzExternal)
	assert.Equal(t, []string{"figs/ext-", "otra/"}, st.TikzPrefixes)
}

func TestScanTeXStructureDefaults(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	require.NoError(t, os.WriteFile(root, []byte("\\tikzexternalize\n\\input{cap}\n"), 0o644))
	st, err := ScanTeXStructure(context.Background(), dir, root)
	require.NoError(t, err)
	assert.Empty(t, st.Includes)
	assert.Equal(t, []string{""}, st.TikzPrefixes)

	_, err = ScanTeXStructure(context.Background(), dir, filepath.Join(t.TempDir(), "x.tex"))
	assert.Error(t, err, "a root outside the folder is rejected")
}

func TestNormalizeIncludeName(t *testing.T) {
	for in, want := range map[string]string{" ./a/b.tex ": "a/b", "c": "c", "../d": "../d"} {
		assert.Equal(t, want, NormalizeIncludeName(in), in)
	}
}
