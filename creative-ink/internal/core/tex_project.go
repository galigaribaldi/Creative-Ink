package core

import (
	"context"
	"regexp"
	"strings"
)

// TeXStructure is what the `ci` commands need to know about a document
// beyond its root file (docs/MAP.md §4.3.6): the files it pulls in with
// \include (the only ones \includeonly can select) and its TikZ
// externalization prefixes. It is read as text, following \input and
// \include from the root; nothing is run.
type TeXStructure struct {
	// Includes are the \include arguments as written (relative to the
	// root's folder, with "/" and without ".tex"), in document order.
	Includes []string `json:"includes"`
	// TikzExternal: the document calls \tikzexternalize.
	TikzExternal bool `json:"tikzExternal"`
	// TikzPrefixes are the prefixes of \tikzexternalize[prefix=…] and
	// \tikzsetexternalprefix{…}, as written ("" = no prefix: the figures go
	// next to the root, as <job>-figure0.pdf).
	TikzPrefixes []string `json:"tikzPrefixes"`
	Truncated    bool     `json:"truncated"`
}

var (
	texIncludeRE   = regexp.MustCompile(`\\(include|input|subfile)\s*\{([^{}]*)\}`)
	tikzExternRE   = regexp.MustCompile(`\\tikzexternalize\b\s*(?:\[([^\]]*)\])?`)
	tikzPrefixRE   = regexp.MustCompile(`\\tikzsetexternalprefix\s*\{([^{}]*)\}`)
	tikzPrefixOpRE = regexp.MustCompile(`(?:^|,)\s*prefix\s*=\s*(\{[^{}]*\}|[^,]*)`)
)

// ScanTeXStructure reads the document root (inside folder) and the files it
// includes. Comments are ignored.
func ScanTeXStructure(ctx context.Context, folder, root string) (TeXStructure, error) {
	s := TeXStructure{Includes: []string{}, TikzPrefixes: []string{}}
	resolved, err := ResolveInFolder(folder, root)
	if err != nil {
		return s, err
	}
	seenInclude, seenPrefix := map[string]bool{}, map[string]bool{}
	addPrefix := func(p string) {
		p = strings.TrimSpace(strings.Trim(strings.TrimSpace(p), "{}"))
		if !seenPrefix[p] {
			seenPrefix[p] = true
			s.TikzPrefixes = append(s.TikzPrefixes, p)
		}
	}
	s.Truncated, err = walkTeXFiles(ctx, folder, resolved, resolved, nil, func(_, source string, include func(string)) error {
		for _, line := range strings.Split(source, "\n") {
			line = stripTeXComment(line)
			for _, m := range texIncludeRE.FindAllStringSubmatch(line, -1) {
				if m[1] == "include" {
					name := NormalizeIncludeName(m[2])
					if name != "" && !seenInclude[name] {
						seenInclude[name] = true
						s.Includes = append(s.Includes, name)
					}
				}
				include(strings.TrimSpace(m[2]))
			}
			for _, m := range tikzExternRE.FindAllStringSubmatch(line, -1) {
				s.TikzExternal = true
				if p := tikzPrefixOpRE.FindStringSubmatch(m[1]); p != nil {
					addPrefix(p[1])
				}
			}
			for _, m := range tikzPrefixRE.FindAllStringSubmatch(line, -1) {
				addPrefix(m[1])
			}
		}
		return nil
	})
	if s.TikzExternal && len(s.TikzPrefixes) == 0 {
		s.TikzPrefixes = append(s.TikzPrefixes, "")
	}
	return s, err
}

// NormalizeIncludeName writes an \include argument the way \includeonly
// compares it: trimmed, without a leading "./" or ".tex".
func NormalizeIncludeName(arg string) string {
	name := strings.TrimSuffix(strings.TrimSpace(arg), ".tex")
	for strings.HasPrefix(name, "./") {
		name = name[2:]
	}
	return name
}
