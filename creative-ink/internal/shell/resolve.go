package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Resolve returns the program and arguments of a new terminal. configured is
// the terminal.shell setting: empty means DefaultShell; otherwise it must be
// an absolute path to an existing program (a wrong setting is reported, never
// silently replaced by another shell).
func Resolve(configured string) (string, []string, error) {
	if configured == "" {
		sh, args := DefaultShell()
		if sh == "" {
			return "", nil, ErrNoShell
		}
		return sh, args, nil
	}
	if !filepath.IsAbs(configured) {
		return "", nil, fmt.Errorf("%w: terminal.shell debe ser una ruta absoluta (%q)", ErrNoShell, configured)
	}
	info, err := os.Stat(configured)
	switch {
	case err != nil:
		return "", nil, fmt.Errorf("%w: no existe %s (cámbialo con «ci config set terminal.shell <ruta>» o quítalo con «ci config unset terminal.shell»)", ErrNoShell, configured)
	case !info.Mode().IsRegular():
		return "", nil, fmt.Errorf("%w: %s no es un programa", ErrNoShell, configured)
	case runtime.GOOS != "windows" && info.Mode().Perm()&0o111 == 0:
		return "", nil, fmt.Errorf("%w: %s no es ejecutable", ErrNoShell, configured)
	}
	return configured, shellArgs(configured), nil
}

// shellArgs are the arguments a configured shell gets: a login shell on
// macOS and Linux (as DefaultShell), PowerShell without its banner on
// Windows, nothing for any other Windows program (cmd.exe rejects -NoLogo).
func shellArgs(path string) []string {
	if runtime.GOOS != "windows" {
		return []string{"-l"}
	}
	switch strings.ToLower(strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))) {
	case "pwsh", "powershell":
		return []string{"-NoLogo"}
	}
	return nil
}
