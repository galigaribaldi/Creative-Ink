package shell

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"unicode/utf16"
)

// encodeBplist writes a binary plist (test helper; the product only reads).
// Values: bool, int64, float64, string (ASCII), []byte, plistUID, []any,
// map[string]any.
func encodeBplist(t *testing.T, root any) []byte {
	t.Helper()
	var objs [][]byte
	var add func(v any) int
	marker := func(kind byte, n int) []byte {
		if n < 15 {
			return []byte{kind<<4 | byte(n)}
		}
		b := []byte{kind<<4 | 0x0F, 0x13}
		return binary.BigEndian.AppendUint64(b, uint64(n))
	}
	ref := func(i int) []byte { return binary.BigEndian.AppendUint16(nil, uint16(i)) }
	add = func(v any) int {
		idx := len(objs)
		objs = append(objs, nil)
		var b []byte
		switch v := v.(type) {
		case bool:
			b = []byte{0x08}
			if v {
				b = []byte{0x09}
			}
		case int64:
			b = binary.BigEndian.AppendUint64([]byte{0x13}, uint64(v))
		case float64:
			b = binary.BigEndian.AppendUint64([]byte{0x23}, math.Float64bits(v))
		case string:
			b = append(marker(0x5, len(v)), v...)
		case []byte:
			b = append(marker(0x4, len(v)), v...)
		case plistUID:
			b = []byte{0x80, byte(v)}
		case []any:
			b = marker(0xA, len(v))
			for _, e := range v {
				b = append(b, ref(add(e))...)
			}
		case map[string]any:
			keys := make([]string, 0, len(v))
			for k := range v {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			b = marker(0xD, len(v))
			var vals []byte
			for _, k := range keys {
				b = append(b, ref(add(k))...)
				vals = append(vals, ref(add(v[k]))...)
			}
			b = append(b, vals...)
		default:
			t.Fatalf("encodeBplist: %T", v)
		}
		objs[idx] = b
		return idx
	}
	add(root)
	out := []byte("bplist00")
	offsets := make([]uint32, len(objs))
	for i, o := range objs {
		offsets[i] = uint32(len(out))
		out = append(out, o...)
	}
	table := len(out)
	for _, off := range offsets {
		out = binary.BigEndian.AppendUint32(out, off)
	}
	trailer := make([]byte, 32)
	trailer[6], trailer[7] = 4, 2
	binary.BigEndian.PutUint64(trailer[8:], uint64(len(objs)))
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	return append(out, trailer...)
}

// archive wraps fields in an NSKeyedArchiver blob whose root is a dict with
// UIDs to the values, as Cocoa writes NSFont and NSColor.
func archive(t *testing.T, fields map[string]any) []byte {
	objects := []any{"$null"}
	root := map[string]any{}
	for k, v := range fields {
		objects = append(objects, v)
		root[k] = plistUID(len(objects) - 1)
	}
	objects = append(objects, root)
	return encodeBplist(t, map[string]any{
		"$archiver": "NSKeyedArchiver",
		"$objects":  objects,
		"$top":      map[string]any{"root": plistUID(len(objects) - 1)},
	})
}

func TestBinaryPlistRoundTrip(t *testing.T) {
	long := strings.Repeat("x", 40)
	in := map[string]any{
		"b": true, "f": false, "i": int64(-3), "r": 1.5, "s": long,
		"d": []byte{1, 2, 3}, "u": plistUID(7),
		"a": []any{int64(1), "dos", []any{}, map[string]any{}},
	}
	got, err := parseBinaryPlist(encodeBplist(t, in))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("got %#v\nwant %#v", got, in)
	}
}

func TestBinaryPlistUTF16(t *testing.T) {
	// One UTF-16 string object ("ñá"), which encodeBplist never writes.
	u := utf16.Encode([]rune("ñá"))
	obj := []byte{0x62}
	for _, c := range u {
		obj = binary.BigEndian.AppendUint16(obj, c)
	}
	out := append([]byte("bplist00"), obj...)
	table := len(out)
	out = binary.BigEndian.AppendUint32(out, 8)
	trailer := make([]byte, 32)
	trailer[6], trailer[7] = 4, 2
	binary.BigEndian.PutUint64(trailer[8:], 1)
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	out = append(out, trailer...)
	got, err := parseBinaryPlist(out)
	if err != nil || got != "ñá" {
		t.Fatalf("got %q, %v", got, err)
	}
}

// Untrusted input: truncations, bad trailers and cycles return an error,
// never a panic or a hang.
func TestBinaryPlistRejectsMalformed(t *testing.T) {
	valid := encodeBplist(t, map[string]any{"k": []any{"a", int64(1), []byte("zz")}})
	for n := 0; n < len(valid); n++ {
		_, _ = parseBinaryPlist(valid[:n]) // must not panic
	}
	for i := 8; i < len(valid); i++ { // flip every byte once
		bad := bytes.Clone(valid)
		bad[i] ^= 0xFF
		_, _ = parseBinaryPlist(bad)
	}
	if _, err := parseBinaryPlist([]byte("not a plist at all, not at all, really no")); err == nil {
		t.Fatal("accepted garbage")
	}

	// An array that contains itself: stopped by the depth limit.
	out := append([]byte("bplist00"), 0xA1, 0x00, 0x00)
	table := len(out)
	out = binary.BigEndian.AppendUint32(out, 8)
	trailer := make([]byte, 32)
	trailer[6], trailer[7] = 4, 2
	binary.BigEndian.PutUint64(trailer[8:], 1)
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	if _, err := parseBinaryPlist(append(out, trailer...)); err == nil {
		t.Fatal("accepted a cyclic array")
	}

	// A huge declared count: n*refSize would overflow and make() would panic.
	huge := append([]byte("bplist00"), 0xAF, 0x13)
	huge = binary.BigEndian.AppendUint64(huge, 1<<62)
	table = len(huge)
	huge = binary.BigEndian.AppendUint32(huge, 8)
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	if _, err := parseBinaryPlist(append(huge, trailer...)); err == nil {
		t.Fatal("accepted a huge count")
	}

	// An array of two refs to itself: within the depth limit the work would be
	// 2^32 visits; the visit budget stops it.
	fan := append([]byte("bplist00"), 0xA2, 0x00, 0x00, 0x00, 0x00)
	table = len(fan)
	fan = binary.BigEndian.AppendUint32(fan, 8)
	binary.BigEndian.PutUint64(trailer[24:], uint64(table))
	if _, err := parseBinaryPlist(append(fan, trailer...)); err == nil {
		t.Fatal("accepted an exponential fan-out")
	}
}

func TestDecodeColorAndFont(t *testing.T) {
	cases := []struct {
		fields map[string]any
		want   string
	}{
		{map[string]any{"NSColorSpace": int64(1), "NSRGB": []byte("0.1 0.2 0.3\x00")}, "#1a334d"},
		{map[string]any{"NSColorSpace": int64(1), "NSRGB": []byte("1 0 0 0.5")}, "#ff000080"},
		{map[string]any{"NSColorSpace": int64(3), "NSWhite": []byte("1\x00")}, "#ffffff"},
		{map[string]any{"NSColorSpace": int64(1), "NSRGB": []byte("2 -1 0.5")}, "#ff0080"}, // clamped
		{map[string]any{"NSColorSpace": int64(6), "NSCatalogName": "System"}, ""},
		{map[string]any{"NSRGB": []byte("NaN 0 0")}, ""},
	}
	for _, c := range cases {
		got, _ := decodeColor(archive(t, c.fields))
		if got != c.want {
			t.Errorf("%v: got %q, want %q", c.fields, got, c.want)
		}
	}
	ps, size, ok := decodeFont(archive(t, map[string]any{"NSName": "Menlo-Regular", "NSSize": 12.0}))
	if !ok || ps != "Menlo-Regular" || size != 12 {
		t.Fatalf("font: %q %v %v", ps, size, ok)
	}
}

func writePrefs(t *testing.T, prefs map[string]any) string {
	path := filepath.Join(t.TempDir(), "com.apple.Terminal.plist")
	if err := os.WriteFile(path, encodeBplist(t, prefs), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func rgb(t *testing.T, s string) []byte {
	return archive(t, map[string]any{"NSColorSpace": int64(1), "NSRGB": []byte(s + "\x00")})
}

func TestLoadAppearanceFromProfile(t *testing.T) {
	path := writePrefs(t, map[string]any{
		"Default Window Settings": "Mio",
		"Window Settings": map[string]any{
			"Basic": map[string]any{},
			"Mio": map[string]any{
				"Font":               archive(t, map[string]any{"NSName": "Menlo-Regular", "NSSize": 15.0}),
				"BackgroundColor":    rgb(t, "0 0 0"),
				"TextColor":          rgb(t, "1 1 1"),
				"ANSIRedColor":       rgb(t, "1 0 0"),
				"ANSIBrightRedColor": rgb(t, "1 0.5 0.5"),
				"CursorType":         int64(2),
				"CursorBlink":        true,
				"FontHeightSpacing":  1.2,
			},
		},
	})
	a := LoadAppearance(AppearanceOptions{TerminalPrefs: path})
	if a.Source != "terminal-app" || a.Profile != "Mio" || len(a.Warnings) != 0 {
		t.Fatalf("source %q profile %q warnings %v", a.Source, a.Profile, a.Warnings)
	}
	if a.FontSize != 15 || a.LineHeight != 1.2 || a.CursorStyle != "bar" || !a.CursorBlink {
		t.Fatalf("font %v line %v cursor %q blink %v", a.FontSize, a.LineHeight, a.CursorStyle, a.CursorBlink)
	}
	if !strings.HasPrefix(a.FontFamily, `"Menlo-Regular", Menlo`) {
		t.Fatalf("family %q", a.FontFamily)
	}
	for _, p := range []Palette{a.Light, a.Dark} { // set colors are the same in both modes
		if p.Background != "#000000" || p.Foreground != "#ffffff" || p.ANSI[1] != "#ff0000" ||
			p.ANSI[9] != "#ff8080" || p.ANSI[2] != terminalANSI[2] || len(p.ANSI) != 16 {
			t.Fatalf("palette %+v", p)
		}
	}
	if a.Light.Cursor != defaultLight.Cursor || a.Dark.Selection != defaultDark.Selection {
		t.Fatal("unset colors must keep the defaults of each mode")
	}

	// The user's keys win over the profile.
	a = LoadAppearance(AppearanceOptions{TerminalPrefs: path, FontFamily: "Fira Code", FontSize: "18"})
	if a.FontSize != 18 || !strings.HasPrefix(a.FontFamily, `"Fira Code", Menlo`) {
		t.Fatalf("overrides: %v %q", a.FontSize, a.FontFamily)
	}
}

func TestLoadAppearanceDefaults(t *testing.T) {
	// Not macOS, or Terminal.app never configured: defaults, no warning.
	for _, path := range []string{"", filepath.Join(t.TempDir(), "missing.plist")} {
		a := LoadAppearance(AppearanceOptions{TerminalPrefs: path})
		if a.Source != "default" || len(a.Warnings) != 0 || a.FontSize != defaultFontSize ||
			a.FontFamily != fallbackFonts || a.Light.Background != "#ffffff" || a.Dark.Background != "#1e1e1e" {
			t.Fatalf("%q: %+v", path, a)
		}
	}
	// A built-in profile never edited: Terminal's defaults, light and dark.
	a := LoadAppearance(AppearanceOptions{TerminalPrefs: writePrefs(t, map[string]any{"Default Window Settings": "Pro"})})
	if a.Source != "terminal-app" || a.Profile != "Pro" || a.Light.Background == a.Dark.Background {
		t.Fatalf("%+v", a)
	}
	// A corrupt file: defaults and a warning.
	bad := filepath.Join(t.TempDir(), "bad.plist")
	_ = os.WriteFile(bad, []byte("bplist00 garbage garbage garbage garbage"), 0o600)
	a = LoadAppearance(AppearanceOptions{TerminalPrefs: bad})
	if a.Source != "default" || len(a.Warnings) != 1 {
		t.Fatalf("%+v", a)
	}
	// Invalid overrides are ignored (the config service already rejects them).
	a = LoadAppearance(AppearanceOptions{FontFamily: `x"; color: red`, FontSize: "99"})
	if a.FontFamily != fallbackFonts || a.FontSize != defaultFontSize {
		t.Fatalf("%+v", a)
	}
}

// font builds a minimal sfnt face with a name table (platform 3, UTF-16BE).
func font(names map[uint16]string) []byte {
	ids := make([]int, 0, len(names))
	for id := range names {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	var strs []byte
	table := binary.BigEndian.AppendUint16(nil, 0)
	table = binary.BigEndian.AppendUint16(table, uint16(len(ids)))
	table = binary.BigEndian.AppendUint16(table, uint16(6+12*len(ids)))
	for _, id := range ids {
		var s []byte
		for _, c := range utf16.Encode([]rune(names[uint16(id)])) {
			s = binary.BigEndian.AppendUint16(s, c)
		}
		for _, v := range []uint16{3, 1, 0x409, uint16(id), uint16(len(s)), uint16(len(strs))} {
			table = binary.BigEndian.AppendUint16(table, v)
		}
		strs = append(strs, s...)
	}
	table = append(table, strs...)
	head := []byte{0, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0} // 1 table
	rec := append([]byte("name"), 0, 0, 0, 0)
	rec = binary.BigEndian.AppendUint32(rec, uint32(len(head)+16))
	rec = binary.BigEndian.AppendUint32(rec, uint32(len(table)))
	return append(append(head, rec...), table...)
}

func TestFontFamilyFor(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "Nerd")
	_ = os.Mkdir(sub, 0o755)
	_ = os.WriteFile(filepath.Join(dir, "Other.ttf"), font(map[uint16]string{1: "Other", 6: "Other-Regular"}), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "broken.otf"), []byte("OTTO\x00\x01"), 0o644)
	_ = os.WriteFile(filepath.Join(sub, "Meslo.ttf"), font(map[uint16]string{
		1: "MesloLGS NF", 6: "MesloLGSNF-Test", 16: "MesloLGS Nerd Font",
	}), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "Plain.otf"), font(map[uint16]string{1: "Plain Mono", 6: "PlainMono-Test"}), 0o644)

	cases := map[string]string{
		"MesloLGSNF-Test": "MesloLGS Nerd Font", // typographic family first
		"PlainMono-Test":  "Plain Mono",
		"Missing-Test":    "",
	}
	for ps, want := range cases {
		if got := fontFamilyFor(ps, []string{dir}); got != want {
			t.Errorf("%s: got %q, want %q", ps, got, want)
		}
	}

	// A font collection (.ttc): the second face matches.
	a, b := font(map[uint16]string{1: "A", 6: "A-Ttc"}), font(map[uint16]string{1: "B Mono", 6: "B-Ttc"})
	ttc := []byte("ttcf\x00\x01\x00\x00\x00\x00\x00\x02")
	base := uint32(len(ttc) + 8)
	ttc = binary.BigEndian.AppendUint32(ttc, base)
	ttc = binary.BigEndian.AppendUint32(ttc, base+uint32(len(a)))
	shift := func(face []byte, by uint32) []byte { // table offsets are from the file start
		face = bytes.Clone(face)
		binary.BigEndian.PutUint32(face[12+8:], binary.BigEndian.Uint32(face[12+8:])+by)
		return face
	}
	ttc = append(ttc, shift(a, base)...)
	ttc = append(ttc, shift(b, base+uint32(len(a)))...)
	path := filepath.Join(t.TempDir(), "c.ttc")
	_ = os.WriteFile(path, ttc, 0o644)
	if got := familyInFile(path, "B-Ttc"); got != "B Mono" {
		t.Fatalf("ttc: %q", got)
	}
}

func TestCSSFontName(t *testing.T) {
	for in, want := range map[string]string{
		"MesloLGS NF":            `"MesloLGS NF"`,
		"  Fira Code ":           `"Fira Code"`,
		`a"b`:                    "",
		"x; color: red":          "",
		"url(evil)":              "",
		"":                       "",
		"tab\there":              "",
		strings.Repeat("a", 101): "",
	} {
		if got := cssFontName(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
