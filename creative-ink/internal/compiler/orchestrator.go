// Package compiler runs the LaTeX toolchain (latexmk) on documents.
//
// It must not import Wails; App translates results for the frontend.
package compiler

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"creative-ink/internal/system"
)

const (
	// compileTimeout bounds a single latexmk run (it can loop on bad input).
	compileTimeout = 60 * time.Second
	// maxLogBytes caps the log sent through IPC; the tail is what matters.
	maxLogBytes = 32 * 1024
	// errorContextLines is how many lines after a "! ..." TeX error are kept
	// when no "l.<n>" source reference is found.
	errorContextLines = 6
)

// ErrLatexmkNotFound is returned when latexmk is not installed.
var ErrLatexmkNotFound = errors.New("latexmk no está instalado o no se encuentra en el PATH")

// compileSem serialises runs: two latexmk in the same dir corrupt aux files.
// A channel instead of a mutex so that waiting for it can be cancelled (a
// cancelled build must not sit behind a 10-minute `ci compile`).
var compileSem = make(chan struct{}, 1)

// lockCompile waits for the compile lock or for ctx; unlock must be called
// only when err is nil.
func lockCompile(ctx context.Context) error {
	select {
	case compileSem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func unlockCompile() { <-compileSem }

// CompileLaTeX compiles without external cancellation (see CompileLaTeXContext).
func CompileLaTeX(workdir string, filename string) (string, error) {
	return CompileLaTeXContext(context.Background(), workdir, filename)
}

// CompileLaTeXContext runs
//
//	latexmk -xelatex -interaction=nonstopmode -halt-on-error -synctex=1 <filename>
//
// inside workdir. -synctex=1 writes <doc>.synctex.gz, needed for SyncTeX
// (PDF ↔ source navigation, see synctex.go). Cancelling ctx (e.g. on app shutdown) kills latexmk.
// On success it returns a short message. On failure it returns the relevant
// log (TeX errors first, then the output tail) and a non-nil error.
func CompileLaTeXContext(parent context.Context, workdir string, filename string) (string, error) {
	return compileLaTeXContext(parent, workdir, filename, system.FindBinary)
}

// compileLaTeXContext accepts the binary lookup so tests can prove a missing
// engine is rejected before latexmk is launched.
func compileLaTeXContext(parent context.Context, workdir string, filename string, findBinary func(string) (string, bool)) (string, error) {
	if err := validateFilename(filename); err != nil {
		return "", err
	}
	// Lock first, then read the options: the trust decision (-norc) must be
	// taken after waiting for another build (a `ci compile` can hold the lock
	// for minutes, long enough for a git pull to change the .latexmkrc).
	if err := lockCompile(parent); err != nil {
		return "", fmt.Errorf("compilación cancelada: %w", err)
	}
	defer unlockCompile()

	opts := CompileOptionsFrom(parent)
	args, engine, err := latexmkArgs(filename, opts)
	if err != nil {
		return "", err
	}
	if _, ok := findBinary(engine); !ok {
		return "", fmt.Errorf("el motor %s no está instalado; instálalo o elige otro con `ci config set engine <motor>`", engine)
	}

	latexmk, ok := findBinary("latexmk")
	if !ok {
		return "", ErrLatexmkNotFound
	}

	ctx, cancel := context.WithTimeout(parent, compileTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, latexmk, args...)
	cmd.Dir = workdir
	// latexmk invokes xelatex/biber by name. A GUI app launched from Finder
	// lacks /Library/TeX/texbin on PATH, so prepend the dir where latexmk lives.
	cmd.Env = append(os.Environ(),
		"PATH="+filepath.Dir(latexmk)+string(os.PathListSeparator)+os.Getenv("PATH"))
	// Cancelling (the Scheduler's bounded cancellation, app shutdown) or the
	// timeout kills latexmk AND its xelatex/biber children: a surviving
	// xelatex would keep writing the .aux that the next run reads.
	system.KillTreeOnCancel(cmd)
	// Kill-and-wait bound for the pipes.
	cmd.WaitDelay = 2 * time.Second

	// Stdout and Stderr share one buffer to keep their original interleaving.
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out

	runErr := cmd.Run()
	output := out.String()

	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return summarize(output, readTeXLog(workdir, filename)),
			fmt.Errorf("la compilación superó el límite de %s", compileTimeout)
	case errors.Is(parent.Err(), context.Canceled):
		return "", fmt.Errorf("compilación cancelada: %w", context.Canceled)
	case runErr != nil:
		return summarize(output, readTeXLog(workdir, filename)),
			fmt.Errorf("latexmk falló: %w", runErr)
	}
	return fmt.Sprintf("Compilación exitosa: %s", pdfName(filename)), nil
}

// PDFPath returns where latexmk writes the PDF for a given .tex path.
func PDFPath(texPath string) string {
	return strings.TrimSuffix(texPath, filepath.Ext(texPath)) + ".pdf"
}

func pdfName(filename string) string {
	return filepath.Base(PDFPath(filename))
}

// logPath returns the TeX .log written next to the document.
func logPath(workdir, filename string) string {
	return filepath.Join(workdir, strings.TrimSuffix(filename, filepath.Ext(filename))+".log")
}

// readTeXLog returns the engine's .log, or "" if it cannot be read.
func readTeXLog(workdir, filename string) string {
	data, err := os.ReadFile(logPath(workdir, filename))
	if err != nil {
		return ""
	}
	return string(data)
}

// validateFilename accepts only a bare file name: no directories and no
// leading "-" (it would be parsed by latexmk as an option).
func validateFilename(filename string) error {
	switch {
	case filename == "" || filename != filepath.Base(filename):
		return fmt.Errorf("nombre de archivo inválido %q: debe ser un nombre sin directorios", filename)
	case strings.HasPrefix(filename, "-"):
		return fmt.Errorf("nombre de archivo inválido %q: no puede empezar con '-'", filename)
	}
	return nil
}

// summarize puts the TeX error blocks first (what the user needs) and then
// the tail of latexmk's output, capped at maxLogBytes.
//
// Errors come from the engine's .log when it has any: it is complete, while
// stdout may lack them (e.g. latexmk skipping a rerun after a previous
// failure). Otherwise they are extracted from latexmk's own output.
func summarize(output, texLog string) string {
	tail := output
	if len(tail) > maxLogBytes {
		tail = "…\n" + tail[len(tail)-maxLogBytes:]
	}

	errs := extractTeXErrors(texLog)
	if errs == "" {
		errs = extractTeXErrors(output)
	}
	if errs == "" {
		return tail
	}
	return errs + "\n\n──── Salida de latexmk ────\n" + tail
}

// sourceRefLine matches TeX's source reference, e.g. "l.42 \foo".
var sourceRefLine = regexp.MustCompile(`^l\.\d+`)

// extractTeXErrors joins the TeX error blocks of logs (see teXErrorBlocks).
func extractTeXErrors(logs string) string {
	return strings.Join(teXErrorBlocks(logs), "\n\n")
}

// teXErrorBlocks collects TeX error blocks. A block starts at a line
// beginning with "! " and ends at the "l.<n>" source reference (plus its
// continuation line, which holds the rest of the offending source line).
// Without a reference, it keeps up to errorContextLines lines and never
// swallows the next "! " error.
func teXErrorBlocks(logs string) []string {
	lines := strings.Split(strings.ReplaceAll(logs, "\r\n", "\n"), "\n")
	var blocks []string
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "! ") {
			continue
		}
		block := []string{lines[i]}
		for j := i + 1; j < len(lines) && j <= i+errorContextLines; j++ {
			line := lines[j]
			if strings.HasPrefix(line, "! ") {
				i = j - 1 // let the outer loop start the next block here
				break
			}
			block = append(block, line)
			if sourceRefLine.MatchString(line) {
				// TeX splits the source line at the error point: the rest is on
				// the next, indented line.
				if next := j + 1; next < len(lines) && strings.HasPrefix(lines[next], " ") &&
					strings.TrimSpace(lines[next]) != "" {
					block = append(block, lines[next])
					j = next
				}
				i = j
				break
			}
		}
		blocks = append(blocks, strings.TrimRight(strings.Join(trimBlankEdges(block), "\n"), " "))
	}
	return blocks
}

// trimBlankEdges drops trailing blank lines from a block.
func trimBlankEdges(block []string) []string {
	end := len(block)
	for end > 1 && strings.TrimSpace(block[end-1]) == "" {
		end--
	}
	return block[:end]
}

// ── Trust: running latexmk without the project's rc files ─────────────────

// CompileOptions changes how latexmk runs for one compilation. It travels
// in the context (WithCompileOptions), so the Scheduler and the
// CompileFunc signatures stay the same.
type CompileOptions struct {
	// Engine is pdflatex, xelatex or lualatex. Empty keeps the historical
	// xelatex default. Any other value is rejected before starting latexmk.
	Engine string
	// NoRC runs latexmk with -norc: the project's .latexmkrc/latexmkrc
	// (Perl code) are not read, because the user does not trust them
	// (docs/MAP.md §4.6, step 3). The user's own rc files are still read,
	// explicitly with -r: they are theirs.
	NoRC bool
}

type compileOptionsKey struct{}

// WithCompileOptions attaches opts to ctx for CompileLaTeXContext.
func WithCompileOptions(ctx context.Context, opts CompileOptions) context.Context {
	return context.WithValue(ctx, compileOptionsKey{}, opts)
}

// WithCompileOptionsFunc attaches options computed when they are read:
// CompileLaTeXContext reads them once it holds the compile lock.
func WithCompileOptionsFunc(ctx context.Context, f func() CompileOptions) context.Context {
	return context.WithValue(ctx, compileOptionsKey{}, f)
}

// CompileOptionsFrom returns the options attached to ctx (zero if none).
func CompileOptionsFrom(ctx context.Context) CompileOptions {
	switch v := ctx.Value(compileOptionsKey{}).(type) {
	case CompileOptions:
		return v
	case func() CompileOptions:
		return v()
	}
	return CompileOptions{}
}

// latexmkArgs builds latexmk's command line and returns the engine binary.
// Unknown engines are errors so configuration text can never become a flag.
func latexmkArgs(filename string, opts CompileOptions) ([]string, string, error) {
	engine := opts.Engine
	if engine == "" {
		engine = "xelatex"
	}
	flag := ""
	switch engine {
	case "pdflatex":
		flag = "-pdf"
	case "xelatex":
		flag = "-xelatex"
	case "lualatex":
		flag = "-lualatex"
	default:
		return nil, "", fmt.Errorf("motor TeX desconocido: %q", engine)
	}
	args := LatexmkRCArgs(opts)
	return append(args, flag, "-interaction=nonstopmode", "-halt-on-error", "-synctex=1", filename), engine, nil
}

// LatexmkRCArgs are the rc-related latexmk arguments for opts: nothing, or
// "-norc" (it must come first) plus "-r <file>" for each rc file of the
// user. Also used by `ci clean all`, which runs latexmk -C.
func LatexmkRCArgs(opts CompileOptions) []string {
	if !opts.NoRC {
		return nil
	}
	args := []string{"-norc"}
	for _, rc := range userLatexmkRCFiles() {
		args = append(args, "-r", rc)
	}
	return args
}

// userLatexmkRCFiles are the user's own latexmk rc files that exist
// (~/.latexmkrc and $XDG_CONFIG_HOME/latexmk/latexmkrc), in latexmk's order.
// System-wide rc files are not re-added: -norc skips them too.
var userLatexmkRCFiles = func() []string {
	var candidates []string
	if config := os.Getenv("XDG_CONFIG_HOME"); config != "" && filepath.IsAbs(config) {
		candidates = append(candidates, filepath.Join(config, "latexmk", "latexmkrc"))
	} else if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".config", "latexmk", "latexmkrc"))
	}
	if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".latexmkrc"))
	}
	var files []string
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.Mode().IsRegular() {
			files = append(files, c)
		}
	}
	return files
}
