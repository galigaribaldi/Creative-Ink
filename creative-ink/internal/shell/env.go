package shell

import (
	"runtime"
	"strings"
)

// Environment builds the environment of an interactive terminal from base
// (normally os.Environ()). Unlike the "Shell" tab it is a real terminal: no
// TERM=dumb, NO_COLOR or disabled pagers and prompts. path, if not empty,
// replaces PATH (the app adds the TeX and Homebrew folders a Finder-launched
// app lacks).
func Environment(base []string, path string) []string {
	set := map[string]string{
		"TERM":         "xterm-256color",
		"COLORTERM":    "truecolor",
		"TERM_PROGRAM": "Creative-ink",
	}
	if path != "" {
		set["PATH"] = path
	}
	// A macOS app opened from the Finder has no locale: zsh and many tools
	// then treat accented characters as bytes. Terminal.app sets one too.
	if runtime.GOOS == "darwin" && lookup(base, "LANG") == "" && lookup(base, "LC_ALL") == "" && lookup(base, "LC_CTYPE") == "" {
		set["LANG"] = "en_US.UTF-8"
	}

	out := make([]string, 0, len(base)+len(set))
	for _, kv := range base {
		key, _, ok := strings.Cut(kv, "=")
		if !ok || key == "" {
			continue
		}
		if _, replaced := set[normKey(key)]; replaced {
			continue
		}
		switch normKey(key) {
		case "NO_COLOR", "TERM_PROGRAM_VERSION":
			continue
		}
		out = append(out, kv)
	}
	for _, key := range []string{"TERM", "COLORTERM", "TERM_PROGRAM", "PATH", "LANG"} {
		if v, ok := set[key]; ok {
			out = append(out, envName(base, key)+"="+v)
		}
	}
	return out
}

// normKey compares variable names as the OS does (case-insensitive on Windows).
func normKey(key string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

// envName keeps the spelling base already uses ("Path" on Windows).
func envName(base []string, key string) string {
	for _, kv := range base {
		if k, _, ok := strings.Cut(kv, "="); ok && normKey(k) == key {
			return k
		}
	}
	return key
}

func lookup(env []string, key string) string {
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok && normKey(k) == key {
			return v
		}
	}
	return ""
}
