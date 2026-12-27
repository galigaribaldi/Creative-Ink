package core

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

type SpellWord struct {
	Word         string
	Line, Column int
	Lang         string
}

type SpellChecker func(context.Context, string, []string) (map[string][]string, error)
type SpellIssue struct {
	Line, Column int
	Word, Lang   string
	Guesses      []string
}

type SpellFileReport struct {
	Path, Rel string
	Issues    []SpellIssue
}

type SpellReport struct {
	Root                  string
	Languages             DocLanguages
	Files                 []SpellFileReport
	Total, Words          int
	Truncated             bool
	Unchecked, DictErrors []string
}

var ErrSpellLanguage = errors.New("el corrector no tiene ese idioma")

type spellCursor struct {
	text           string
	pos, line, col int
}

func (c *spellCursor) advance(n int) {
	end := c.pos + n
	for c.pos < end {
		r, w := utf8.DecodeRuneInString(c.text[c.pos:])
		c.pos += w
		if r == '\n' {
			c.line++
			c.col = 1
		} else {
			c.col++
		}
	}
}

func (c *spellCursor) rest() string { return c.text[c.pos:] }

func (c *spellCursor) space() {
	for {
		s := c.rest()
		c.advance(len(s) - len(strings.TrimLeft(s, " \t\r\n")))
		if !strings.HasPrefix(c.rest(), "%") {
			return
		}
		c.until("\n")
	}
}

func (c *spellCursor) group(open, close byte) string {
	c.space()
	s := c.rest()
	if len(s) == 0 || s[0] != open {
		return ""
	}
	depth := 1
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '%':
			n := strings.IndexByte(s[i:], '\n')
			if n < 0 {
				c.advance(len(s))
				return ""
			}
			i += n
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				c.advance(i + 1)
				return strings.TrimSpace(s[1:i])
			}
		}
	}
	c.advance(len(s))
	return ""
}

func (c *spellCursor) options() {
	c.space()
	for strings.HasPrefix(c.rest(), "[") {
		c.group('[', ']')
		c.space()
	}
}

func (c *spellCursor) until(delim string) {
	s := c.rest()
	i := strings.Index(s, delim)
	if i < 0 {
		c.advance(len(s))
	} else {
		c.advance(i + len(delim))
	}
}

func skipSpellEnv(env string) bool {
	switch strings.TrimSuffix(env, "*") {
	case "equation", "align", "alignat", "flalign", "gather", "multline", "eqnarray", "math", "displaymath", "split", "aligned", "gathered", "verbatim", "lstlisting", "minted", "comment":
		return true
	}
	return false
}

func (c *spellCursor) word() (string, bool) {
	s := c.rest()
	n, count := 0, 0
	digit, lower := false, false
scanWord:
	for n < len(s) {
		r, w := utf8.DecodeRuneInString(s[n:])
		switch {
		case unicode.IsLetter(r):
			count++
			lower = lower || !unicode.IsUpper(r)
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsMark(r):
		case r == '\'' || r == '’':
			next, _ := utf8.DecodeRuneInString(s[n+w:])
			if !unicode.IsLetter(next) {
				break scanWord
			}
		default:
			break scanWord
		}
		n += w
	}
	c.advance(n)
	return s[:n], count > 1 && !digit && lower
}

type spellScanner struct {
	spellCursor
	root, body, finished bool
	depth                int
	lang, mathEnd        string
	langs                DocLanguages
	scopes               map[int]string
	environments         []string
	include              func(string, string)
}

func (c *spellCursor) skipVerb() {
	s := c.rest()

	if len(s) > 0 {
		_, w := utf8.DecodeRuneInString(s)
		delim := s[:w]
		c.advance(w)
		line, _, _ := strings.Cut(c.rest(), "\n")
		if i := strings.Index(line, delim); i >= 0 {
			c.advance(i + w)
		} else {
			c.advance(len(line))
		}
	}
}

func (c *spellScanner) command() {
	c.advance(1)
	s := c.rest()
	if len(s) == 0 {
		return
	}
	n := 0
	for n < len(s) && (s[n] >= 'a' && s[n] <= 'z' || s[n] >= 'A' && s[n] <= 'Z') {
		n++
	}
	if n == 0 {
		if s[0] == '(' {
			c.mathEnd = `\)`
		} else if s[0] == '[' {
			c.mathEnd = `\]`
		}
		_, w := utf8.DecodeRuneInString(s)
		c.advance(w)
		return
	}
	cmd := s[:n]
	c.advance(n)
	if strings.HasPrefix(c.rest(), "*") {
		c.advance(1)
	}
	if cmd == "verb" {
		c.skipVerb()
		return
	}
	c.options()
	switch cmd {
	case "begin", "end":
		env := c.group('{', '}')
		switch {
		case c.root && env == "document":
			if cmd == "end" {
				c.finished = true
				return
			}
			c.body = true
		case cmd == "begin" && skipSpellEnv(env):
			c.until(`\end{` + env + "}")
		case env == "otherlanguage" || env == "otherlanguage*":
			if cmd == "begin" {
				c.environments = append(c.environments, c.lang)
				c.lang = c.group('{', '}')
			} else if n := len(c.environments); n > 0 {
				c.lang = c.environments[n-1]
				c.environments = c.environments[:n-1]
			}
		}
	case "input", "include", "subfile":
		arg := c.group('{', '}')
		if c.body {
			c.include(arg, c.lang)
		}
	case "selectlanguage":
		c.lang = c.group('{', '}')
	case "newcommand", "renewcommand":
		if strings.HasPrefix(c.rest(), `\`) {
			c.advance(1)
			s := c.rest()
			c.advance(len(s) - len(strings.TrimLeftFunc(s, unicode.IsLetter)))
		} else {
			c.group('{', '}')
		}
		c.options()
		c.group('{', '}')
	case "setlength", "refrange", "crefrange", "Crefrange", "cpagerefrange", "Cpagerefrange":
		c.group('{', '}')
		c.group('{', '}')
	case "url", "href", "includegraphics", "usepackage", "documentclass", "bibliography", "bibliographystyle", "addbibresource", "graphicspath", "color", "textcolor", "label":
		c.group('{', '}')
	default:
		name := strings.TrimPrefix(cmd, "text")
		switch {
		case cmd == "foreignlanguage", name != cmd && LanguageName(name, c.langs) != "":
			if cmd == "foreignlanguage" {
				name = c.group('{', '}')
			}
			c.space()
			if strings.HasPrefix(c.rest(), "{") {
				c.scopes[c.depth+1] = c.lang
				c.lang = name
			}
		case strings.Contains(strings.ToLower(cmd), "cite") && strings.HasSuffix(cmd, "s"):
			for strings.HasPrefix(c.rest(), "{") {
				c.group('{', '}')
				c.options()
			}
		case strings.Contains(strings.ToLower(cmd), "cite") || strings.HasSuffix(strings.ToLower(cmd), "ref"):
			c.group('{', '}')
		}
	}
}

func scanSpell(ctx context.Context, source string, root bool, lang string, langs DocLanguages, include func(string, string), emit func(SpellWord)) error {
	c := spellScanner{spellCursor: spellCursor{text: source, line: 1, col: 1}, root: root, body: !root, lang: lang, langs: langs, scopes: map[int]string{}, include: include}
	for c.pos < len(source) {
		if err := ctx.Err(); err != nil {
			return err
		}
		s := c.rest()
		if s[0] == '%' {
			c.until("\n")
			continue
		}
		if c.mathEnd != "" {
			if strings.HasPrefix(s, c.mathEnd) {
				c.advance(len(c.mathEnd))
				c.mathEnd = ""
			} else {
				if s[0] == '\\' && len(s) > 1 {
					c.advance(1)
				}
				_, w := utf8.DecodeRuneInString(c.rest())
				c.advance(w)
			}
			continue
		}
		switch s[0] {
		case '$':
			c.mathEnd = "$"
			if strings.HasPrefix(s, "$$") {
				c.mathEnd = "$$"
			}
			c.advance(len(c.mathEnd))
		case '{':
			c.depth++
			c.advance(1)
		case '}':
			if old, ok := c.scopes[c.depth]; ok {
				c.lang = old
				delete(c.scopes, c.depth)
			}
			if c.depth > 0 {
				c.depth--
			}
			c.advance(1)
		case '\\':
			c.command()
			if c.finished {
				return nil
			}
		default:
			r, w := utf8.DecodeRuneInString(s)
			if c.body && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
				line, col := c.line, c.col
				word, ok := c.word()
				if ok {
					l := c.lang
					if l == c.langs.Main {
						l = ""
					}
					emit(SpellWord{word, line, col, l})
				}
			} else {
				c.advance(w)
			}
		}
	}
	return nil
}

func CheckSpelling(ctx context.Context, folder, root, only string, dicts []Dictionary, check SpellChecker) (SpellReport, error) {
	var report SpellReport
	if err := ctx.Err(); err != nil {
		return report, err
	}
	resolved, err := ResolveInFolder(folder, root)
	if err != nil {
		return report, err
	}
	first := resolved
	if only != "" {
		first, err = ResolveInFolder(folder, only)
		if err != nil {
			return report, err
		}
	}
	if check == nil {
		return report, errors.New("corrector ortográfico no disponible")
	}
	report.Root = resolved
	report.Languages = DocumentLanguages(resolved)
	// The callback sees files in inclusion order, even when a parent has no prose
	// before its first include. A second pass is needed only for misspellings.
	walk := func(startFile func(string) func(SpellWord, string)) error {
		inherited := ""
		skip := func(path string) bool { return filepath.Base(path) == ProjectDictionaryFile }
		truncated, err := walkTeXFiles(ctx, folder, resolved, first, skip, func(path, source string, visit func(string)) error {
			emit := startFile(path)
			include := func(arg, lang string) {
				if only != "" {
					return
				}
				old := inherited
				inherited = lang
				visit(arg)
				inherited = old
			}
			return scanSpell(ctx, source, path == resolved, inherited, report.Languages, include, func(w SpellWord) {
				name := w.Lang
				if name == "" {
					name = report.Languages.Main
				}
				code := LanguageCode(name)
				if code == "" {
					code = name
				}
				emit(w, code)
			})
		})
		report.Truncated = report.Truncated || truncated
		return err
	}
	type batch struct {
		words       []string
		seen        map[string]bool
		occurrences int
		bad         map[string][]string
	}
	batches := map[string]*batch{}
	var codes []string
	unique := 0
	collect := func(w SpellWord, code string) {
		for _, d := range dicts {
			if d.Contains("", w.Word) {
				return
			}
		}
		b := batches[code]
		if b == nil || !b.seen[w.Word] {
			if unique >= 20000 {
				report.Truncated = true
				return
			}
			if b == nil {
				code = strings.Clone(code)
				b = &batch{seen: map[string]bool{}}
				batches[code] = b
				codes = append(codes, code)
			}
			word := strings.Clone(w.Word)
			b.words = append(b.words, word)
			b.seen[word] = true
			unique++
		}
		b.occurrences++
	}
	if err := walk(func(string) func(SpellWord, string) { return collect }); err != nil {
		return report, err
	}
	hasIssues := false
	for _, code := range codes {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		b := batches[code]
		if code != "" && LanguageCode(code) == "" {
			report.Unchecked = append(report.Unchecked, code)
			continue
		}
		bad, err := check(ctx, code, b.words)
		if errors.Is(err, ErrSpellLanguage) {
			report.Unchecked = append(report.Unchecked, code)
			continue
		}
		if err != nil {
			return report, fmt.Errorf("revisión ortográfica: %w", err)
		}
		b.bad = bad
		report.Words += b.occurrences
		hasIssues = hasIssues || len(bad) > 0
	}
	if !hasIssues {
		return report, ctx.Err()
	}
	var files []*SpellFileReport
	err = walk(func(path string) func(SpellWord, string) {
		// ResolveInFolder already checked both paths are on the same volume.
		rel, _ := filepath.Rel(folder, path)
		file := &SpellFileReport{Path: path, Rel: rel}
		files = append(files, file)
		return func(w SpellWord, code string) {
			b := batches[code]
			if b == nil {
				return
			}
			guesses, bad := b.bad[w.Word]
			if !bad {
				return
			}
			if report.Total >= 2000 {
				report.Truncated = true
				return
			}
			file.Issues = append(file.Issues, SpellIssue{w.Line, w.Column, strings.Clone(w.Word), strings.Clone(w.Lang), guesses})
			report.Total++
		}
	})
	for _, file := range files {
		if len(file.Issues) > 0 {
			report.Files = append(report.Files, *file)
		}
	}
	return report, err
}
