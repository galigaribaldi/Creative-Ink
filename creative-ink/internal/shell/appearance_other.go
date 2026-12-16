//go:build !darwin

package shell

// AppearanceSources: there is no Terminal.app; the font comes from
// terminal.fontFamily or the system monospace fonts.
func AppearanceSources() (prefs string, fontDirs []string) { return "", nil }
