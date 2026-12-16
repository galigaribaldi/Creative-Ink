package shell

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Appearance is how the "Terminal" tab draws: the user's Terminal.app profile
// on macOS (font, size, colors, cursor), or defaults. Light and Dark are the
// same palette unless the profile follows the system appearance (Terminal's
// "Basic" profile has no colors of its own): the UI picks one with its theme.
type Appearance struct {
	Source      string   `json:"source"`  // "terminal-app" or "default"
	Profile     string   `json:"profile"` // Terminal.app profile name
	FontFamily  string   `json:"fontFamily"`
	FontSize    float64  `json:"fontSize"`
	LineHeight  float64  `json:"lineHeight"`
	CursorStyle string   `json:"cursorStyle"` // block, underline or bar
	CursorBlink bool     `json:"cursorBlink"`
	Light       Palette  `json:"light"`
	Dark        Palette  `json:"dark"`
	Warnings    []string `json:"warnings"`
}

// Palette holds CSS colors (#rrggbb, or #rrggbbaa for the selection).
type Palette struct {
	Background string   `json:"background"`
	Foreground string   `json:"foreground"`
	Cursor     string   `json:"cursor"`
	Selection  string   `json:"selection"`
	ANSI       []string `json:"ansi"` // 16: black … white, then the bright ones
}

// Terminal.app's own palette (profile "Basic"), used for what a profile does
// not set.
var terminalANSI = []string{
	"#000000", "#990000", "#00a600", "#999900", "#0000b2", "#b200b2", "#00a6b2", "#bfbfbf",
	"#666666", "#e50000", "#00d900", "#e5e500", "#0000ff", "#e500e5", "#00e5e5", "#e5e5e5",
}

var (
	defaultLight = Palette{Background: "#ffffff", Foreground: "#000000", Cursor: "#929292", Selection: "#b3d7ff"}
	defaultDark  = Palette{Background: "#1e1e1e", Foreground: "#dfdfdf", Cursor: "#929292", Selection: "#3f638b"}
)

// fallbackFonts follow every family: the system monospace fonts, so a
// missing font still gives a terminal grid.
const fallbackFonts = `Menlo, "SF Mono", Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace`

const defaultFontSize = 13

var ansiKeys = []string{"Black", "Red", "Green", "Yellow", "Blue", "Magenta", "Cyan", "White"}

// AppearanceOptions are the inputs of LoadAppearance, injected for the tests.
type AppearanceOptions struct {
	TerminalPrefs string   // com.apple.Terminal.plist ("" = none: not macOS)
	FontDirs      []string // where installed fonts live
	FontFamily    string   // terminal.fontFamily ("" = the profile's)
	FontSize      string   // terminal.fontSize ("" = the profile's)
}

// LoadAppearance reads the default Terminal.app profile and applies the
// user's overrides. It never fails: what cannot be read becomes a default and
// a warning.
func LoadAppearance(o AppearanceOptions) Appearance {
	a := Appearance{
		Source: "default", FontSize: defaultFontSize, LineHeight: 1, CursorStyle: "block",
		Light: withANSI(defaultLight, terminalANSI), Dark: withANSI(defaultDark, terminalANSI),
		Warnings: []string{},
	}
	family := ""
	if o.TerminalPrefs != "" {
		if err := a.fromTerminalApp(o.TerminalPrefs, o.FontDirs, &family); err != nil {
			a.Warnings = append(a.Warnings, "No se pudo leer el perfil de Terminal.app: "+err.Error())
		}
	}
	if o.FontFamily != "" {
		family = cssFontName(o.FontFamily)
	}
	if n, err := strconv.Atoi(o.FontSize); err == nil && n >= 8 && n <= 40 {
		a.FontSize = float64(n)
	}
	a.FontFamily = fallbackFonts
	if family != "" {
		a.FontFamily = family + ", " + fallbackFonts
	}
	return a
}

func withANSI(p Palette, ansi []string) Palette {
	p.ANSI = append([]string(nil), ansi...)
	return p
}

func (a *Appearance) fromTerminalApp(path string, fontDirs []string, family *string) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil // Terminal.app was never configured: its defaults are ours
	}
	if err != nil {
		return err
	}
	v, err := parseBinaryPlist(data)
	if err != nil {
		return err
	}
	prefs, _ := v.(map[string]any)
	name, _ := prefs["Default Window Settings"].(string)
	if name == "" {
		name = "Basic"
	}
	a.Source, a.Profile = "terminal-app", name
	all, _ := prefs["Window Settings"].(map[string]any)
	profile, _ := all[name].(map[string]any)
	if profile == nil {
		return nil // a built-in profile never changed: Terminal's defaults
	}

	if blob, ok := profile["Font"].([]byte); ok {
		if ps, size, ok := decodeFont(blob); ok {
			if size >= 6 && size <= 72 {
				a.FontSize = math.Round(size*2) / 2
			}
			names := []string{}
			if f := cssFontName(fontFamilyFor(ps, fontDirs)); f != "" {
				names = append(names, f)
			}
			if f := cssFontName(ps); f != "" {
				names = append(names, f) // WebKit also finds a font by its PostScript name
			}
			*family = strings.Join(names, ", ")
		}
	}
	if h, ok := number(profile["FontHeightSpacing"]); ok && h >= 0.8 && h <= 2 {
		a.LineHeight = math.Round(h*100) / 100
	}
	switch n, _ := number(profile["CursorType"]); n {
	case 1:
		a.CursorStyle = "underline"
	case 2:
		a.CursorStyle = "bar"
	}
	a.CursorBlink, _ = profile["CursorBlink"].(bool)

	color := func(key string) string {
		blob, ok := profile[key].([]byte)
		if !ok {
			return ""
		}
		c, _ := decodeColor(blob)
		return c
	}
	ansi := append([]string(nil), terminalANSI...)
	for i, k := range ansiKeys {
		if c := color("ANSI" + k + "Color"); c != "" {
			ansi[i] = c
		}
		if c := color("ANSIBright" + k + "Color"); c != "" {
			ansi[8+i] = c
		}
	}
	a.Light, a.Dark = withANSI(defaultLight, ansi), withANSI(defaultDark, ansi)
	// A color set in the profile is the same in light and dark mode.
	for key, set := range map[string]func(*Palette, string){
		"BackgroundColor": func(p *Palette, c string) { p.Background = c },
		"TextColor":       func(p *Palette, c string) { p.Foreground = c },
		"CursorColor":     func(p *Palette, c string) { p.Cursor = c },
		"SelectionColor":  func(p *Palette, c string) { p.Selection = c },
	} {
		if c := color(key); c != "" {
			set(&a.Light, c)
			set(&a.Dark, c)
		}
	}
	return nil
}

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int64:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

// decodeFont reads an archived NSFont: PostScript name and size in points.
func decodeFont(blob []byte) (string, float64, bool) {
	a, err := parseKeyedArchive(blob)
	if err != nil {
		return "", 0, false
	}
	name, _ := a.field("NSName").(string)
	size, _ := number(a.field("NSSize"))
	return name, size, name != ""
}

// decodeColor reads an archived NSColor as #rrggbb (or #rrggbbaa if it is
// translucent). Catalog colors (named system colors) give "".
func decodeColor(blob []byte) (string, error) {
	a, err := parseKeyedArchive(blob)
	if err != nil {
		return "", err
	}
	var parts []float64
	if b, ok := a.field("NSRGB").([]byte); ok {
		parts = floats(b)
	} else if b, ok := a.field("NSWhite").([]byte); ok {
		if w := floats(b); len(w) >= 1 {
			parts = []float64{w[0], w[0], w[0]}
			if len(w) > 1 {
				parts = append(parts, w[1])
			}
		}
	}
	if len(parts) < 3 {
		return "", errBadPlist
	}
	hex := fmt.Sprintf("#%02x%02x%02x", channel(parts[0]), channel(parts[1]), channel(parts[2]))
	if len(parts) > 3 && parts[3] < 1 {
		hex += fmt.Sprintf("%02x", channel(parts[3]))
	}
	return hex, nil
}

func floats(b []byte) []float64 {
	var out []float64
	for _, f := range strings.Fields(strings.TrimRight(string(b), "\x00")) {
		v, err := strconv.ParseFloat(f, 64)
		if err != nil || math.IsNaN(v) {
			return nil
		}
		out = append(out, v)
	}
	return out
}

func channel(v float64) int {
	return int(math.Round(math.Max(0, math.Min(1, v)) * 255))
}

// cssFontName quotes a font name for a CSS font-family list, or returns ""
// if it has characters a font name never needs (it comes from files).
func cssFontName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 100 || strings.ContainsFunc(name, func(r rune) bool {
		return r < 0x20 || r == 0x7f || strings.ContainsRune("\"'`;:{}()<>\\/,", r)
	}) {
		return ""
	}
	return `"` + name + `"`
}
