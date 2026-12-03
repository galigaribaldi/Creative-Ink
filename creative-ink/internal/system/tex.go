package system

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	kpsewhichTimeout = 5 * time.Second
	maxTeXFileNames  = 64
)

// ErrNoKpsewhich indicates that the TeX file lookup tool is unavailable.
var ErrNoKpsewhich = errors.New("no se encontró kpsewhich")

// InstalledEngines returns the available engines in pdfLaTeX, XeLaTeX, LuaLaTeX order.
func InstalledEngines() []string {
	return installedEngines(binaryExists)
}

func installedEngines(lookup func(string) bool) []string {
	engines := make([]string, 0, 3)
	for _, name := range []string{"pdflatex", "xelatex", "lualatex"} {
		if lookup(name) {
			engines = append(engines, name)
		}
	}
	return engines
}

// HasFiles reports whether kpsewhich finds each requested file name.
// The lookup respects ctx and is limited to five seconds per call.
// It returns ErrNoKpsewhich when a non-empty lookup needs an unavailable tool.
func HasFiles(ctx context.Context, names []string) (map[string]bool, error) {
	return hasFiles(ctx, names, FindBinary, runKpsewhich)
}

func hasFiles(ctx context.Context, names []string, lookup func(string) (string, bool), run func(context.Context, string, ...string) ([]byte, error)) (map[string]bool, error) {
	ctx, cancel := context.WithTimeout(ctx, kpsewhichTimeout)
	defer cancel()
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("consultar archivos TeX: %w", err)
	}
	if len(names) > maxTeXFileNames {
		return nil, fmt.Errorf("se pueden consultar como máximo %d nombres de archivo TeX", maxTeXFileNames)
	}
	found := make(map[string]bool, len(names))
	for _, name := range names {
		if name == "" || strings.ContainsAny(name, `/\`) || strings.HasPrefix(name, "-") {
			return nil, fmt.Errorf("nombre de archivo TeX inválido: %q", name)
		}
		found[name] = false
	}
	if len(names) == 0 {
		return found, nil
	}

	bin, ok := lookup("kpsewhich")
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("consultar archivos TeX: %w", err)
	}
	if !ok {
		return nil, ErrNoKpsewhich
	}
	out, err := run(ctx, bin, append([]string{"--"}, names...)...)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, fmt.Errorf("consultar archivos TeX: %w", ctxErr)
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		name := filepath.Base(line)
		if _, requested := found[name]; requested {
			found[name] = true
		}
	}
	if err != nil {
		// TeX Live returns the number of unsuccessful lookups in the batch.
		missing := 0
		for _, name := range names {
			if !found[name] {
				missing++
			}
		}
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) || (exitErr.ExitCode() != 1 && exitErr.ExitCode() != missing) {
			return nil, fmt.Errorf("consultar archivos TeX con kpsewhich: %w", err)
		}
	}
	return found, nil
}

func runKpsewhich(ctx context.Context, bin string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(cmd.Environ(), "PATH="+ToolPATH())
	cmd.WaitDelay = time.Second
	KillTreeOnCancel(cmd)
	return cmd.Output()
}
