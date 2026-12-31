package ci

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"creative-ink/internal/compiler"
	"creative-ink/internal/config"
	"creative-ink/internal/core"
)

// recorder captures the passes a command would run, without TeX.
type recorder struct {
	passes   []compiler.Pass
	workdir  string
	started  int
	finished int
	out      compiler.BuildOutput
}

// fakeTrust records trust calls.
type fakeTrust struct{ info core.TrustInfo }

func (f *fakeTrust) Status() (core.TrustInfo, error) { return f.info, nil }
func (f *fakeTrust) Trust() (core.TrustInfo, error) {
	f.info.Status, f.info.TrustedHash = core.TrustTrusted, f.info.CurrentHash
	return f.info, nil
}
func (f *fakeTrust) Untrust() (core.TrustInfo, error) {
	f.info.Status, f.info.TrustedHash = core.TrustRestricted, ""
	return f.info, nil
}

// fakeConfig is the config service over in-memory layers.
type fakeConfig struct{ layers config.Layers }

func (f *fakeConfig) List() []config.Entry { return f.layers.All() }

func (f *fakeConfig) Set(key, value string, scope config.Scope) (config.Entry, error) {
	k, raw, err := config.Prepare(key, value, scope)
	if err != nil {
		return config.Entry{}, err
	}
	layer := &f.layers.User
	if scope == config.ScopeProject {
		layer = &f.layers.Project
	}
	if *layer == nil {
		*layer = map[string]json.RawMessage{}
	}
	if raw == nil {
		delete(*layer, k.ID)
	} else {
		(*layer)[k.ID] = raw
	}
	return f.layers.Resolve(k), nil
}

// testDocument is the root of newEnv: \include'd chapters for `ci compile solo`.
const testDocument = "\\documentclass{article}\n\\begin{document}\n" +
	"\\include{cap1}\n\\include{6-Analisis-SocioEspacial/1-Analisis}\n\\include{chapter}\n"

func newEnv(t *testing.T, r *recorder) (Env, string) {
	t.Helper()
	dir := t.TempDir()
	target := filepath.Join(dir, "tesis.tex")
	require.NoError(t, os.WriteFile(target, []byte(testDocument), 0o644))
	return Env{
		Target:        target,
		Config:        &fakeConfig{},
		BuildStarted:  func() { r.started++ },
		BuildFinished: func(time.Duration, error, string) { r.finished++ },
		findBinary:    func(name string) (string, bool) { return "/tools/" + name, true },
		runPasses: func(ctx context.Context, workdir string, passes []compiler.Pass, after func() string, out compiler.BuildOutput) (string, error) {
			r.out = out
			r.passes, r.workdir = passes, workdir
			return "ok\n" + after(), nil
		},
	}, dir
}

func tools(passes []compiler.Pass) []string {
	out := make([]string, len(passes))
	for i, p := range passes {
		out[i] = p.Tool + " " + strings.Join(p.Args, " ")
	}
	return out
}

func TestIsCommand(t *testing.T) {
	for line, want := range map[string]bool{
		"ci compile rapido": true, "   ci help": true, "ci": true,
		"cid": false, "echo ci": false, "": false, "git status": false,
	} {
		if got := IsCommand(line); got != want {
			t.Errorf("IsCommand(%q) = %v, want %v", line, got, want)
		}
	}
}

func TestCompileVariants(t *testing.T) {
	cases := map[string][]string{
		"ci compile rapido": {"xelatex -interaction=nonstopmode -synctex=1 tesis.tex"},
		"ci compile borrador": {
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis \PassOptionsToPackage{draft}{graphicx}\input{tesis}`,
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis \PassOptionsToPackage{draft}{graphicx}\input{tesis}`,
		},
		"ci compile completo": {
			"xelatex -interaction=nonstopmode -synctex=1 tesis.tex",
			"bibtex tesis",
			"xelatex -interaction=nonstopmode -synctex=1 tesis.tex",
			"xelatex -interaction=nonstopmode -synctex=1 tesis.tex",
		},
		"ci compile solo 6-Analisis-SocioEspacial/1-Analisis": {
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis_6-Analisis-SocioEspacial-1-Analisis \includeonly{6-Analisis-SocioEspacial/1-Analisis}\input{tesis}`,
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis_6-Analisis-SocioEspacial-1-Analisis \includeonly{6-Analisis-SocioEspacial/1-Analisis}\input{tesis}`,
		},
		// By its ending, with ".tex" and "./": the \include as written is used.
		"ci compile solo ./1-Analisis.tex": {
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis_6-Analisis-SocioEspacial-1-Analisis \includeonly{6-Analisis-SocioEspacial/1-Analisis}\input{tesis}`,
			`xelatex -interaction=nonstopmode -synctex=1 -jobname=tesis_6-Analisis-SocioEspacial-1-Analisis \includeonly{6-Analisis-SocioEspacial/1-Analisis}\input{tesis}`,
		},
	}
	for line, want := range cases {
		r := &recorder{}
		env, dir := newEnv(t, r)
		if _, err := Run(context.Background(), line, env); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		got := tools(r.passes)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("%s:\n got %q\nwant %q", line, got, want)
		}
		if r.workdir != dir {
			t.Errorf("%s: workdir = %q, want the main document's folder", line, r.workdir)
		}
	}
}

type listedConfig []config.Entry

func (c listedConfig) List() []config.Entry { return c }
func (listedConfig) Set(string, string, config.Scope) (config.Entry, error) {
	return config.Entry{}, errors.New("not implemented")
}

func TestConfiguredEngine(t *testing.T) {
	for name, tc := range map[string]struct {
		config ConfigService
		want   string
	}{
		"nil":        {nil, "xelatex"},
		"missing":    {listedConfig{}, "xelatex"},
		"xelatex":    {listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "xelatex"}}, "xelatex"},
		"pdflatex":   {listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "pdflatex"}}, "pdflatex"},
		"lualatex":   {listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "lualatex"}}, "lualatex"},
		"invalid":    {listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "latex"}}, "xelatex"},
		"wrong type": {listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: true}}, "xelatex"},
	} {
		t.Run(name, func(t *testing.T) { engine, _ := configuredEngine(tc.config, ""); assert.Equal(t, tc.want, engine) })
	}
}

func TestCompileUsesConfiguredEngineInEveryPass(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	env.Config = listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "lualatex"}}
	require.NoError(t, os.WriteFile(env.Target, []byte("\\usepackage{biblatex}\n\\begin{document}\n"), 0o644))

	_, err := Run(context.Background(), "ci compile completo", env)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"lualatex -interaction=nonstopmode -synctex=1 tesis.tex",
		"biber tesis",
		"lualatex -interaction=nonstopmode -synctex=1 tesis.tex",
		"lualatex -interaction=nonstopmode -synctex=1 tesis.tex",
	}, tools(r.passes))
}

func TestBibliographyTool(t *testing.T) {
	for name, tc := range map[string]struct {
		text   string
		hasBCF bool
		want   string
	}{
		"natbib":            {`\usepackage{natbib}`, false, "bibtex"},
		"biblatex default":  {`\usepackage{biblatex}`, false, "biber"},
		"biber option":      {`\usepackage[style=authoryear, backend = biber]{biblatex}`, false, "biber"},
		"bibtex option":     {`\usepackage[backend=bibtex]{biblatex}`, true, "bibtex"},
		"commented package": {"% \\usepackage{biblatex}\n\\usepackage{natbib}", false, "bibtex"},
		"bcf fallback":      {`\usepackage{natbib}`, true, "biber"},
		"after document":    {"\\begin{document}\n\\usepackage{biblatex}", false, "bibtex"},
	} {
		t.Run(name, func(t *testing.T) { assert.Equal(t, tc.want, bibliographyTool(tc.text, tc.hasBCF)) })
	}
}

func TestCompileChecksToolsBeforeRunning(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	env.Config = listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: "pdflatex"}}
	env.findBinary = func(name string) (string, bool) { return "", name != "pdflatex" }

	_, err := Run(context.Background(), "ci compile rapido", env)
	require.ErrorContains(t, err, "pdflatex no está instalado")
	assert.Empty(t, r.passes)
}

func TestCompileCompleteUsesBCFAndPreflightsBiber(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tesis.bcf"), []byte("generated by the TeX pass"), 0o644))
	checked := []string{}
	env.findBinary = func(name string) (string, bool) {
		checked = append(checked, name)
		return "/tools/" + name, true
	}

	_, err := Run(context.Background(), "ci compile completo", env)
	require.NoError(t, err)
	assert.Equal(t, "biber", r.passes[1].Tool)
	assert.ElementsMatch(t, []string{"xelatex", "biber"}, checked)
}

func TestHelpMentionsConfiguredEngine(t *testing.T) {
	out, err := Run(context.Background(), "ci help", Env{})
	require.NoError(t, err)
	assert.Contains(t, out, "compile.engine")
}

func TestCompileContinueOnErrorMatchesMakefile(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	if _, err := Run(context.Background(), "ci compile completo", env); err != nil {
		t.Fatal(err)
	}
	// xelatex || true ; bibtex ; xelatex || true ; xelatex
	want := []bool{true, false, true, false}
	for i, p := range r.passes {
		if p.ContinueOnError != want[i] {
			t.Errorf("pass %d (%s): ContinueOnError = %v, want %v", i, p.Tool, p.ContinueOnError, want[i])
		}
	}
}

func TestCompileUpdatesThePreviewExceptSolo(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	_, _ = Run(context.Background(), "ci compile rapido", env)
	if r.started != 1 || r.finished != 1 {
		t.Fatalf("rapido: started=%d finished=%d", r.started, r.finished)
	}
	out, _ := Run(context.Background(), "ci compile solo cap1", env)
	if r.started != 1 || r.finished != 1 {
		t.Fatal("solo writes a separate PDF: it must not refresh the preview")
	}
	if !strings.Contains(out, "tesis_cap1.pdf") {
		t.Errorf("solo must report its PDF, got %q", out)
	}
}

func TestCompileSoloRejectsTeXInjection(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	for _, bad := range []string{`}\immediate\write18{rm`, "../fuera", "a{b}", "-x", `\input{x}`} {
		_, err := Run(context.Background(), "ci compile solo "+bad, env)
		if !errors.Is(err, ErrUsage) || r.passes != nil {
			t.Errorf("chapter %q: err = %v, passes = %v; must be rejected before running", bad, err, r.passes)
		}
	}
}

func TestConfigAutocompile(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	if out, _ := Run(context.Background(), "ci config autocompile", env); !strings.Contains(out, "off") || !strings.Contains(out, "por defecto") {
		t.Fatalf("default must be off: %q", out)
	}
	if out, err := Run(context.Background(), "ci config autocompile on", env); err != nil || !strings.Contains(out, "usuario") {
		t.Fatalf("on: %q, %v", out, err)
	}
	if out, _ := Run(context.Background(), "ci config get compile.auto", env); !strings.Contains(out, "= on") {
		t.Fatalf("get: %q", out)
	}
	// The project layer wins over the user's, and the terminal says so.
	if _, err := Run(context.Background(), "ci config set compile.auto off --project", env); err != nil {
		t.Fatal(err)
	}
	if out, _ := Run(context.Background(), "ci config autocompile on", env); !strings.Contains(out, "⚠") {
		t.Fatalf("a user value hidden by the project must warn: %q", out)
	}
	if out, _ := Run(context.Background(), "ci config unset compile.auto --project", env); !strings.Contains(out, "ahora on") {
		t.Fatalf("unset: %q", out)
	}
	if out, _ := Run(context.Background(), "ci config", env); !strings.Contains(out, "compile.auto") {
		t.Fatalf("list: %q", out)
	}
	for _, bad := range []string{"ci config autocompile maybe", "ci config set nada on", "ci config set compile.auto"} {
		if _, err := Run(context.Background(), bad, env); !errors.Is(err, ErrUsage) {
			t.Errorf("%s: err = %v", bad, err)
		}
	}
}

func TestConfigListKeys(t *testing.T) {
	env, _ := newEnv(t, &recorder{})
	run := func(line string) (string, error) { return Run(context.Background(), line, env) }
	a, b := "https://a.example/index.json", "https://b.example/index.json"
	if out, err := run("ci config add sources " + a); err != nil || !strings.Contains(out, a) {
		t.Fatalf("add: %q, %v", out, err)
	}
	if _, err := run("ci config add templates.sources " + b); err != nil {
		t.Fatal(err)
	}
	out, _ := run("ci config get templates.sources")
	if !strings.Contains(out, a+", "+b) || !strings.Contains(out, "Se guarda en: usuario") || strings.Contains(out, "proyecto (") {
		t.Fatalf("get: %q", out)
	}
	// Only the user layer: --project is refused with an explanation.
	if _, err := run("ci config add templates.sources https://c.example/i.json --project"); !errors.Is(err, ErrUsage) ||
		!strings.Contains(err.Error(), "solo se guarda en tu configuración de usuario") {
		t.Fatalf("--project: %v", err)
	}
	if _, err := run("ci config remove templates.sources " + a); err != nil {
		t.Fatal(err)
	}
	if out, _ := run("ci config remove templates.sources " + b); !strings.Contains(out, "(vacía)") {
		t.Fatalf("removing the last item goes back to the default: %q", out)
	}
	for _, bad := range []string{
		"ci config add templates.sources http://a.example/i.json", // not https
		"ci config remove templates.sources " + a,                 // not in the list
		"ci config add compile.auto on",                           // not a list
		"ci config add templates.sources",                         // no item
	} {
		if _, err := run(bad); !errors.Is(err, ErrUsage) {
			t.Errorf("%s: err = %v", bad, err)
		}
	}
	if out, _ := run("ci config"); !strings.Contains(out, "templates.sources") || !strings.Contains(out, "(vacía)") {
		t.Fatalf("list: %q", out)
	}
}

func TestCompileStreamsWithExpectedPages(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	if err := os.WriteFile(filepath.Join(dir, "tesis.log"), []byte("Output written on tesis.pdf (212 pages, 1 bytes).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	env.Output = compiler.BuildOutput{Log: &log}
	if _, err := Run(context.Background(), "ci compile completo", env); err != nil {
		t.Fatal(err)
	}
	if r.out.Log != &log || r.out.ExpectedPages != 212 {
		t.Fatalf("output = %+v, want the App's writer and 212 pages from tesis.log", r.out)
	}
}

func TestCleanTikzFollowsTheExternalizePrefix(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	require.NoError(t, os.WriteFile(env.Target, []byte("\\documentclass{article}\n\\usetikzlibrary{external}\n"+
		"\\tikzexternalize[prefix=figs/cache-]\n\\begin{document}\n"), 0o644))
	cache := filepath.Join(dir, "figs")
	require.NoError(t, os.MkdirAll(cache, 0o755))
	for _, n := range []string{"cache-fig1.pdf", "cache-fig1.md5", "cache-fig1.log", "cache-fig1.dpth",
		"cache-foto.pdf", "otra.md5", "otra.pdf", "cache-fig1.tex"} {
		require.NoError(t, os.WriteFile(filepath.Join(cache, n), []byte("x"), 0o644))
	}
	out, err := Run(context.Background(), "ci clean tikz", env)
	if err != nil || !strings.Contains(out, "4 archivos") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	// Without its .md5 a PDF is the project's own image; other prefixes and
	// sources are never touched.
	for _, kept := range []string{"cache-foto.pdf", "otra.md5", "otra.pdf", "cache-fig1.tex"} {
		_, err := os.Stat(filepath.Join(cache, kept))
		assert.NoError(t, err, kept)
	}
}

func TestCleanTikzWithoutExternalizeTouchesNothing(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tesis-figure0.md5"), []byte("x"), 0o644))
	out, err := Run(context.Background(), "ci clean tikz", env)
	require.NoError(t, err)
	assert.Contains(t, out, "no usa")
	_, err = os.Stat(filepath.Join(dir, "tesis-figure0.md5"))
	assert.NoError(t, err)
}

func TestCleanTikzDefaultPrefixAndOutsideFolder(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	env.Location.Folder = dir
	require.NoError(t, os.WriteFile(env.Target, []byte("\\tikzexternalize\n\\tikzsetexternalprefix{../fuera/}\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tesis-figure0.md5"), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "tesis-figure0.pdf"), []byte("x"), 0o644))
	out, err := Run(context.Background(), "ci clean tikz", env)
	require.NoError(t, err)
	assert.Contains(t, out, "fuera del proyecto")
	// \tikzsetexternalprefix replaces the default prefix: nothing next to the root.
	_, err = os.Stat(filepath.Join(dir, "tesis-figure0.pdf"))
	assert.NoError(t, err)
}

func TestCompileSoloNeedsAnInclude(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	_, err := Run(context.Background(), "ci compile solo nada", env)
	require.ErrorIs(t, err, ErrUsage)
	assert.Contains(t, err.Error(), "cap1")
	require.NoError(t, os.WriteFile(env.Target, []byte("\\documentclass{article}\n\\input{cap1}\n"), 0o644))
	_, err = Run(context.Background(), "ci compile solo cap1", env)
	require.Error(t, err)
	assert.Contains(t, err.Error(), `\include`)
	assert.Empty(t, r.passes)
}

func TestCleanAllRemovesLeftovers(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	for _, n := range []string{"tesis.bbl", "tesis.xdv", "tesis.tex", "bib/refs.bib"} {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, n)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, err := Run(context.Background(), "ci clean all", env)
	if err != nil || !strings.Contains(out, "2 archivos") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if got := tools(r.passes); len(got) != 1 || got[0] != "latexmk -C tesis.tex" {
		t.Fatalf("passes = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "tesis.tex")); err != nil {
		t.Fatal("the source must never be deleted")
	}
}

// Without a .bib, the .bbl is the only copy of the bibliography (arXiv).
func TestCleanAllKeepsTheBblWithoutBib(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	for _, n := range []string{"tesis.bbl", "tesis.xdv", "tesis.tex"} {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := Run(context.Background(), "ci clean all", env); err != nil || !strings.Contains(out, "1 archivos") {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tesis.bbl")); err != nil {
		t.Fatal("the .bbl must survive when the project has no .bib")
	}
}

func TestHelpAndErrors(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	if out, err := Run(context.Background(), "ci", env); err != nil || !strings.Contains(out, "ci compile completo") {
		t.Fatalf("help: %q, %v", out, err)
	}
	// Project-specific tools (e.g. a bibliography check) will come from plugins.
	if _, err := Run(context.Background(), "ci check bib", env); !errors.Is(err, ErrUsage) {
		t.Errorf("ci check was removed: err = %v", err)
	}
	if _, err := Run(context.Background(), "ci volar", env); !errors.Is(err, ErrUsage) {
		t.Errorf("unknown: err = %v", err)
	}
	env.Target = ""
	if _, err := Run(context.Background(), "ci compile rapido", env); err == nil {
		t.Error("without a document compile must fail")
	}
}

func TestTrustCommands(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	trust := &fakeTrust{info: core.TrustInfo{
		Folder: "/p", Status: core.TrustUntrusted, RCFiles: []string{".latexmkrc"}, CurrentHash: "abc",
	}}
	env.Trust = trust

	out, err := Run(context.Background(), "ci trust status", env)
	require.NoError(t, err)
	assert.Contains(t, out, "sin confianza")
	assert.Contains(t, out, "Hash actual:   abc")
	assert.Contains(t, out, "shasum", "explains why the hash differs from shasum")
	assert.Contains(t, out, "Hash confiado: (ninguno)")

	out, err = Run(context.Background(), "ci trust add", env)
	require.NoError(t, err)
	assert.Contains(t, out, "✓ Confías")
	assert.Contains(t, out, "Hash confiado: abc")

	trust.info.CurrentHash = "def" // the file changed after trusting it
	trust.info.Status = core.TrustUntrusted
	out, _ = Run(context.Background(), "ci trust", env)
	assert.Contains(t, out, "≠ actual")

	out, err = Run(context.Background(), "ci trust remove", env)
	require.NoError(t, err)
	assert.Contains(t, out, "restringida")

	_, err = Run(context.Background(), "ci trust otra", env)
	assert.ErrorIs(t, err, ErrUsage)
	env.Trust = nil
	_, err = Run(context.Background(), "ci trust", env)
	assert.Error(t, err)
}

func TestCleanAllHonoursTheTrust(t *testing.T) {
	r := &recorder{}
	env, _ := newEnv(t, r)
	env.LatexmkRCArgs = []string{"-norc"}
	_, err := Run(context.Background(), "ci clean all", env)
	require.NoError(t, err)
	require.Len(t, r.passes, 1)
	assert.Equal(t, []string{"-norc", "-C", "tesis.tex"}, r.passes[0].Args)
}

func TestBibliographyToolAfterPass(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "main")
	old := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	write := func(name, body string, mod time.Time) {
		t.Helper()
		p := filepath.Join(dir, name)
		require.NoError(t, os.WriteFile(p, []byte(body), 0o644))
		require.NoError(t, os.Chtimes(p, mod, mod))
	}

	// biblatex loaded from \input{preambulo}: the main preamble says nothing,
	// there was no .bcf and the first pass wrote one → Biber (S1 review finding).
	write("main.bcf", "<bcf/>", old.Add(time.Hour))
	assert.Equal(t, "biber", bibliographyToolAfterPass(`\documentclass{article}\input{preambulo}`, base, time.Time{}))

	// The first pass rewrote an existing .bcf → Biber.
	assert.Equal(t, "biber", bibliographyToolAfterPass("", base, old))

	// The .bcf is the same as before the build (stale) → it no longer counts.
	assert.Equal(t, "bibtex", bibliographyToolAfterPass("", base, old.Add(time.Hour)))

	// \bibdata in the .aux means BibTeX, even next to a fresh .bcf.
	write("main.aux", `\bibstyle{plain}\bibdata{refs}`, old.Add(time.Hour))
	assert.Equal(t, "bibtex", bibliographyToolAfterPass("", base, time.Time{}))

	// A decisive main preamble still wins.
	assert.Equal(t, "biber", bibliographyToolAfterPass(`\usepackage[backend=biber]{biblatex}`, base, time.Time{}))
}

func TestCompileEnginePrecedence(t *testing.T) {
	cases := []struct {
		name, directive, value string
		scope                  config.Scope
		want                   string
	}{
		{"project overrides magic", "% !TEX program = pdflatex", "lualatex", config.ScopeProject, "lualatex"},
		{"magic overrides user", "% !TEX program = pdflatex", "lualatex", config.ScopeUser, "pdflatex"},
		{"invalid magic ignored", "% !TEX program = unsafe", "lualatex", config.ScopeUser, "lualatex"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, command := range []string{"rapido", "borrador", "completo", "solo chapter"} {
				r := &recorder{}
				env, _ := newEnv(t, r)
				env.Config = listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: tc.value, Scope: tc.scope}}
				require.NoError(t, os.WriteFile(env.Target, []byte(tc.directive+"\n\\begin{document}\n\\include{chapter}\n"), 0o644))
				_, err := Run(context.Background(), "ci compile "+command, env)
				require.NoError(t, err)
				for _, pass := range r.passes {
					if pass.Tool != "bibtex" && pass.Tool != "biber" {
						assert.Equal(t, tc.want, pass.Tool, command)
					}
				}
			}
		})
	}
}

func TestStatusEngineSource(t *testing.T) {
	for _, tc := range []struct {
		name, directive, value, want string
		scope                        config.Scope
	}{
		{"project", "% !TEX program = pdflatex", "lualatex", "lualatex (proyecto)", config.ScopeProject},
		{"magic", "% !TEX program = pdflatex", "lualatex", "pdflatex (comentario % !TEX program)", config.ScopeUser},
		{"user", "", "lualatex", "lualatex (usuario)", config.ScopeUser},
		{"default", "", "xelatex", "xelatex (por defecto)", config.ScopeDefault},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, dir := newEnv(t, &recorder{})
			env.Location = core.ProjectLocation{Kind: core.LocationRepository, Folder: dir}
			env.Config = listedConfig{{Key: config.Key{ID: config.CompileEngine}, Value: tc.value, Scope: tc.scope}}
			require.NoError(t, os.WriteFile(env.Target, []byte(tc.directive), 0o644))
			out, err := Run(context.Background(), "ci status", env)
			require.NoError(t, err)
			assert.Contains(t, out, tc.want)
		})
	}
}

func TestCount(t *testing.T) {
	env, dir := newEnv(t, &recorder{})
	env.Location = core.ProjectLocation{Folder: dir}
	require.NoError(t, os.WriteFile(env.Target, []byte("\\begin{document}\nHola mundo. \\input{capitulo}\n\\end{document}\n"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "capitulo.tex"), []byte("Otras tres palabras."), 0o644))
	out, err := Run(context.Background(), "ci count", env)
	require.NoError(t, err)
	assert.Contains(t, out, "5 palabras en 2 archivos")
	out, err = Run(context.Background(), "ci count", Env{})
	require.NoError(t, err)
	assert.Contains(t, out, "No hay documento")
	_, err = Run(context.Background(), "ci count extra", env)
	require.ErrorIs(t, err, ErrUsage)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = Run(ctx, "ci count", env)
	require.Error(t, err)
}

func TestGroupedNumber(t *testing.T) {
	assert.Equal(t, "12 345 678", groupedNumber(12345678))
	assert.Equal(t, "0", groupedNumber(0))
}

// The target's stem goes into TeX code and the command line: a name that
// would be an option or TeX syntax is refused before running anything.
func TestTargetRejectsUnsafeNames(t *testing.T) {
	for _, name := range []string{"-shell-escape.tex", "a}b.tex", "50%.tex", "x#.tex"} {
		if _, _, err := target(Env{Target: filepath.Join(t.TempDir(), name)}); err == nil {
			t.Errorf("target(%q) accepted", name)
		}
	}
	if _, stem, err := target(Env{Target: filepath.Join(t.TempDir(), "Mi-tesis.tex")}); err != nil || stem != "Mi-tesis" {
		t.Fatalf("stem = %q, err = %v", stem, err)
	}
}

// With no prefix every .md5 next to the document matches: only a pair with
// TikZ's .dpth is a figure (datos.md5 + datos.pdf are the project's).
func TestCleanTikzEmptyPrefixNeedsTheDepthFile(t *testing.T) {
	r := &recorder{}
	env, dir := newEnv(t, r)
	require.NoError(t, os.WriteFile(env.Target, []byte("\\tikzexternalize\n"), 0o644))
	for _, n := range []string{"tesis-figure0.md5", "tesis-figure0.pdf", "tesis-figure0.dpth", "datos.md5", "datos.pdf"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644))
	}
	out, err := Run(context.Background(), "ci clean tikz", env)
	require.NoError(t, err)
	assert.Contains(t, out, "3 archivos")
	for _, kept := range []string{"datos.md5", "datos.pdf"} {
		_, err := os.Stat(filepath.Join(dir, kept))
		assert.NoError(t, err, kept)
	}
}
