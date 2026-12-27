package core

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDocumentLanguages(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want DocLanguages
	}{
		{`\usepackage[activeacute,english,es-noshorthands,spanish]{babel}`, DocLanguages{"spanish", []string{"english"}, "babel"}},
		{`\usepackage[main=english,spanish,english,french]{babel}`, DocLanguages{"english", []string{"spanish", "french"}, "babel"}},
		{"% !TEX spellcheck = es-MX\n" + `\usepackage[english]{babel}`, DocLanguages{"mexican", []string{"english"}, "magic"}},
		{`\setdefaultlanguage{english}\setmainlanguage[variant=mexican]{spanish}\setotherlanguage{german}\setotherlanguages{english,french}`, DocLanguages{"spanish", []string{"english", "german", "french"}, "polyglossia"}},
		{"% " + `\usepackage[english]{babel}` + "\n" + `\begin{document}\setmainlanguage{spanish}`, DocLanguages{}},
		{strings.Repeat("\n", 20) + "% !TEX spellcheck = en\n", DocLanguages{}},
		{strings.Repeat(" ", 256<<10) + `\usepackage[english]{babel}`, DocLanguages{}},
	} {
		p := filepath.Join(t.TempDir(), "doc.tex")
		writeFile(t, p, tc.src)
		if got := DocumentLanguages(p); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("got %+v, want %+v", got, tc.want)
		}
	}
	langs := DocLanguages{"spanish", []string{"english", "ngerman"}, "babel"}
	for input, want := range map[string]string{"en": "english", "de": "ngerman", "french": "", "es": "spanish"} {
		if got := LanguageName(input, langs); got != want {
			t.Errorf("LanguageName(%q) = %q", input, got)
		}
	}
	for n, want := range map[string]string{"en": "en", "es-MX": "es-MX", "american": "en-US", "ukenglish": "en-GB", "brazil": "pt-BR", "other": ""} {
		if LanguageCode(n) != want {
			t.Errorf("LanguageCode(%q)", n)
		}
	}
}

func TestDocumentInputsDictionary(t *testing.T) {
	p := filepath.Join(t.TempDir(), "doc.tex")
	for s, want := range map[string]bool{`\input{diccionario-creative-ink}`: true, `\include {./diccionario-creative-ink.tex}`: true, `% \input{diccionario-creative-ink}`: false, `\begin{document}\input{diccionario-creative-ink}`: false} {
		writeFile(t, p, s)
		if DocumentInputsDictionary(p) != want {
			t.Error(s)
		}
	}
}
