package ci

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"creative-ink/internal/core"
)

func TestRegistryHasTheNativeCommands(t *testing.T) {
	var names []string
	for _, c := range Commands() {
		names = append(names, c.Name)
		assert.NotNil(t, c.Run, c.Name)
		assert.NotEmpty(t, c.Usage, c.Name)
		assert.NotEmpty(t, c.Subcommands, c.Name)
	}
	assert.Equal(t, []string{"help", "compile", "clean", "config", "trust", "guide", "status", "count", "check", "dictionary", "terminal"}, names)
}

func TestHelpIsGeneratedFromTheRegistry(t *testing.T) {
	help := helpText()
	for _, c := range Commands() {
		for _, sc := range c.Subcommands {
			assert.Contains(t, help, "ci "+sc.Syntax)
		}
	}
}

func TestRunAcceptsQuotedArgument(t *testing.T) {
	env := Env{Config: &fakeConfig{}}
	out, err := Run(context.Background(), "ci config get \"compile.auto\"", env)
	require.NoError(t, err)
	require.Contains(t, out, "compile.auto = off")
}

func TestRunReportsUnclosedQuotesAsUsageError(t *testing.T) {
	_, err := Run(context.Background(), "ci config get \"compile.auto", Env{})
	require.ErrorIs(t, err, ErrUsage)
	require.ErrorContains(t, err, "comillas sin cerrar")
}

func TestIsCommandHandlesQuotes(t *testing.T) {
	assert.True(t, IsCommand("'ci' help"))
	assert.True(t, IsCommand("ci \"abc"))
	assert.False(t, IsCommand("echo ci \"abc"))
}

func TestInfoCompletionsStopAtPlaceholders(t *testing.T) {
	completions := map[string]string{}
	for _, c := range Info() {
		for _, sc := range c.Subcommands {
			completions[sc.Syntax] = sc.Completion
		}
	}
	assert.Equal(t, "compile completo", completions["compile completo"])
	assert.Equal(t, "compile solo ", completions["compile solo <archivo>"])
	assert.Equal(t, "config get ", completions["config get <clave>"])
	assert.Equal(t, "check ortografia ", completions["check ortografia [archivo]"])
	assert.Equal(t, "dictionary add ", completions["dictionary add <palabras…> [--lang <idioma>] [--user]"])
	assert.Equal(t, "trust status", completions["trust status"])
}

func TestGuideIsGeneratedCompiledAndShown(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	env.GuideDir = filepath.Join(t.TempDir(), "creative-ink", "guide")
	var compiled, shown string
	env.compileGuide = func(_ context.Context, workdir, filename string) (string, error) {
		compiled = filepath.Join(workdir, filename)
		return "ok", nil
	}
	env.ShowGuide = func(pdf string) error { shown = pdf; return nil }

	out, err := Run(context.Background(), "ci guide", env)
	require.NoError(t, err)
	tex := filepath.Join(env.GuideDir, GuideFile)
	assert.Equal(t, tex, compiled)
	assert.Equal(t, filepath.Join(env.GuideDir, "ci-guia.pdf"), shown)
	assert.Contains(t, out, "✓ Guía generada")

	data, err := os.ReadFile(tex)
	require.NoError(t, err)
	src := string(data)
	for _, c := range Commands() {
		assert.Contains(t, src, `\texttt{ci `+c.Name+`}`)
	}
	// Registry text is escaped for LaTeX: no raw backslash commands leak in.
	assert.Contains(t, src, `\textbackslash{}includeonly`)
	assert.Contains(t, src, `$\to$`)
	assert.True(t, strings.HasSuffix(src, "\\end{document}\n"))

	env.GuideDir = ""
	_, err = Run(context.Background(), "ci guide", env)
	assert.Error(t, err)
	_, err = Run(context.Background(), "ci guide extra", env)
	assert.ErrorIs(t, err, ErrUsage)
}

func TestGuideTeXDateIsSpanish(t *testing.T) {
	src := GuideTeX(nil, time.Date(2026, time.November, 10, 0, 0, 0, 0, time.UTC))
	assert.Contains(t, src, `\date{10 de noviembre de 2026}`)
}

func TestRequiresTrustIsEnforced(t *testing.T) {
	saved := registry
	t.Cleanup(func() { registry = saved })
	ran := false
	registry = append(Commands(), CommandDef{
		Name: "peligroso", Usage: "ci peligroso", RequiresTrust: true,
		Subcommands: []Subcommand{{"peligroso", "x"}},
		Run:         func(context.Context, []string, Env) (string, error) { ran = true; return "", nil },
	})
	r := &recorder{}
	env, _ := newEnv(t, r)
	trust := &fakeTrust{info: core.TrustInfo{Status: core.TrustUntrusted, RCFiles: []string{".latexmkrc"}}}
	env.Trust = trust

	_, err := Run(context.Background(), "ci peligroso", env)
	assert.ErrorIs(t, err, ErrNeedsTrust)
	assert.False(t, ran)
	trust.info.Status = core.TrustTrusted
	_, err = Run(context.Background(), "ci peligroso", env)
	require.NoError(t, err)
	assert.True(t, ran)
}

func TestCiTerminalOpensTheSystemTerminal(t *testing.T) {
	opened := 0
	env := Env{OpenTerminal: func() (string, error) { opened++; return "Terminal", nil }}
	out, err := Run(context.Background(), "ci terminal", env)
	require.NoError(t, err)
	assert.Equal(t, 1, opened)
	assert.Contains(t, out, "Terminal abierta")

	_, err = Run(context.Background(), "ci terminal ahora", env)
	assert.ErrorIs(t, err, ErrUsage)
	assert.Equal(t, 1, opened, "con argumentos no se abre nada")

	_, err = Run(context.Background(), "ci terminal", Env{})
	assert.Error(t, err, "sin OpenTerminal no está disponible")
}

func TestCiStatusShowsTheLocationAndItsNotices(t *testing.T) {
	out, err := Run(context.Background(), "ci status", Env{})
	require.NoError(t, err)
	assert.Contains(t, out, "No hay ningún proyecto abierto")

	folder := "/home/u/tesis"
	env := Env{
		Target: folder + "/main.tex",
		Location: core.ProjectLocation{
			Kind: core.LocationExternal, Folder: folder, GitRoot: folder, SyncService: "Dropbox",
			Notices: []core.LocationNotice{core.ExternalGitNotice(folder, folder), core.SyncedNotice("Dropbox")},
		},
	}
	out, err = Run(context.Background(), "ci status", env)
	require.NoError(t, err)
	assert.Contains(t, out, "⚠ fuera de My-Creative-Ink-Repository")
	assert.Contains(t, out, "esta carpeta es el repositorio")
	assert.Contains(t, out, "⚠ Dropbox")
	assert.Contains(t, out, "main.tex")
	assert.Contains(t, out, "⚠ Repositorio git fuera de Creative-ink")
	assert.Contains(t, out, "git push")

	_, err = Run(context.Background(), "ci status ya", env)
	assert.ErrorIs(t, err, ErrUsage)
}
