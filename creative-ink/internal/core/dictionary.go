package core

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const ProjectDictionaryFile = "diccionario-creative-ink.tex"
const dictionaryFallback = `\providecommand\babelhyphenation[2][]{\hyphenation{#2}}`
const dictionaryHeader = `% Diccionario de Creative-ink: ci dictionary add|remove|list.
% Para LaTeX, en el preámbulo (después de babel/polyglossia): \input{diccionario-creative-ink}
% Las líneas "%! palabras[...]" son solo para el corrector; \babelhyphenation dice a LaTeX dónde cortar.
` + dictionaryFallback + "\n"

var (
	ErrDictionarySyntax = errors.New("sintaxis de diccionario no válida")
	ErrBadWord          = errors.New("palabra no válida")
	dictionaryLang      = regexp.MustCompile(`^[a-z]{2,20}$`)
	dictionaryWord      = regexp.MustCompile(`^\p{L}[\p{L}\p{M}'’]*(-[\p{L}\p{M}'’]+)*$`)
	dictionaryComment   = regexp.MustCompile(`^%! (palabras|cortes)(?:\[([a-z]{2,20})\])?:\s*(.*)$`)
	dictionaryCuts      = regexp.MustCompile(`^\\(?:babelhyphenation\[([a-z]{2,20})\]|hyphenation)\{([^{}]*)\}$`)
	dictionaryInput     = regexp.MustCompile(`\\(?:input|include)\s*\{\s*(?:\./)?diccionario-creative-ink(?:\.tex)?\s*\}`)
)

type dictionaryEntry struct {
	form        string
	commentCuts bool
}

type Dictionary struct {
	byLang  map[string]map[string]dictionaryEntry
	anyLang map[string]bool
}

func dictionaryKey(word string) string { return strings.ToLower(strings.ReplaceAll(word, "-", "")) }

func validDictionaryWord(word string) bool {
	return utf8.RuneCountInString(word) <= 64 && dictionaryWord.MatchString(word)
}

func (d Dictionary) Contains(lang, word string) bool {
	key := dictionaryKey(word)
	if lang == "" {
		return d.anyLang[key]
	}
	_, ok := d.byLang[lang][key]
	return ok
}

func (d Dictionary) Words() map[string][]string {
	result := make(map[string][]string)
	for lang, entries := range d.byLang {
		for _, e := range entries {
			result[lang] = append(result[lang], e.form)
		}
		sort.Strings(result[lang])
	}
	return result
}

func (d Dictionary) put(lang, word string, comment bool) {
	if d.byLang[lang] == nil {
		d.byLang[lang] = map[string]dictionaryEntry{}
	}
	key := dictionaryKey(word)
	if d.byLang[lang][key].form == "" || strings.Contains(word, "-") {
		d.byLang[lang][key] = dictionaryEntry{word, comment}
	}
	d.anyLang[key] = true
}

func LoadDictionary(path string) (Dictionary, error) {
	d := Dictionary{map[string]map[string]dictionaryEntry{}, map[string]bool{}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return d, nil
	}
	if err != nil {
		return Dictionary{}, err
	}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == dictionaryFallback {
			continue
		}
		var lang, words string
		commentCuts := false
		switch {
		case strings.HasPrefix(line, "%! palabras"), strings.HasPrefix(line, "%! cortes"):
			m := dictionaryComment.FindStringSubmatch(line)
			if m != nil {
				lang, words, commentCuts = m[2], m[3], m[1] == "cortes"
			} else {
				return Dictionary{}, fmt.Errorf("%s:%d: %w", filepath.Base(path), i+1, ErrDictionarySyntax)
			}
		case strings.HasPrefix(line, "%"):
			continue
		default:
			m := dictionaryCuts.FindStringSubmatch(line)
			if m == nil {
				return Dictionary{}, fmt.Errorf("%s:%d: %w", filepath.Base(path), i+1, ErrDictionarySyntax)
			}
			lang, words = m[1], m[2]
		}
		for _, word := range strings.Fields(words) {
			if !validDictionaryWord(word) {
				return Dictionary{}, fmt.Errorf("%s:%d: %w: %s", filepath.Base(path), i+1, ErrDictionarySyntax, word)
			}
			d.put(lang, word, commentCuts)
		}
	}
	return d, nil
}

func (d Dictionary) save(path string) error {
	var b strings.Builder
	b.WriteString(dictionaryHeader)
	all := d.Words()
	var langs []string
	for lang := range all {
		langs = append(langs, lang)
	}
	sort.Strings(langs)
	for _, lang := range langs {
		var plain, cuts, comments []string
		for _, word := range all[lang] {
			hyphenated := strings.Contains(word, "-")
			// Without a language, a hyphenated word only goes to \hyphenation
			// (the parser reads it back from there); a plain one never does,
			// because an entry without hyphens forbids breaking the word.
			if lang != "" || !hyphenated {
				plain = append(plain, strings.ReplaceAll(word, "-", ""))
			}
			if hyphenated {
				if d.byLang[lang][dictionaryKey(word)].commentCuts {
					comments = append(comments, word)
				} else {
					cuts = append(cuts, word)
				}
			}
		}
		sort.Strings(plain)
		if len(plain) > 0 && lang == "" {
			fmt.Fprintf(&b, "%%! palabras: %s\n", strings.Join(plain, " "))
		} else if len(plain) > 0 {
			fmt.Fprintf(&b, "%%! palabras[%s]: %s\n", lang, strings.Join(plain, " "))
		}
		if len(comments) > 0 {
			fmt.Fprintf(&b, "%%! cortes[%s]: %s\n", lang, strings.Join(comments, " "))
		}
		if len(cuts) > 0 {
			if lang == "" {
				fmt.Fprintf(&b, "\\hyphenation{%s}\n", strings.Join(cuts, " "))
			} else {
				fmt.Fprintf(&b, "\\babelhyphenation[%s]{%s}\n", lang, strings.Join(cuts, " "))
			}
		}
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".dictionary-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(b.String())
	if err == nil {
		err = f.Chmod(0o644) // CreateTemp makes 0600; the dictionary is a project file
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func editDictionary(path, lang string, words []string, remove, pdflatex bool) (changed, notes []string, err error) {
	if lang != "" && !dictionaryLang.MatchString(lang) {
		return nil, nil, fmt.Errorf("idioma no válido: %q", lang)
	}
	for _, word := range words {
		if !validDictionaryWord(word) {
			return nil, nil, fmt.Errorf("%w: %q", ErrBadWord, word)
		}
	}
	unlock, err := LockFile(path + ".lock")
	if err != nil {
		return nil, nil, err
	}
	defer unlock()
	d, err := LoadDictionary(path)
	if err != nil {
		return nil, nil, err
	}
	for _, word := range words {
		key := dictionaryKey(word)
		if remove {
			found := false
			for l, entries := range d.byLang {
				if lang != "" && l != lang {
					continue
				}
				if _, ok := entries[key]; ok {
					delete(entries, key)
					found = true
				}
			}
			if found {
				changed = append(changed, word)
			}
			continue
		}
		if _, exists := d.byLang[lang][key]; exists {
			continue
		}
		comment := pdflatex && strings.Contains(word, "-") && len(word) != utf8.RuneCountInString(word)
		if comment && lang == "" {
			return nil, nil, errors.New("indica --lang para guardar cortes con acentos como comentario en pdflatex")
		}
		if comment {
			notes = append(notes, fmt.Sprintf("Los cortes de %s se guardaron como comentario para pdflatex.", word))
		}
		d.put(lang, word, comment)
		changed = append(changed, word)
	}
	if len(changed) > 0 {
		if err := d.save(path); err != nil {
			return nil, nil, err
		}
	}
	return changed, notes, nil
}

func AddDictionaryWords(path, lang string, words []string, pdflatex bool) ([]string, []string, error) {
	return editDictionary(path, lang, words, false, pdflatex)
}

func RemoveDictionaryWords(path, lang string, words []string) ([]string, error) {
	removed, _, err := editDictionary(path, lang, words, true, false)
	return removed, err
}

func DocumentInputsDictionary(root string) bool {
	pre, _ := spellPreamble(root)
	return dictionaryInput.MatchString(pre)
}
