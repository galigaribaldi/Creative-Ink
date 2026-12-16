package shell

import (
	"encoding/binary"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf16"
)

// Terminal.app stores the PostScript name of the font ("MesloLGSDZNF-Regular").
// The WebView needs the family name ("MesloLGS DZ Nerd Font") to use the bold
// and italic faces of that font instead of faking them, so it is read from
// the font file, which is untrusted input: only the table directory and the
// name table are read, with sizes checked.

const (
	maxFontFiles = 3000
	maxNameTable = 1 << 16
)

var familyCache sync.Map // PostScript name → family ("" = not found)

// fontFamilyFor returns the family name of the installed font whose
// PostScript name is ps, looking in dirs (and their subfolders), or "".
func fontFamilyFor(ps string, dirs []string) string {
	if ps == "" {
		return ""
	}
	if v, ok := familyCache.Load(ps); ok {
		return v.(string)
	}
	family := ""
	seen := 0
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || family != "" || seen >= maxFontFiles {
				return filepath.SkipDir
			}
			if d.IsDir() {
				return nil
			}
			switch strings.ToLower(filepath.Ext(path)) {
			case ".ttf", ".otf", ".ttc":
			default:
				return nil
			}
			seen++
			if f := familyInFile(path, ps); f != "" {
				family = f
				return filepath.SkipAll
			}
			return nil
		})
		if family != "" {
			break
		}
	}
	familyCache.Store(ps, family)
	return family
}

// familyInFile returns the family of the face named ps in a font file (a
// collection can hold several), or "".
func familyInFile(path, ps string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	head := make([]byte, 12)
	if _, err := f.ReadAt(head, 0); err != nil {
		return ""
	}
	offsets := []uint32{0}
	if string(head[:4]) == "ttcf" {
		n := binary.BigEndian.Uint32(head[8:12])
		if n == 0 || n > 64 {
			return ""
		}
		b := make([]byte, 4*n)
		if _, err := f.ReadAt(b, 12); err != nil {
			return ""
		}
		offsets = offsets[:0]
		for i := uint32(0); i < n; i++ {
			offsets = append(offsets, binary.BigEndian.Uint32(b[4*i:]))
		}
	}
	for _, off := range offsets {
		if family := familyInFace(f, int64(off), ps); family != "" {
			return family
		}
	}
	return ""
}

func familyInFace(r io.ReaderAt, at int64, ps string) string {
	head := make([]byte, 12)
	if _, err := r.ReadAt(head, at); err != nil {
		return ""
	}
	numTables := int(binary.BigEndian.Uint16(head[4:6]))
	if numTables == 0 || numTables > 128 {
		return ""
	}
	dir := make([]byte, 16*numTables)
	if _, err := r.ReadAt(dir, at+12); err != nil {
		return ""
	}
	for i := 0; i < numTables; i++ {
		rec := dir[16*i:]
		if string(rec[:4]) != "name" {
			continue
		}
		off := binary.BigEndian.Uint32(rec[8:12])
		length := binary.BigEndian.Uint32(rec[12:16])
		if length < 6 || length > maxNameTable {
			return ""
		}
		table := make([]byte, length)
		if _, err := r.ReadAt(table, int64(off)); err != nil {
			return ""
		}
		names := parseNameTable(table)
		if names[6] != ps {
			return ""
		}
		if names[16] != "" { // typographic family groups all the weights
			return names[16]
		}
		return names[1]
	}
	return ""
}

// parseNameTable returns the family (1), PostScript name (6) and typographic
// family (16), preferring the Unicode or Windows entries.
func parseNameTable(t []byte) map[uint16]string {
	out := map[uint16]string{}
	count := int(binary.BigEndian.Uint16(t[2:4]))
	strs := int(binary.BigEndian.Uint16(t[4:6]))
	for i := 0; i < count; i++ {
		at := 6 + 12*i
		if at+12 > len(t) {
			break
		}
		platform := binary.BigEndian.Uint16(t[at:])
		id := binary.BigEndian.Uint16(t[at+6:])
		n := int(binary.BigEndian.Uint16(t[at+8:]))
		off := strs + int(binary.BigEndian.Uint16(t[at+10:]))
		if (id != 1 && id != 6 && id != 16) || off+n > len(t) {
			continue
		}
		raw := t[off : off+n]
		var s string
		switch platform {
		case 0, 3: // UTF-16BE
			u := make([]uint16, len(raw)/2)
			for j := range u {
				u[j] = binary.BigEndian.Uint16(raw[2*j:])
			}
			s = string(utf16.Decode(u))
		case 1: // Mac Roman; names are ASCII in practice
			s = string(raw)
		default:
			continue
		}
		if _, have := out[id]; !have || platform != 1 {
			out[id] = s
		}
	}
	return out
}
