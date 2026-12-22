package core

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReservedNames(t *testing.T) {
	for name, want := range map[string]bool{
		".creative-ink": true, ".git": true, "tmp-Workspaces": true, "TMP-workspaces": true,
		"plantillas-Memorandum-tex": true, "plantillas-memorandum-tex": true,
		"plantillas-externas": true, "Plantillas-Externas": true,
		"Tesis": false, "plantillas": false, "mis-plantillas-externas": false,
	} {
		assert.Equal(t, want, IsReservedName(name), name)
	}
	assert.True(t, IsTemplateDirName("PLANTILLAS-EXTERNAS"))
	assert.False(t, IsTemplateDirName("tmp-Workspaces"))
}

func TestTemplateFoldersAreNotProjects(t *testing.T) {
	root := t.TempDir()
	require.NoError(t, EnsureRepositoryLayout(root, false))
	official := filepath.Join(root, OfficialTemplatesDirName, "ensayo")
	external := filepath.Join(root, ExternalTemplatesDirName, "github-com-fulano", "carta")
	for _, dir := range []string{official, external, filepath.Join(root, "Tesis")} {
		require.NoError(t, os.MkdirAll(dir, 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(dir, "main.tex"), []byte("\\documentclass{article}\n"), 0o644))
	}

	projects, err := ListProjects(root)
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Equal(t, "Tesis", projects[0].Name)

	for _, name := range []string{OfficialTemplatesDirName, "Plantillas-Externas"} {
		_, err := newProjectDir(root, name)
		assert.ErrorContains(t, err, "reservado", name)
		_, err = ImportedProjectDir(root, name)
		assert.Error(t, err, name)
	}

	for _, dir := range []string{
		filepath.Join(root, OfficialTemplatesDirName), official, filepath.Join(official, "secciones"),
		filepath.Join(root, ExternalTemplatesDirName), external,
	} {
		assert.True(t, InTemplateFolder(root, dir), dir)
		assert.ErrorIs(t, CheckProjectFolder(root, dir), ErrTemplateFolder, dir)
	}
	for _, dir := range []string{root, filepath.Join(root, "Tesis"), filepath.Join(t.TempDir(), OfficialTemplatesDirName)} {
		assert.False(t, InTemplateFolder(root, dir), dir)
	}
	assert.NoError(t, CheckProjectFolder(root, filepath.Join(root, "Tesis")))
}

func TestExternalTemplateNotice(t *testing.T) {
	root := t.TempDir()
	cases := map[string]bool{"": false, TemplateKindOfficial: false, TemplateKindExternal: true, "desconocido": true}
	for kind, want := range cases {
		for _, folder := range []string{filepath.Join(root, "P-"+kind), filepath.Join(t.TempDir(), "fuera")} {
			require.NoError(t, os.MkdirAll(folder, 0o755))
			meta := ProjectMeta{MainFile: "main.tex"}
			if kind != "" {
				meta.Template = &TemplateOrigin{Kind: kind, ID: "carta"}
			}
			require.NoError(t, SaveProjectMeta(folder, meta))
			loc := ClassifyLocation(root, folder)
			ids := []string{}
			for _, n := range loc.Notices {
				ids = append(ids, n.ID)
			}
			if want {
				assert.Contains(t, ids, NoticeTemplateExternal, "%q in %s", kind, folder)
			} else {
				assert.NotContains(t, ids, NoticeTemplateExternal, "%q in %s", kind, folder)
			}
		}
	}

	meta, err := LoadProjectMeta(filepath.Join(root, "P-"+TemplateKindOfficial))
	require.NoError(t, err)
	assert.True(t, meta.FromCatalog())
	assert.False(t, meta.ExternalTemplate())
	require.NotNil(t, meta.Template, "the origin survives a round trip")
	assert.Equal(t, "carta", meta.Template.ID)

	ext := TemplateExternalNotice()
	assert.Equal(t, NoticeWarning, ext.Level)
	assert.Contains(t, ext.Text, "se recomienda revisar el código antes de compilar")
	assert.Contains(t, ext.Steps, "ci compile rapido")
	created := TemplateCreatedNotice()
	assert.Equal(t, NoticeTemplateCreated, created.ID)
	assert.Equal(t, NoticeInfo, created.Level)
	assert.Contains(t, created.Steps, "ci config autocompile on --project")
}
