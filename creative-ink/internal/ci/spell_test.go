package ci

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"creative-ink/internal/core"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func spellEnv(t *testing.T) Env {
	t.Helper()
	folder := t.TempDir()
	root := filepath.Join(folder, "doc", "main.tex")
	require.NoError(t, os.Mkdir(filepath.Dir(root), 0755))
	require.NoError(t, os.WriteFile(root, []byte(`% !TEX program = pdflatex
\usepackage[english,spanish]{babel}
\begin{document}
Subcentros Subcentros
\input{chapter}
\end{document}`), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(root), "chapter.tex"), []byte(`\foreignlanguage{english}{O’brien}`), 0644))
	return Env{
		Target: root, Location: core.ProjectLocation{Kind: core.LocationExternal, Folder: folder},
		UserDictionary: filepath.Join(t.TempDir(), "config", core.ProjectDictionaryFile),
		Spell: func(_ context.Context, _ string, words []string) (map[string][]string, error) {
			issues := map[string][]string{}
			for _, word := range words {
				switch word {
				case "Subcentros":
					issues[word] = []string{"subcentros", "sucentros"}
				case "O’brien":
					issues[word] = nil
				}
			}
			return issues, nil
		},
	}
}

func TestSpellingAndAssistedCommands(t *testing.T) {
	env := spellEnv(t)
	run := func(line string) string {
		t.Helper()
		out, err := Run(t.Context(), line, env)
		require.NoError(t, err)
		return out
	}
	header := "Idiomas: español (principal), inglés · babel"
	status := run("ci status")
	assert.Contains(t, status, header)
	assert.Contains(t, status, "Ortografía: corrector de macOS")
	out := run("ci check ortografía")
	for _, want := range []string{header, "main.tex\n  4:1  Subcentros → subcentros, sucentros", "4:12  Subcentros", "chapter.tex\n  1:", "O’brien [english] → (sin sugerencias)", "✗ 3 posibles errores en 2 archivos"} {
		assert.Contains(t, out, want)
	}
	assert.NotContains(t, out, `\input{diccionario-creative-ink}`)
	filtered := run("ci check ortografia doc/chapter.tex")
	assert.NotContains(t, filtered, "Subcentros")
	assert.Contains(t, filtered, "O’brien")
	var commands []string
	for _, line := range strings.Split(out, "\n") {
		if cmd, ok := strings.CutPrefix(line, "Para aceptarlas: "); ok {
			commands = append(commands, cmd)
			run(cmd)
		}
	}
	assert.Equal(t, []string{"ci dictionary add Subcentros", `ci dictionary add "O’brien" --lang english`}, commands)
	assert.Contains(t, run("ci check ortografia"), "✓ Sin errores")
}

func TestSpellCheckWarningsAndCancellation(t *testing.T) {
	env := spellEnv(t)
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(env.Target), core.ProjectDictionaryFile), []byte(`\unknown{}`), 0644))
	env.Spell = func(ctx context.Context, lang string, _ []string) (map[string][]string, error) {
		if lang == "en" {
			return nil, core.ErrSpellLanguage
		}
		return nil, ctx.Err()
	}
	out, err := Run(t.Context(), "ci check ortografia", env)
	require.NoError(t, err)
	assert.Contains(t, out, "⚠")
	assert.Contains(t, out, core.ProjectDictionaryFile)
	assert.Contains(t, out, "⚠ El corrector no tiene inglés: instálalo")
	ctx, cancel := context.WithCancel(t.Context())
	env.Spell = func(ctx context.Context, _ string, _ []string) (map[string][]string, error) {
		cancel()
		return nil, ctx.Err()
	}
	t.Cleanup(cancel)
	_, err = Run(ctx, "ci check ortografia", env)
	require.ErrorIs(t, err, context.Canceled)
}

func TestSpellReportBatchesAndTruncation(t *testing.T) {
	file := core.SpellFileReport{Rel: "main.tex"}
	for i := range 21 {
		file.Issues = append(file.Issues, core.SpellIssue{Word: fmt.Sprintf("palabra%d", i)})
	}
	out := formatSpellReport(core.SpellReport{Files: []core.SpellFileReport{file}, Total: 21, Truncated: true}, "")
	assert.Contains(t, out, "⚠ Revisión incompleta")
	assert.Equal(t, 2, strings.Count(out, "Para aceptarlas:"))
	assert.Contains(t, out, "Para aceptarlas: ci dictionary add palabra20 --user\n")
}

func TestSpellCheckDocumentAndPathErrors(t *testing.T) {
	env := spellEnv(t)
	for _, arg := range []string{"../outside.tex", env.Target, "chapter.txt"} {
		_, err := Run(t.Context(), `ci check ortografia "`+arg+`"`, env)
		require.ErrorIs(t, err, ErrUsage)
	}
	env.Spell = nil
	out, err := Run(t.Context(), "ci status", env)
	require.NoError(t, err)
	assert.Contains(t, out, "Ortografía: no disponible en este sistema")
	_, err = Run(t.Context(), "ci check ortografia", env)
	require.EqualError(t, err, "El corrector ortográfico solo está disponible en macOS por ahora.")
	for _, cmd := range []string{"ci check ortografia", "ci dictionary list", "ci dictionary add algo"} {
		_, err = Run(t.Context(), cmd, Env{})
		require.ErrorIs(t, err, core.ErrNoFolder)
		assert.Contains(t, err.Error(), "No hay documento: abre un .tex")
	}
}

func TestProjectDictionaryCommands(t *testing.T) {
	env := spellEnv(t)
	run := func(cmd string) string {
		t.Helper()
		out, err := Run(t.Context(), "ci dictionary "+cmd, env)
		require.NoError(t, err)
		return out
	}
	assert.Contains(t, run("list"), "El diccionario está vacío")
	add := run(`add clús-ter "d'accord" Sub-cen-tros`)
	assert.Contains(t, add, "pdflatex")
	assert.Contains(t, add, "LaTeX cortará")
	assert.Contains(t, add, `\input{diccionario-creative-ink}`)
	assert.Contains(t, run("add subcentros"), "Ya estaban: subcentros")
	run("add example --lang en")
	list := run("list")
	for _, want := range []string{filepath.Join(filepath.Dir(env.Target), core.ProjectDictionaryFile), "español", "inglés", "clús-ter", "d'accord", "example"} {
		assert.Contains(t, list, want)
	}
	run("remove example --lang english")
	run(`remove clúster "d'accord" Subcentros`)
	assert.Contains(t, run("list"), "El diccionario está vacío")
	_, err := Run(t.Context(), "ci dictionary add exemple --lang fr", env)
	require.ErrorContains(t, err, "francés no está declarado")
	require.NoError(t, os.WriteFile(env.Target, []byte(`\begin{document}Hola\end{document}`), 0644))
	_, err = Run(t.Context(), "ci dictionary add palabra", env)
	require.ErrorContains(t, err, "no declara un idioma principal")
}

func TestPersonalDictionaryWithoutDocument(t *testing.T) {
	env := spellEnv(t)
	env.Target = ""
	env.Location = core.ProjectLocation{}
	run := func(cmd string) string {
		t.Helper()
		out, err := Run(t.Context(), "ci dictionary "+cmd+" --user", env)
		require.NoError(t, err)
		assert.NotContains(t, out, `\input{diccionario-creative-ink}`)
		return out
	}
	run(`add "d'accord" --lang en`)
	list := run("list")
	assert.Contains(t, list, env.UserDictionary)
	assert.Contains(t, list, "inglés")
	assert.Contains(t, list, "d'accord")
	run(`remove "d'accord" --lang english`)
	assert.Contains(t, run("list"), "El diccionario está vacío")
	run("add pe-ri")
	assert.Contains(t, run("list"), "pe-ri")
	run("remove peri")
	assert.Contains(t, run("list"), "El diccionario está vacío")
}

func TestSpellCheckUsesPersonalDictionaryAndRejectsEscapingLink(t *testing.T) {
	env := spellEnv(t)
	_, err := Run(t.Context(), "ci dictionary add Subcentros --user", env)
	require.NoError(t, err)
	out, err := Run(t.Context(), "ci check ortografia", env)
	require.NoError(t, err)
	assert.NotContains(t, out, "Subcentros")
	assert.Contains(t, out, "O’brien")
	out, err = Run(t.Context(), "ci dictionary list", env)
	require.NoError(t, err)
	assert.Contains(t, out, "El diccionario está vacío")

	outside := filepath.Join(t.TempDir(), "outside.tex")
	require.NoError(t, os.WriteFile(outside, []byte("Subcentros"), 0644))
	if err := os.Symlink(outside, filepath.Join(env.Location.Folder, "linked.tex")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	_, err = Run(t.Context(), "ci check ortografia linked.tex", env)
	require.ErrorIs(t, err, core.ErrOutsideFolder)
}

func TestDictionaryRejectsInvalidOptions(t *testing.T) {
	for _, args := range []string{"", "add", "list palabra", "list --lang en", "add palabra --lang", "remove palabra --extra", "list --user --user"} {
		_, err := Run(t.Context(), "ci dictionary "+args, Env{})
		assert.ErrorIs(t, err, ErrUsage, args)
	}
}
