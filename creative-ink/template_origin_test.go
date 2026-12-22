package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"creative-ink/internal/compiler"
	"creative-ink/internal/core"
)

// templateFolders creates one official and one external master copy.
func templateFolders(t *testing.T, root string) (official, external string) {
	t.Helper()
	official = filepath.Join(root, core.OfficialTemplatesDirName, "ensayo")
	external = filepath.Join(root, core.ExternalTemplatesDirName, "github-com-fulano", "carta")
	writeFiles(t, official, map[string]string{"main.tex": importDoc, "secciones/intro.tex": "Hola\n"})
	writeFiles(t, external, map[string]string{"main.tex": importDoc})
	return official, external
}

func TestTemplateFoldersAreNeverProjects(t *testing.T) {
	a, root := newRepoApp(t)
	official, external := templateFolders(t, root)

	for _, dir := range []string{
		filepath.Join(root, core.OfficialTemplatesDirName), official, filepath.Join(official, "secciones"),
		filepath.Join(root, core.ExternalTemplatesDirName), external,
	} {
		_, err := a.OpenProject(dir)
		assert.Error(t, err, dir)
		a.pickFolder = func(string) (string, error) { return dir, nil }
		_, err = a.OpenFolderDialog()
		assert.ErrorIs(t, err, core.ErrTemplateFolder, dir)
	}
	// The last barrier, whatever the way in (a recent, a drop…).
	assert.ErrorIs(t, a.setWorkspace(official, filepath.Join(official, "main.tex")), core.ErrTemplateFolder)
	folder, _ := a.workspace()
	assert.Empty(t, folder, "nothing was opened")

	start, err := a.GetStartScreen()
	require.NoError(t, err)
	assert.Empty(t, start.Projects, "the template folders are not projects")

	for _, name := range []string{"plantillas-Memorandum-tex", "PLANTILLAS-EXTERNAS"} {
		_, err := a.CreateProject(name)
		assert.ErrorContains(t, err, "reservado", name)
	}

	// A file of a master copy dropped from the system is rejected, never
	// opened alone (its autosave would edit the master).
	ev, ok := a.classifyDrop(0, 0, []string{filepath.Join(official, "main.tex")})
	require.True(t, ok)
	assert.Equal(t, DropRejected, ev.Kind)
	ev, ok = a.classifyDrop(0, 0, []string{official})
	require.True(t, ok)
	assert.Equal(t, DropRejected, ev.Kind)
}

// optionsRecorder records the options of each compilation.
func optionsRecorder(seen chan<- compiler.CompileOptions) compileFunc {
	return func(ctx context.Context, workdir, filename string) (string, error) {
		seen <- compiler.CompileOptionsFrom(ctx)
		return "ok", nil
	}
}

func setTemplate(t *testing.T, folder, kind string) {
	t.Helper()
	meta, err := core.LoadProjectMeta(folder)
	require.NoError(t, err)
	meta.Template = &core.TemplateOrigin{Kind: kind, Source: "memorandum-tex", ID: "ensayo", Version: "1.0.0"}
	require.NoError(t, core.SaveProjectMeta(folder, meta))
}

func TestCatalogTemplateCompilesWithoutShellEscape(t *testing.T) {
	seen := make(chan compiler.CompileOptions, 8)
	a, events := newTestApp(t, optionsRecorder(seen))
	folder, doc := a.workspace()

	require.True(t, a.RequestCompile("manual"))
	assert.False(t, (<-seen).NoShellEscape, "an ordinary project is unchanged")
	expectCompileOf(t, events, doc)

	setTemplate(t, folder, core.TemplateKindOfficial)
	assert.True(t, a.compileOptionsFor(folder).NoShellEscape)
	require.True(t, a.RequestCompile("auto"), "an official template compiles like any project")
	assert.True(t, (<-seen).NoShellEscape)
	expectCompileOf(t, events, doc)
	assert.True(t, a.ciEnv(0, io.Discard).NoShellEscape, "ci compile passes -no-shell-escape too")
}

func TestExternalTemplateOnlyCompilesFromTheTerminal(t *testing.T) {
	for _, kind := range []string{core.TemplateKindExternal, "something-new"} {
		t.Run(kind, func(t *testing.T) {
			seen := make(chan compiler.CompileOptions, 8)
			a, events := newTestApp(t, optionsRecorder(seen))
			folder, doc := a.workspace()
			setTemplate(t, folder, kind) // an unknown kind fails closed

			assert.False(t, a.RequestCompile("auto"), "never automatically")
			require.True(t, a.RequestCompile("manual"))
			ev := nextEvent(t, events)
			require.Equal(t, EventCompileStarted, ev.name)
			ev = nextEvent(t, events)
			require.Equal(t, EventCompileFinished, ev.name)
			fin := ev.data[0].(CompileFinishedEvent)
			assert.Equal(t, doc, fin.File)
			assert.False(t, fin.Success)
			assert.Contains(t, fin.Logs, "ci compile rapido")
			assert.Empty(t, seen, "latexmk never ran")

			env := a.ciEnv(0, io.Discard)
			assert.True(t, env.NoShellEscape)
			assert.Equal(t, doc, env.Target, "`ci compile` still works")
		})
	}
}

func TestExternalTemplateOpensWithItsNoticeAndWithoutCompiling(t *testing.T) {
	a, root := newRepoApp(t)
	events := make(chan emittedEvent, 32)
	a.emit = func(name string, data ...any) { events <- emittedEvent{name: name, data: data} }
	_, err := a.CreateProject("Carta")
	require.NoError(t, err)
	project := filepath.Join(root, "Carta")
	setTemplate(t, project, core.TemplateKindExternal)
	require.NoError(t, os.WriteFile(filepath.Join(project, "main.pdf"), []byte("%PDF-1.4"), 0o644))
	_, err = a.CreateProject("Otro") // leave Carta, so opening it classifies it again
	require.NoError(t, err)
	drain(events)

	st, err := a.OpenProject(project)
	require.NoError(t, err)
	assert.Contains(t, noticeIDsOf(st.Location.Notices), core.NoticeTemplateExternal)
	for len(events) > 0 {
		ev := <-events
		assert.NotEqual(t, EventCompileStarted, ev.name, "opening never compiles an external template")
	}
}

func drain(events chan emittedEvent) {
	for len(events) > 0 {
		<-events
	}
}
