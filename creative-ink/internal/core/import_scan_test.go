package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsSensitiveFile(t *testing.T) {
	for _, rel := range []string{".env", ".env.local", ".ENV.production", ".claude/settings.local.json",
		".netrc", ".npmrc", ".git-credentials", "keys/id_ed25519", "id_rsa", "cert/server.pem", "firma.p12",
		"credentials.json", "client_secret_123.apps.json", "my-service-account.json", "secrets.yaml",
		".aws/credentials", "home/.ssh/config", ".gnupg/pubring.kbx", ".docker/config.json", "claves.kdbx", "web/.htpasswd"} {
		assert.True(t, IsSensitiveFile(filepath.FromSlash(rel)), rel)
	}
	for _, rel := range []string{".env.example", ".env.sample", ".env.template", "settings.local.json",
		".claude/settings.json", "id_rsa.pub", "presentacion.key", "main.tex", "environment.tex", "credenciales.tex", "config.json", "aws/notas.tex"} {
		assert.False(t, IsSensitiveFile(filepath.FromSlash(rel)), rel)
	}
}

func TestImportLeavesSecretsInTheOriginal(t *testing.T) {
	src := filepath.Join(t.TempDir(), "Tesis")
	writeTree(t, src, map[string]string{
		"main.tex":                    "\\documentclass{article}\n\\begin{document}x\\end{document}\n",
		".env":                        "TOKEN=abc\n",
		".claude/settings.json":       "{}\n",
		".claude/settings.local.json": "{\"secret\":1}\n",
		"llaves/id_rsa":               "PRIVATE\n",
	})
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{".env", ".claude/settings.local.json", "llaves/id_rsa"}, p.Sensitive)
	assert.Equal(t, 3, p.SensitiveCount)
	assert.Equal(t, 2, p.ExactFiles, "main.tex and .claude/settings.json")
	assert.Equal(t, 1, p.Files, "the partial copy has only main.tex")
	assert.Contains(t, p.Excluded, "llaves/id_rsa")
	assert.Contains(t, noticeIDs(ImportNotices(p)), "import-sensitive")

	// Exact copy by default: without the secrets, and counted exactly.
	dst := filepath.Join(t.TempDir(), "copia")
	var last CopyProgress
	require.NoError(t, CopyTree(context.Background(), src, dst, CopyOptions{Exact: true, SkipSensitive: true,
		Progress: func(c CopyProgress) { last = c }}))
	assert.Equal(t, p.ExactFiles, last.Files)
	assert.FileExists(t, filepath.Join(dst, ".claude", "settings.json"))
	for _, rel := range p.Sensitive {
		assert.NoFileExists(t, filepath.Join(dst, filepath.FromSlash(rel)))
	}

	// Partial copy: never.
	part := filepath.Join(t.TempDir(), "parcial")
	require.NoError(t, CopyTree(context.Background(), src, part, CopyOptions{HiddenFiles: importHiddenFiles, SkipSensitive: true}))
	assert.NoFileExists(t, filepath.Join(part, "llaves", "id_rsa"))

	// Asked for: copied.
	all := filepath.Join(t.TempDir(), "todo")
	require.NoError(t, CopyTree(context.Background(), src, all, CopyOptions{Exact: true}))
	assert.FileExists(t, filepath.Join(all, ".env"))
	assert.NotEmpty(t, ImportAfterWarnings(p, true, true))
}

func TestImportFindsPathsToTheOriginal(t *testing.T) {
	src := filepath.Join(t.TempDir(), "Tesis")
	writeTree(t, src, map[string]string{
		"main.tex":              "\\documentclass{article}\n\\begin{document}x\\end{document}\n",
		".claude/settings.json": "{\"hooks\": {\"Stop\": [{\"command\": \"" + filepath.ToSlash(src) + "/tools/check.sh\"}]}}\n",
		"Makefile":              "all:\n\tcd " + src + " && latexmk\n\techo " + src + "-viejo\n",
		"figura.png":            "\x89PNG\x00" + src,
	})
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	assert.Equal(t, 2, p.OriginRefCount, "the hook and the Makefile line; not Tesis-viejo, not the binary")
	assert.ElementsMatch(t, []OriginRef{{File: ".claude/settings.json", Line: 1}, {File: "Makefile", Line: 2}}, p.OriginRefs)
	assert.Contains(t, noticeIDs(ImportNotices(p)), "import-origin-paths")

	// After a partial copy only the Makefile is in the copy.
	assert.Equal(t, []string{"Revisa en la copia las rutas a la carpeta original: Makefile."}, ImportAfterWarnings(p, false, false))
}

func TestOriginNeedlesUnderHome(t *testing.T) {
	home := filepath.Join(string(filepath.Separator), "home", "ana")
	n := originNeedles(filepath.Join(home, "Tesis"), home)
	assert.Contains(t, n, "~/Tesis")
	assert.Contains(t, n, "$HOME/Tesis")
	assert.Contains(t, n, "${HOME}/Tesis")
}

func TestImportDetectsGitLFS(t *testing.T) {
	src := filepath.Join(t.TempDir(), "Tesis")
	writeTree(t, src, map[string]string{
		"main.tex":       "\\documentclass{article}\n\\begin{document}x\\end{document}\n",
		".gitattributes": "# imágenes\n*.png filter=lfs diff=lfs merge=lfs -text\n",
		".git/HEAD":      "ref: refs/heads/main\n",
	})
	p, err := InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	assert.True(t, p.HasLFS)
	assert.Contains(t, noticeIDs(ImportNotices(p)), "import-lfs")

	require.NoError(t, os.WriteFile(filepath.Join(src, ".gitattributes"), []byte("# *.png filter=lfs\n*.tex text\n"), 0o644))
	p, err = InspectImport(context.Background(), "", src)
	require.NoError(t, err)
	assert.False(t, p.HasLFS, "a comment does not count")
}
