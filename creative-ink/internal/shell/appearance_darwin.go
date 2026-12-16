package shell

import (
	"os"
	"path/filepath"
)

// AppearanceSources returns Terminal.app's preferences and the font folders.
func AppearanceSources() (prefs string, fontDirs []string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", []string{"/Library/Fonts"}
	}
	return filepath.Join(home, "Library", "Preferences", "com.apple.Terminal.plist"),
		[]string{filepath.Join(home, "Library", "Fonts"), "/Library/Fonts"}
}
