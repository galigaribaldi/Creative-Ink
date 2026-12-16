package main

import (
	"errors"
	"fmt"
	"os"

	"creative-ink/internal/config"
	"creative-ink/internal/shell"
	"creative-ink/internal/system"
)

// Events of the "Terminal" tab (a real terminal: PTY or ConPTY, docs/MAP.md §3).
const (
	// EventShellData carries output of a terminal session (ShellDataEvent).
	EventShellData = "shell:data"
	// EventShellExit: the session's shell ended (ShellExitEvent). The session
	// no longer exists; the UI keeps its text and offers to open another one.
	EventShellExit = "shell:exit"
)

// ShellDataEvent is the payload of EventShellData. Size is the number of
// bytes read from the terminal (it can differ from len(Data) when invalid
// UTF-8 was replaced): the UI acknowledges it with AckShell once xterm.js has
// drawn it, which is the flow control that keeps `yes` or a long `cat` from
// flooding the bridge.
type ShellDataEvent struct {
	ID   string `json:"id"`
	Data string `json:"data"`
	Size int    `json:"size"`
}

// ShellExitEvent is the payload of EventShellExit.
type ShellExitEvent struct {
	ID   string `json:"id"`
	Code int    `json:"code"`
}

// shellEvents forwards the manager's events to the UI. a.emit is read on
// every call, so the Wails emitter set by NewApp (after newApp) is the one used.
func (a *App) shellEvents() shell.Events {
	return shell.Events{
		Data: func(id, data string, size int) {
			a.emit(EventShellData, ShellDataEvent{ID: id, Data: data, Size: size})
		},
		Exit: func(id string, code int) {
			a.emit(EventShellExit, ShellExitEvent{ID: id, Code: code})
		},
	}
}

// OpenShellSession starts a terminal with the user's shell (terminal.shell, or
// $SHELL -l / PowerShell) in the open folder, or in the home folder if none is
// open, with cols×rows characters. It returns the session id ("t1", "t2"…);
// its output arrives as EventShellData.
//
// Like RunTerminalCommand this is arbitrary execution by design: the UI only
// sends what the user types in that terminal (WriteShell), never text derived
// from documents, logs or file names.
func (a *App) OpenShellSession(cols, rows int) (string, error) {
	program, args, err := shell.Resolve(a.configLayers().String(config.TerminalShell))
	if err != nil {
		return "", err
	}
	dir, _ := a.workspace()
	if dir == "" || !dirExists(dir) {
		if home, err := os.UserHomeDir(); err == nil {
			dir = home
		} else {
			dir = ""
		}
	}
	return a.shells.Open(shell.Options{
		Shell: program,
		Args:  args,
		Dir:   dir,
		Env:   shell.Environment(os.Environ(), system.ToolPATH()),
		Cols:  clampDimension(cols),
		Rows:  clampDimension(rows),
	})
}

// WriteShell sends what the user typed (or pasted) to session id.
func (a *App) WriteShell(id, data string) error {
	return a.shells.Write(id, data)
}

// ResizeShell tells session id its new size in characters (xterm.js fit).
func (a *App) ResizeShell(id string, cols, rows int) error {
	return a.shells.Resize(id, clampDimension(cols), clampDimension(rows))
}

// AckShell acknowledges size bytes of EventShellData already drawn by the UI.
func (a *App) AckShell(id string, size int) {
	a.shells.Ack(id, size)
}

// CloseShellSession hangs up session id (its shell and the programs it runs
// end, as when a terminal window is closed). EventShellExit follows.
func (a *App) CloseShellSession(id string) error {
	err := a.shells.Close(id)
	if errors.Is(err, shell.ErrNoSession) {
		return nil // it already ended: closing its tab is not an error
	}
	if err != nil {
		return fmt.Errorf("cerrar la terminal: %w", err)
	}
	return nil
}

// clampDimension converts a size from the UI; out-of-range values (negative,
// huge) become 0, which the manager treats as its default, or are capped by it.
func clampDimension(n int) uint16 {
	if n <= 0 {
		return 0
	}
	if n > 0xFFFF {
		return 0xFFFF
	}
	return uint16(n)
}

// GetTerminalAppearance returns how the "Terminal" tab draws: the user's
// Terminal.app profile on macOS (font, size, colors, cursor), with
// terminal.fontFamily and terminal.fontSize on top. The UI asks again when
// the window gets the focus, so a profile changed in Terminal.app shows up
// without restarting. It never fails: unreadable parts are defaults.
func (a *App) GetTerminalAppearance() shell.Appearance {
	layers := a.configLayers()
	prefs, fontDirs := shell.AppearanceSources()
	return shell.LoadAppearance(shell.AppearanceOptions{
		TerminalPrefs: prefs,
		FontDirs:      fontDirs,
		FontFamily:    layers.String(config.TerminalFontFamily),
		FontSize:      layers.String(config.TerminalFontSize),
	})
}
