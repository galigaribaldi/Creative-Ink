package core

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// A .latexmkrc is Perl code: Creative-ink never runs it unless the user
// trusts it (trust.go). ParseLatexmkrc only reads its text for the traces of
// how the project is meant to be compiled (engine, bibliography,
// shell-escape, output folder), so an import can keep the engine and a
// failed compilation can say what the rc expected (docs/MAP.md §4.7).

// LatexmkrcHints is what a .latexmkrc says about the build. Empty fields:
// the rc does not say (or says it in a way a text scan cannot follow).
type LatexmkrcHints struct {
	File string `json:"file"` // .latexmkrc or latexmkrc
	// Engine is pdflatex, xelatex or lualatex, from $pdf_mode (1, 4, 5) or
	// a -pdf/-xelatex/-lualatex in @default_options. EngineFrom quotes it.
	Engine     string `json:"engine"`
	EngineFrom string `json:"engineFrom"`
	// ShellEscape: an engine command enables \write18 (--shell-escape,
	// -enable-write18). Creative-ink never passes it (pending decision).
	ShellEscape bool `json:"shellEscape"`
	// BibtexUse is $bibtex_use (-1 = not set): 0 never runs BibTeX/Biber,
	// 1/1.5 only with the .bib present, 2 always.
	BibtexUse float64 `json:"bibtexUse"`
	Biber     bool    `json:"biber"` // $biber is set
	// OutDir / AuxDir: $out_dir / $aux_dir. With them the PDF is not next
	// to the .tex, where the preview and SyncTeX look for it.
	OutDir    string `json:"outDir"`
	AuxDir    string `json:"auxDir"`
	ForceMode bool   `json:"forceMode"` // $force_mode = 1: keeps going after errors
}

// maxRCBytes bounds what is read of a .latexmkrc.
const maxRCBytes = 256 << 10

var (
	rcPDFMode    = regexp.MustCompile(`\$pdf_mode\s*=\s*(\d+)`)
	rcEngineCmd  = regexp.MustCompile(`\$(pdflatex|xelatex|lualatex)\s*=\s*(?:q\{([^}]*)\}|'([^']*)'|"([^"]*)")`)
	rcBibtexUse  = regexp.MustCompile(`\$bibtex_use\s*=\s*([0-9.]+)`)
	rcBiber      = regexp.MustCompile(`\$biber\s*=`)
	rcDir        = regexp.MustCompile(`\$(out_dir|aux_dir|outdir|auxdir)\s*=\s*(?:'([^']*)'|"([^"]*)")`)
	rcForceMode  = regexp.MustCompile(`\$force_mode\s*=\s*([1-9])`)
	rcDefaultOpt = regexp.MustCompile(`@default_options\s*=\s*\(([^)]*)\)`)
	rcShellFlag  = regexp.MustCompile(`(?:^|\s)-{1,2}(?:shell-escape|enable-write18)(?:\s|$)`)
)

// pdfModeEngines: latexmk's $pdf_mode values that produce a PDF directly.
var pdfModeEngines = map[string]string{"1": "pdflatex", "4": "lualatex", "5": "xelatex"}

// ParseLatexmkrc reads the build hints of a .latexmkrc text.
func ParseLatexmkrc(text string) LatexmkrcHints {
	h := LatexmkrcHints{BibtexUse: -1}
	code := stripPerlComments(text)
	if m := lastMatch(rcPDFMode, code); m != nil {
		if engine, ok := pdfModeEngines[m[1]]; ok {
			h.Engine, h.EngineFrom = engine, "$pdf_mode = "+m[1]
		}
	}
	if m := lastMatch(rcDefaultOpt, code); m != nil {
		for _, flag := range []struct{ opt, engine string }{{"-pdf", "pdflatex"}, {"-xelatex", "xelatex"}, {"-lualatex", "lualatex"}} {
			if regexp.MustCompile(`['"]` + flag.opt + `['"]`).MatchString(m[1]) {
				h.Engine, h.EngineFrom = flag.engine, "@default_options ("+flag.opt+")"
			}
		}
	}
	for _, m := range rcEngineCmd.FindAllStringSubmatch(code, -1) {
		if rcShellFlag.MatchString(m[2] + m[3] + m[4]) {
			h.ShellEscape = true
		}
	}
	if m := lastMatch(rcBibtexUse, code); m != nil {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			h.BibtexUse = v
		}
	}
	h.Biber = rcBiber.MatchString(code)
	for _, m := range rcDir.FindAllStringSubmatch(code, -1) {
		dir := m[2] + m[3]
		if strings.HasPrefix(m[1], "out") {
			h.OutDir = dir
		} else {
			h.AuxDir = dir
		}
	}
	h.ForceMode = rcForceMode.MatchString(code)
	return h
}

// ReadLatexmkrcHints reads the rc latexmk would use in dir (.latexmkrc
// first, as latexmk does). ok is false without one.
func ReadLatexmkrcHints(dir string) (LatexmkrcHints, bool) {
	for _, name := range []string{".latexmkrc", "latexmkrc"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(f, maxRCBytes))
		f.Close()
		if err != nil {
			continue
		}
		h := ParseLatexmkrc(string(data))
		h.File = name
		return h, true
	}
	return LatexmkrcHints{}, false
}

// Summary lists the hints for people ("motor xelatex ($pdf_mode = 5),
// --shell-escape, BibTeX ($bibtex_use = 1)"), "" if there are none.
func (h LatexmkrcHints) Summary() string {
	var parts []string
	if h.Engine != "" {
		parts = append(parts, fmt.Sprintf("motor %s (%s)", h.Engine, h.EngineFrom))
	}
	if h.ShellEscape {
		parts = append(parts, "--shell-escape")
	}
	switch {
	case h.BibtexUse == 0:
		parts = append(parts, "sin bibliografía ($bibtex_use = 0)")
	case h.BibtexUse > 0:
		parts = append(parts, fmt.Sprintf("bibliografía ($bibtex_use = %s)", strconv.FormatFloat(h.BibtexUse, 'f', -1, 64)))
	}
	if h.Biber {
		parts = append(parts, "Biber")
	}
	if h.OutDir != "" {
		parts = append(parts, "salida en "+h.OutDir)
	}
	if h.AuxDir != "" {
		parts = append(parts, "auxiliares en "+h.AuxDir)
	}
	if h.ForceMode {
		parts = append(parts, "$force_mode")
	}
	return strings.Join(parts, ", ")
}

// FailureHints explains, after a failed compilation in dir, what its rc
// expected and Creative-ink did not do. noRC: latexmk ran with -norc (an
// untrusted rc); viaCI: `ci compile`, which never reads the rc. "" when
// there is nothing to add.
func FailureHints(dir string, noRC, viaCI bool) string {
	h, ok := ReadLatexmkrcHints(dir)
	if !ok {
		return ""
	}
	var lines []string
	switch {
	case viaCI:
		lines = append(lines, fmt.Sprintf("· ci compile no lee %s: usa el motor configurado (ci config get compile.engine).", h.File))
	case noRC:
		lines = append(lines, fmt.Sprintf("· Se compiló con -norc: %s no se usó porque no es de confianza (ci trust add).", h.File))
	}
	if h.ShellEscape {
		lines = append(lines, fmt.Sprintf("· %s activa --shell-escape (minted, externalización de TikZ…). Creative-ink no lo pasa: "+
			"si faltan figuras externalizadas o la caché de minted, el documento no compilará igual.", h.File))
	}
	if h.ForceMode {
		lines = append(lines, fmt.Sprintf("· %s pide $force_mode (seguir pese a los errores). Creative-ink compila con "+
			"-halt-on-error: se detiene en el primer error, que es el que hay que corregir.", h.File))
	}
	if (h.OutDir != "" || h.AuxDir != "") && !noRC && !viaCI {
		lines = append(lines, fmt.Sprintf("· %s escribe la salida en otra carpeta ($out_dir/$aux_dir): la vista previa y SyncTeX "+
			"buscan el PDF junto al .tex.", h.File))
	}
	if len(lines) == 0 {
		return ""
	}
	header := "Pistas del " + h.File
	if s := h.Summary(); s != "" {
		header += " (" + s + ")"
	}
	return header + ":\n" + strings.Join(lines, "\n")
}

// stripPerlComments drops # comments outside quotes (enough for the
// assignments a .latexmkrc usually has; regexes with # are rare there).
func stripPerlComments(text string) string {
	var b strings.Builder
	for _, line := range strings.Split(text, "\n") {
		var quote rune
		cut := len(line)
		for i, r := range line {
			switch {
			case quote != 0:
				if r == quote && (i == 0 || line[i-1] != '\\') {
					quote = 0
				}
			case r == '\'' || r == '"':
				quote = r
			case r == '#':
				cut = i
			}
			if cut != len(line) {
				break
			}
		}
		b.WriteString(line[:cut])
		b.WriteByte('\n')
	}
	return b.String()
}

// lastMatch: in Perl the last assignment wins.
func lastMatch(re *regexp.Regexp, s string) []string {
	all := re.FindAllStringSubmatch(s, -1)
	if len(all) == 0 {
		return nil
	}
	return all[len(all)-1]
}
