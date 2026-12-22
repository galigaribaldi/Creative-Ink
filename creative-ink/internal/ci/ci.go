// Package ci implements the reserved `ci` (Creative Ink) commands of the
// hybrid terminal: native Go replacements for the project's Makefile
// targets (compile variants, cleaning) and app settings. They never
// go through a system shell and do not need `make` to be installed.
//
// It has no Wails dependency: the App injects what it needs through Env.
package ci

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"creative-ink/internal/compiler"
	"creative-ink/internal/config"
	"creative-ink/internal/core"
	"creative-ink/internal/system"
)

// tikzCacheDir is the TikZ externalization cache of the project (Makefile
// `tikz-clean`), relative to the main document's folder.
var tikzCacheDir = filepath.Join("Figures", "TiKz_Libraries", "externalized")

// tikzCachePatterns are the files `ci clean tikz` deletes there.
var tikzCachePatterns = []string{"*.pdf", "*.md5", "*.log", "*.dpth"}

// leftoverExts are removed by `ci clean all` after `latexmk -C`, which does
// not know about them (Makefile `limpiar-todo`).
var leftoverExts = []string{".brf", ".run.xml", ".idx", ".ilg", ".ind", ".blg", ".bbl", ".xdv"}

// chapterPattern restricts `ci compile solo <capítulo>`: the value is spliced
// into TeX code (\def\SoloCapitulo{…}) and into -jobname, so braces,
// backslashes, spaces and `..` are rejected.
var chapterPattern = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_./-]*$`)

// ErrUsage marks a malformed `ci` command; the message explains the usage.
var ErrUsage = errors.New("uso incorrecto")

// Env is what the handler needs from the App.
type Env struct {
	// Target is the absolute path of the document to build: the project's
	// main file, or the active .tex ("" if none).
	Target string
	// Config is the configuration service (nil = `ci config` unavailable).
	Config ConfigService
	// Trust manages the trust of the folder latexmk runs in (nil = `ci
	// trust` unavailable). See docs/MAP.md §4.6, step 3.
	Trust TrustService
	// LatexmkRCArgs go before any latexmk arguments ("-norc -r …" when
	// the folder's .latexmkrc is not trusted; nil otherwise).
	LatexmkRCArgs []string
	// NoShellEscape adds -no-shell-escape to every engine pass of `ci
	// compile` (projects created from a catalog template, docs/MAP.md §4.8).
	NoShellEscape bool
	// BuildStarted / BuildFinished let the App keep the preview in sync
	// (compile:started / compile:finished). On success (err == nil)
	// BuildFinished runs under the compile lock, right after the build wrote
	// Target's PDF; on failure it receives the error and the report.
	BuildStarted  func()
	BuildFinished func(duration time.Duration, err error, report string)
	// Output receives the full output and the progress of builds while
	// they run (the App spools it and emits terminal:progress). The zero
	// value discards them.
	Output compiler.BuildOutput

	// GuideDir is where `ci guide` writes and compiles the guide
	// (<UserConfigDir>/creative-ink/guide; "" = unavailable).
	GuideDir string
	// ShowGuide asks the App to show the compiled guide in the preview.
	ShowGuide func(pdf string) error
	// OpenTerminal opens the OS's own terminal in the open folder and
	// returns its name (nil = `ci terminal` unavailable).
	OpenTerminal func() (string, error)
	// Location is where the open folder lives (zero Kind = no project),
	// for `ci status`.
	Location core.ProjectLocation

	// Overridable in tests.
	runPasses    func(ctx context.Context, workdir string, passes []compiler.Pass, after func() string, out compiler.BuildOutput) (string, error)
	compileGuide func(ctx context.Context, workdir, filename string) (string, error)
	findBinary   func(name string) (string, bool)
}

// TrustService is the trust of the compile target's folder.
type TrustService interface {
	Status() (core.TrustInfo, error)
	Trust() (core.TrustInfo, error)   // trust the current rc files
	Untrust() (core.TrustInfo, error) // restrict: always -norc
}

// ConfigService is the configuration service as the App exposes it.
type ConfigService interface {
	// List resolves every key (effective value and the layer it comes from).
	List() []config.Entry
	// Set writes value to scope ("" removes the scope's value) and returns
	// the key's new effective entry, which may come from another layer.
	Set(key, value string, scope config.Scope) (config.Entry, error)
}

// IsCommand reports whether a terminal line is a reserved `ci` command
// (first argument "ci", falling back to the first word on a syntax error).
func IsCommand(line string) bool {
	args, err := splitArgs(line)
	if err != nil {
		args = strings.Fields(line)
	}
	return len(args) > 0 && args[0] == "ci"
}

// ── config ─────────────────────────────────────────────────────────────────

const configUsage = `ci config [list]
  ci config get <clave>
  ci config set <clave> <valor> [--project]
  ci config unset <clave> [--project]
  ci config add|remove <clave> <valor> [--project]   (claves de tipo lista)
  ci config <clave> [valor] [--project]     (p. ej. ci config autocompile on)`

func runConfig(args []string, env Env) (string, error) {
	if env.Config == nil {
		return "", errors.New("la configuración no está disponible")
	}
	scope := config.ScopeUser
	var rest []string
	for _, a := range args {
		switch a {
		case "--project", "--proyecto":
			scope = config.ScopeProject
		case "--user", "--usuario":
			scope = config.ScopeUser
		default:
			rest = append(rest, a)
		}
	}

	switch {
	case len(rest) == 0 || (rest[0] == "list" && len(rest) == 1):
		return listConfig(env.Config.List()), nil
	case rest[0] == "get" && len(rest) == 2:
		return getConfig(env, rest[1])
	case rest[0] == "set" && len(rest) == 3:
		return setConfig(env, rest[1], rest[2], scope)
	case rest[0] == "unset" && len(rest) == 2:
		return setConfig(env, rest[1], "", scope)
	case (rest[0] == "add" || rest[0] == "remove") && len(rest) == 3:
		return changeListConfig(env, rest[1], rest[2], scope, rest[0] == "add")
	case !slices.Contains([]string{"get", "set", "unset", "list", "add", "remove"}, rest[0]) && len(rest) <= 2:
		if len(rest) == 1 {
			return getConfig(env, rest[0])
		}
		return setConfig(env, rest[0], rest[1], scope)
	}
	return "", usage("%s", configUsage)
}

func listConfig(entries []config.Entry) string {
	var b strings.Builder
	for _, e := range entries {
		fmt.Fprintf(&b, "%-17s = %-8s (%s)  %s\n", e.ID, config.Format(e.Value), scopeLabel(e.Scope), e.Description)
	}
	b.WriteString("\nCambiar: ci config set <clave> <valor> [--project] · Quitar: ci config unset <clave> [--project]\n")
	b.WriteString("Listas: ci config add|remove <clave> <valor> · Detalle y valores permitidos: ci config get <clave>\n")
	return b.String()
}

func getConfig(env Env, name string) (string, error) {
	k, err := config.Lookup(name)
	if err != nil {
		return "", usage("%v", err)
	}
	e, ok := effective(env, k)
	if !ok {
		return "", usage("clave %q", name)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s = %s (%s)\n  %s\n", e.ID, config.Format(e.Value), scopeLabel(e.Scope), e.Description)
	if len(e.Values) > 0 {
		fmt.Fprintf(&b, "  Valores: %s\n", strings.Join(e.Values, " | "))
	}
	layers := make([]string, 0, len(e.Scopes))
	for _, s := range e.Scopes {
		layers = append(layers, scopeName(s))
	}
	fmt.Fprintf(&b, "  Se guarda en: %s\n", strings.Join(layers, " o "))
	return b.String(), nil
}

// effective is the key's entry as the service resolves it now.
func effective(env Env, k config.Key) (config.Entry, bool) {
	for _, e := range env.Config.List() {
		if e.ID == k.ID {
			return e, true
		}
	}
	return config.Entry{}, false
}

// changeListConfig adds an item to a list key, or removes it, in scope.
// The current list is the effective one, so it must come from that layer
// (or be the default): adding to the user layer what the project sets
// would silently copy the project's list.
func changeListConfig(env Env, name, item string, scope config.Scope, add bool) (string, error) {
	k, err := config.Lookup(name)
	if err != nil {
		return "", usage("%v", err)
	}
	if !k.Allows(scope) {
		_, _, err := config.Prepare(k.ID, "", scope) // the scope error, worded once
		return "", usage("%v", err)
	}
	e, ok := effective(env, k)
	if !ok {
		return "", usage("clave %q", name)
	}
	if e.Scope != scope && e.Scope != config.ScopeDefault {
		return "", usage("%s sale ahora de %s; cámbiala ahí (o quita ese valor con ci config unset %s)", k.ID, scopeLabel(e.Scope), k.ID)
	}
	current, _ := e.Value.([]string)
	next, err := k.WithItem(current, item, add)
	if err != nil {
		return "", usage("%v", err)
	}
	return setConfig(env, k.ID, strings.Join(next, ","), scope) // empty → unset: back to the default
}

func setConfig(env Env, name, value string, scope config.Scope) (string, error) {
	e, err := env.Config.Set(name, value, scope)
	switch {
	case errors.Is(err, config.ErrUnknownKey), errors.Is(err, config.ErrValue), errors.Is(err, config.ErrScope):
		return "", usage("%v", err)
	case err != nil:
		return "", err
	}
	var b strings.Builder
	if value == "" {
		fmt.Fprintf(&b, "✓ %s: se quitó el valor de %s → ahora %s (%s)\n", e.ID, scopeLabel(scope), config.Format(e.Value), scopeLabel(e.Scope))
	} else {
		fmt.Fprintf(&b, "✓ %s = %s (%s)\n", e.ID, value, scopeLabel(scope))
	}
	if scope == config.ScopeUser && e.Scope == config.ScopeProject {
		fmt.Fprintf(&b, "⚠ El proyecto la fija en %s y manda sobre tu valor de usuario. Para usar el tuyo: ci config unset %s --project\n",
			config.Format(e.Value), e.ID)
	}
	return b.String(), nil
}

// scopeName is a layer in a sentence ("tu configuración de usuario").
func scopeName(s config.Scope) string {
	switch s {
	case config.ScopeUser:
		return "usuario (settings.json)"
	case config.ScopeProject:
		return "proyecto (.creative-ink-meta, con --project)"
	}
	return string(s)
}

func scopeLabel(s config.Scope) string {
	switch s {
	case config.ScopeUser:
		return "usuario · settings.json"
	case config.ScopeProject:
		return "proyecto · .creative-ink-meta"
	}
	return "por defecto"
}

// ── trust ──────────────────────────────────────────────────────────────────

func runTrust(args []string, env Env) (string, error) {
	if env.Trust == nil {
		return "", errors.New("la confianza no está disponible: abre un proyecto")
	}
	var (
		info core.TrustInfo
		err  error
		note string
	)
	switch {
	case len(args) == 0 || (len(args) == 1 && args[0] == "status"):
		info, err = env.Trust.Status()
	case len(args) == 1 && args[0] == "add":
		info, err = env.Trust.Trust()
		note = "✓ Confías en la configuración de latexmk de esta carpeta: se compila con ella.\n"
		if err == nil && len(info.RCFiles) == 0 {
			note = "No hay .latexmkrc ni latexmkrc en esta carpeta: no hay nada que confiar.\n"
		}
	case len(args) == 1 && args[0] == "remove":
		info, err = env.Trust.Untrust()
		note = "✓ Carpeta restringida: latexmk se ejecuta con -norc (sin su .latexmkrc) y no se volverá a preguntar.\n"
	default:
		return "", usage("ci trust [status|add|remove]")
	}
	if err != nil {
		return "", err
	}
	return note + formatTrust(info), nil
}

func formatTrust(info core.TrustInfo) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Carpeta:  %s\n", info.Folder)
	if len(info.RCFiles) == 0 {
		b.WriteString("Estado:   de confianza (no hay .latexmkrc: ningún código del proyecto se ejecuta)\n")
		return b.String()
	}
	switch info.Status {
	case core.TrustTrusted:
		b.WriteString("Estado:   de confianza: latexmk usa su configuración\n")
	case core.TrustRestricted:
		b.WriteString("Estado:   restringida por ti: latexmk se ejecuta con -norc\n")
	default:
		b.WriteString("Estado:   sin confianza: latexmk se ejecuta con -norc (ci trust add para confiar)\n")
	}
	fmt.Fprintf(&b, "Archivos: %s\n", strings.Join(info.RCFiles, ", "))
	fmt.Fprintf(&b, "Hash actual:   %s\n", info.CurrentHash)
	trusted := info.TrustedHash
	if trusted == "" {
		trusted = "(ninguno)"
	} else if trusted != info.CurrentHash {
		trusted += "  ≠ actual: el archivo cambió desde que confiaste"
	}
	fmt.Fprintf(&b, "Hash confiado: %s\n", trusted)
	return b.String()
}

// ── compile ────────────────────────────────────────────────────────────────

func runCompile(ctx context.Context, args []string, env Env) (string, error) {
	if len(args) == 0 {
		return "", usage("ci compile <rapido|borrador|completo|solo <capítulo>>")
	}
	dir, stem, err := target(env)
	if err != nil {
		return "", err
	}
	texFile := stem + ".tex"
	engine := configuredEngine(env.Config)
	// -synctex=1 keeps PDF ↔ source navigation working after a manual build.
	texPass := func(continueOnError bool, extra ...string) compiler.Pass {
		args := []string{"-interaction=nonstopmode", "-synctex=1"}
		if env.NoShellEscape {
			args = append(args, "-no-shell-escape")
		}
		return compiler.Pass{
			Tool:            engine,
			Args:            append(args, extra...),
			ContinueOnError: continueOnError,
		}
	}

	var passes []compiler.Pass
	updatesPreview := true // the build writes <stem>.pdf, the PDF the preview shows
	resultPDF := stem + ".pdf"

	switch args[0] {
	case "rapido":
		// Makefile `rapido`: one TeX pass (minor changes, no bibliography).
		passes = []compiler.Pass{texPass(false, texFile)}
	case "borrador":
		// Makefile `borrador`: two passes with \borrador defined (the preamble
		// draws figures as empty boxes). Only works if the document checks it.
		code := `\def\borrador{}\input{` + stem + `}`
		passes = []compiler.Pass{texPass(true, code), texPass(false, code)}
	case "completo":
		// Makefile `pdf`: TeX → bibliography → TeX → TeX. biblatex
		// uses Biber by default; an existing .bcf also identifies a Biber build.
		// The guess (from the main file and an old .bcf) only serves
		// requireTools; the real choice is made after the first pass, which
		// also sees a preamble loaded with \input.
		preamble := readPreamble(filepath.Join(dir, texFile))
		before := modTime(filepath.Join(dir, stem+".bcf"))
		bibliography := bibliographyTool(preamble, fileExists(filepath.Join(dir, stem+".bcf")))
		passes = []compiler.Pass{
			texPass(true, texFile),
			{Tool: bibliography, Args: []string{stem}, ResolveTool: func() string {
				return bibliographyToolAfterPass(preamble, filepath.Join(dir, stem), before)
			}},
			texPass(true, texFile),
			texPass(false, texFile),
		}
	case "solo":
		if len(args) != 2 {
			return "", usage("ci compile solo <capítulo>   (p. ej. 6-Analisis-SocioEspacial/1-Analisis)")
		}
		chapter := args[1]
		if !chapterPattern.MatchString(chapter) || strings.Contains(chapter, "..") {
			return "", usage("capítulo inválido %q: solo letras, números, '.', '_', '-' y '/'", chapter)
		}
		// Makefile `solo` compiles over <stem>.pdf and then renames it, which
		// deletes the full PDF. -jobname writes tesis_<capítulo>.pdf (and its
		// own .aux) instead, leaving the full document untouched.
		job := stem + "_" + chapterName(chapter)
		code := `\def\SoloCapitulo{` + chapter + `}\input{` + stem + `}`
		passes = []compiler.Pass{
			texPass(true, "-jobname="+job, code),
			texPass(false, "-jobname="+job, code),
		}
		updatesPreview = false
		resultPDF = job + ".pdf"
	default:
		return "", usage("ci compile <rapido|borrador|completo|solo <capítulo>>")
	}
	if env.findBinary == nil {
		env.findBinary = system.FindBinary
	}
	if err := requireTools(env.findBinary, passes); err != nil {
		return "", err
	}

	if updatesPreview && env.BuildStarted != nil {
		env.BuildStarted()
	}
	out := env.Output
	// "página 143 de 212": the previous build of the same job knows the total.
	out.ExpectedPages = compiler.PagesFromLog(filepath.Join(dir, strings.TrimSuffix(resultPDF, ".pdf")+".log"))
	start := time.Now()
	report, err := env.runPasses(ctx, dir, passes, func() string {
		if updatesPreview && env.BuildFinished != nil {
			env.BuildFinished(time.Since(start), nil, "")
		}
		return fmt.Sprintf("→ PDF: %s (%.1f s en total)\n", resultPDF, time.Since(start).Seconds())
	}, out)
	// A failed build must end the "compiling" state in the UI too.
	if err != nil && updatesPreview && env.BuildFinished != nil {
		env.BuildFinished(time.Since(start), err, report)
	}
	return report, err
}

const defaultCompileEngine = "xelatex"

// configuredEngine returns the effective compile.engine value. Config may be
// unavailable during startup or supplied by an older caller, so the terminal
// keeps the product default and never passes an unchecked value to os/exec.
func configuredEngine(service ConfigService) string {
	if service != nil {
		for _, entry := range service.List() {
			if entry.ID == config.CompileEngine {
				if engine, ok := entry.Value.(string); ok && slices.Contains([]string{"xelatex", "pdflatex", "lualatex"}, engine) {
					return engine
				}
				break
			}
		}
	}
	return defaultCompileEngine
}

// requireTools resolves every tool before the first pass. Otherwise a missing
// bibliography program would be discovered only after TeX had changed .aux.
func requireTools(find func(string) (string, bool), passes []compiler.Pass) error {
	seen := make(map[string]bool)
	for _, pass := range passes {
		if seen[pass.Tool] {
			continue
		}
		seen[pass.Tool] = true
		if _, ok := find(pass.Tool); !ok {
			return fmt.Errorf("%s no está instalado o no está en el PATH", pass.Tool)
		}
	}
	return nil
}

type bibliographyBackend uint8

const (
	backendUnknown bibliographyBackend = iota
	backendBibTeX
	backendBiber
)

var usepackagePattern = regexp.MustCompile(`(?is)\\usepackage\s*(?:\[([^]]*)\])?\s*\{([^}]*)\}`)

// bibliographyTool chooses the program for a complete build from the TeX
// preamble. biblatex defaults to Biber; an explicit backend=bibtex wins over a
// stale .bcf. With no decisive package declaration, .bcf is Biber's signal.
func bibliographyTool(preamble string, hasBCF bool) string {
	switch bibliographyBackendFromPreamble(preamble) {
	case backendBibTeX:
		return "bibtex"
	case backendBiber:
		return "biber"
	default:
		if hasBCF {
			return "biber"
		}
		return "bibtex"
	}
}

// bibliographyToolAfterPass chooses the program once the first TeX pass ran:
// a decisive main preamble still wins; otherwise \bibdata in <base>.aux means
// BibTeX (classic bibliographies and biblatex with backend=bibtex), and a .bcf
// that the first pass created or rewrote (its ModTime differs from before, the
// value read before the build; zero if it did not exist) means Biber. A stale
// .bcf no longer counts. Comparing with the previous ModTime instead of the
// clock also works on file systems with a coarse timestamp (FAT, HFS+: 1 s).
func bibliographyToolAfterPass(preamble, base string, before time.Time) string {
	switch bibliographyBackendFromPreamble(preamble) {
	case backendBibTeX:
		return "bibtex"
	case backendBiber:
		return "biber"
	}
	if aux, err := os.ReadFile(base + ".aux"); err == nil && strings.Contains(string(aux), `\bibdata{`) {
		return "bibtex"
	}
	if info, err := os.Stat(base + ".bcf"); err == nil && (before.IsZero() || !info.ModTime().Equal(before)) {
		return "biber"
	}
	return "bibtex"
}

// modTime is the ModTime of path, or the zero time if it cannot be read.
func modTime(path string) time.Time {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// bibliographyBackendFromPreamble is pure so package detection can be tested
// without TeX. Comments are removed first; escaped percent signs stay intact.
func bibliographyBackendFromPreamble(text string) bibliographyBackend {
	preamble := stripTeXComments(text)
	if i := strings.Index(preamble, `\begin{document}`); i >= 0 {
		preamble = preamble[:i]
	}
	for _, match := range usepackagePattern.FindAllStringSubmatch(preamble, -1) {
		packages := strings.Split(strings.ToLower(match[2]), ",")
		for _, pkg := range packages {
			if strings.TrimSpace(pkg) != "biblatex" {
				continue
			}
			for _, option := range strings.Split(strings.ToLower(match[1]), ",") {
				parts := strings.SplitN(option, "=", 2)
				if len(parts) == 2 && strings.TrimSpace(parts[0]) == "backend" {
					switch strings.TrimSpace(parts[1]) {
					case "bibtex", "bibtex8":
						return backendBibTeX
					case "biber":
						return backendBiber
					}
				}
			}
			return backendBiber
		}
	}
	return backendUnknown
}

func stripTeXComments(text string) string {
	var b strings.Builder
	backslashes := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c == '%' && backslashes%2 == 0 {
			for i < len(text) && text[i] != '\n' {
				i++
			}
			if i < len(text) {
				b.WriteByte('\n')
			}
			backslashes = 0
			continue
		}
		b.WriteByte(c)
		if c == '\\' {
			backslashes++
		} else {
			backslashes = 0
		}
	}
	return b.String()
}

func readPreamble(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// chapterName mirrors the Makefile's `dirname $(CAP)`: the chapter folder
// ("6-Analisis-SocioEspacial/1-Analisis" → "6-Analisis-SocioEspacial"), or
// the name itself when there is no folder.
func chapterName(chapter string) string {
	chapter = strings.Trim(chapter, "/")
	if i := strings.Index(chapter, "/"); i > 0 {
		return chapter[:i]
	}
	return chapter
}

// ── clean ──────────────────────────────────────────────────────────────────

func runClean(ctx context.Context, args []string, env Env) (string, error) {
	if len(args) != 1 {
		return "", usage("ci clean <tikz|all>")
	}
	dir, stem, err := target(env)
	if err != nil {
		return "", err
	}
	switch args[0] {
	case "tikz":
		var report string
		compiler.WithCompileLock(func() { report = cleanTikz(dir) })
		return report, nil
	case "all":
		// Makefile `limpiar-todo`: latexmk -C (keeps going if it fails), then
		// the leftovers latexmk does not know about. Deletes the PDF too.
		// latexmk reads the folder's .latexmkrc: -norc when it is not trusted.
		latexmkArgs := append(append([]string{}, env.LatexmkRCArgs...), "-C", stem+".tex")
		passes := []compiler.Pass{{Tool: "latexmk", Args: latexmkArgs, ContinueOnError: true}}
		return env.runPasses(ctx, dir, passes, func() string {
			removed := 0
			for _, ext := range leftoverExts {
				if os.Remove(filepath.Join(dir, stem+ext)) == nil {
					removed++
				}
			}
			return fmt.Sprintf("✓ %d archivos auxiliares adicionales eliminados\n", removed)
		}, env.Output)
	}
	return "", usage("ci clean <tikz|all>")
}

func cleanTikz(dir string) string {
	cache := filepath.Join(dir, tikzCacheDir)
	if info, err := os.Stat(cache); err != nil || !info.IsDir() {
		return fmt.Sprintf("No hay caché TikZ en %s\n", tikzCacheDir)
	}
	removed := 0
	for _, pattern := range tikzCachePatterns {
		matches, _ := filepath.Glob(filepath.Join(cache, pattern))
		for _, m := range matches {
			if os.Remove(m) == nil {
				removed++
			}
		}
	}
	return fmt.Sprintf("✓ %d archivos de la caché TikZ eliminados. La próxima compilación los regenera.\n", removed)
}

// ── helpers ────────────────────────────────────────────────────────────────

// target splits Env.Target into its folder and file stem.
func target(env Env) (dir, stem string, err error) {
	if env.Target == "" {
		return "", "", errors.New("no hay documento: abre un .tex o marca el archivo principal (★)")
	}
	return filepath.Dir(env.Target), strings.TrimSuffix(filepath.Base(env.Target), filepath.Ext(env.Target)), nil
}

func usage(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrUsage, fmt.Sprintf(format, a...))
}
