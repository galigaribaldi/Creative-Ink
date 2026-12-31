package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A thesis repository as the tester found it (2026-12-30): tracked hidden
// configuration (.claude, .github), build artifacts and an empty folder.
func thesisRepo(t *testing.T) string {
	src := filepath.Join(t.TempDir(), "Tesis_Urbanismo")
	writeTree(t, src, map[string]string{
		".git/HEAD":                  "ref: refs/heads/main\n",
		".gitignore":                 "*.aux\n",
		".latexmkrc":                 "$pdf_mode = 1; # pdflatex\n$pdflatex = 'pdflatex -shell-escape %O %S';\n",
		".claude/settings.json":      "{}",
		".github/workflows/ci.yml":   "on: push\n",
		".DS_Store":                  "x",
		"main.tex":                   doc,
		"secciones/intro.tex":        "Hola\n",
		"main.aux":                   "aux\n",
		"node_modules/pkg/index.js":  "x",
		"figuras/externalized/a.pdf": "%PDF",
	})
	require.NoError(t, os.MkdirAll(filepath.Join(src, "vacia"), 0o755))
	return src
}

func TestInspectImportCountsBothModes(t *testing.T) {
	src := thesisRepo(t)
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)

	// The partial copy plus what it leaves out is the exact copy.
	assert.Equal(t, 10, p.ExactFiles, "every file but .git/HEAD")
	assert.Less(t, p.Files, p.ExactFiles)
	assert.ElementsMatch(t, []string{".claude", ".github", ".DS_Store", "main.aux", "node_modules"}, p.Excluded)
	assert.Equal(t, len(p.Excluded), p.ExcludedCount)
	assert.True(t, p.ExcludedHidden)

	require.NotNil(t, p.RCHints)
	assert.Equal(t, "pdflatex", p.RCHints.Engine)
	assert.True(t, p.RCHints.ShellEscape)
	ids := noticeIDs(ImportNotices(p))
	assert.Contains(t, ids, "import-partial-hidden")
	assert.Contains(t, ids, "import-shell-escape")
}

func TestExactCopyIsIdentical(t *testing.T) {
	src := thesisRepo(t)
	old := time.Date(2024, 5, 1, 10, 0, 0, 0, time.UTC)
	require.NoError(t, os.Chtimes(filepath.Join(src, "main.tex"), old, old))
	require.NoError(t, os.Chtimes(filepath.Join(src, "vacia"), old, old))
	require.NoError(t, os.WriteFile(filepath.Join(src, "secciones", ".git"), []byte("gitdir: /elsewhere\n"), 0o644))
	require.NoError(t, os.Symlink("/etc", filepath.Join(src, "enlace")))
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)

	dst := filepath.Join(t.TempDir(), "copia")
	var last CopyProgress
	require.NoError(t, CopyTree(context.Background(), src, dst, CopyOptions{Exact: true, Progress: func(c CopyProgress) { last = c }}))
	assert.Equal(t, p.ExactFiles+p.GitFiles, last.Files, "the summary counts exactly what is copied")
	assert.Equal(t, p.ExactBytes+p.GitBytes, last.Bytes)

	for _, rel := range []string{".claude/settings.json", ".github/workflows/ci.yml", ".DS_Store", "main.aux",
		"node_modules/pkg/index.js", ".git/HEAD", ".latexmkrc"} {
		assert.FileExists(t, filepath.Join(dst, filepath.FromSlash(rel)))
	}
	assert.DirExists(t, filepath.Join(dst, "vacia"))
	assert.NoFileExists(t, filepath.Join(dst, "secciones", ".git"), "a .git file points to another repository")
	_, err = os.Lstat(filepath.Join(dst, "enlace"))
	assert.True(t, os.IsNotExist(err), "symlinks are never copied")

	info, err := os.Stat(filepath.Join(dst, "main.tex"))
	require.NoError(t, err)
	assert.True(t, info.ModTime().Equal(old), "files keep their modification time")
	info, err = os.Stat(filepath.Join(dst, "vacia"))
	require.NoError(t, err)
	assert.True(t, info.ModTime().Equal(old), "folders too, in an exact copy")
}

func TestFinishImportKeepsTheRCEngineAndMode(t *testing.T) {
	src := thesisRepo(t)
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	repo := t.TempDir()
	staging := ImportStagingDir(repo, "x1")
	require.NoError(t, CopyTree(context.Background(), src, staging, CopyOptions{Exact: true}))
	dir := filepath.Join(repo, "Tesis")
	require.NoError(t, FinishImport(staging, dir, "main.tex", p, true, ImportExact))

	meta, err := LoadProjectMeta(dir)
	require.NoError(t, err)
	require.NotNil(t, meta.Imported)
	assert.Equal(t, ImportExact, meta.Imported.Mode)
	var engine string
	require.NoError(t, json.Unmarshal(meta.Config[projectEngineKey], &engine))
	assert.Equal(t, "pdflatex", engine)
	assert.NoFileExists(t, filepath.Join(dir, GitCopyNoteName), "an exact copy with history stays clean for git")
	assert.Contains(t, noticeIDs(ClassifyLocation(repo, dir).Notices), NoticeGitCopy, "the terminal still warns")
}

func TestFinishImportDoesNotReplaceAProjectEngine(t *testing.T) {
	src := t.TempDir()
	writeTree(t, src, map[string]string{"main.tex": doc, ".latexmkrc": "$pdf_mode = 4;\n"})
	require.NoError(t, SaveProjectMeta(src, ProjectMeta{Config: map[string]json.RawMessage{projectEngineKey: json.RawMessage(`"xelatex"`)}}))
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	repo := t.TempDir()
	staging := ImportStagingDir(repo, "x2")
	require.NoError(t, CopyTree(context.Background(), src, staging, CopyOptions{HiddenFiles: importHiddenFiles}))
	dir := filepath.Join(repo, "Doc")
	require.NoError(t, FinishImport(staging, dir, "main.tex", p, false, ""))
	meta, err := LoadProjectMeta(dir)
	require.NoError(t, err)
	assert.JSONEq(t, `"xelatex"`, string(meta.Config[projectEngineKey]))
	assert.Equal(t, ImportPartial, meta.Imported.Mode)
}

// A file that vanished after the walk listed it (a TeX temp file) is
// skipped instead of aborting the whole copy.
func TestCopyOneFileSkipsVanishedFiles(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "out", "gone.aux")
	require.NoError(t, copyOneFile(filepath.Join(dir, "gone.aux"), out, copyEntry{mode: 0o644}, ""))
	assert.NoFileExists(t, out)
}
