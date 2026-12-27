package core

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSpellExclusions(t *testing.T) {
	snippets := []string{
		"% ignored words\n", `$ignored$ $$ignored$$ \(ignored\) \[ignored\]`,
		`\verb|ignored| \verb*+ignored+`,
		`\label{ignored}\ref{ignored}\eqref{ignored}\autoref{ignored}\pageref{ignored}\citep[ignored][ignored]{ignored}\parencite{ignored}`,
		`\input{ignored}\include{ignored}\subfile{ignored}\includegraphics[ignored]{ignored}\usepackage[ignored]{ignored}\documentclass{ignored}`,
		`\url{ignored}\href{ignored}{}\bibliography{ignored}\bibliographystyle{ignored}\addbibresource{ignored}\graphicspath{{ignored/}}`,
		`\newcommand{\ignored}[2][ignored]{ignored{ignored}}\renewcommand\ignored[1]{ignored}\setlength{\ignored}{ignored}`,
		`\color[ignored]{ignored}\textcolor{ignored}{}\section[ignored]{}\begin{ignored}\end{ignored}`,
		`x ABC xx2 2xx é`,
	}
	for _, env := range []string{"equation", "align*", "verbatim", "lstlisting", "minted", "comment"} {
		snippets = append(snippets, `\begin{`+env+`}ignored \input{hidden}\end{`+env+"}")
	}
	for _, s := range snippets {
		var got []string
		err := scanSpell(t.Context(), "antes "+s+" después", false, "", DocLanguages{}, func(string, string) {}, func(w SpellWord) { got = append(got, w.Word) })
		if err != nil || !reflect.DeepEqual(got, []string{"antes", "después"}) {
			t.Errorf("%s: %v %v", s, got, err)
		}
	}
}

func TestSpellProject(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	child := filepath.Join(dir, "child.tex")
	writeFile(t, root, `\usepackage[english,french,spanish]{babel}
preámbulo
\begin{document}
áé errór peri-urbano aceptada errór
\foreignlanguage{english}{wrong \textbf{word}} \textenglish{wrong}
\begin{otherlanguage*}{french}bonsoir\end{otherlanguage*}
\input{child}\subfile{child}\include{diccionario-creative-ink}
\selectlanguage{english}ending
\end{document} final`)
	writeFile(t, child, `niños \input{main}`)
	writeFile(t, filepath.Join(dir, ProjectDictionaryFile), "invisible")
	d := Dictionary{map[string]map[string]dictionaryEntry{}, map[string]bool{}}
	d.put("french", "aceptada", false)
	calls := map[string][]string{}
	checker := func(ctx context.Context, lang string, words []string) (map[string][]string, error) {
		if _, exists := calls[lang]; exists {
			t.Fatalf("second call for %s", lang)
		}
		calls[lang] = words
		if lang == "fr" {
			return nil, ErrSpellLanguage
		}
		return map[string][]string{"errór": {"error"}, "wrong": nil, "niños": nil}, nil
	}
	report, err := CheckSpelling(t.Context(), dir, root, "", []Dictionary{d}, checker)
	want := map[string][]string{"es": {"áé", "errór", "peri", "urbano", "niños"}, "en": {"wrong", "word", "ending"}, "fr": {"bonsoir"}}
	if err != nil || !reflect.DeepEqual(calls, want) || !reflect.DeepEqual(report.Unchecked, []string{"fr"}) || report.Total != 5 || len(report.Files) != 2 {
		t.Fatalf("%+v calls %v err %v", report, calls, err)
	}
	issues := report.Files[0].Issues
	if report.Files[0].Rel != "main.tex" || report.Files[1].Path != child || issues[0].Line != 4 || issues[0].Column != 4 || issues[0].Lang != "" || issues[2].Lang != "english" {
		t.Fatal(report.Files)
	}
	calls = map[string][]string{}
	report, err = CheckSpelling(t.Context(), dir, root, child, nil, checker)
	if err != nil || !reflect.DeepEqual(calls, map[string][]string{"es": {"niños"}}) || report.Total != 1 {
		t.Fatal(report, calls, err)
	}
}

func TestSpellErrorsAndLimits(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	writeFile(t, root, `\begin{document}`+strings.Repeat(" wrong", 2001))
	checker := func(context.Context, string, []string) (map[string][]string, error) {
		return map[string][]string{"wrong": nil}, nil
	}
	r, err := CheckSpelling(t.Context(), dir, root, "", nil, checker)
	if err != nil || r.Total != 2000 || !r.Truncated || r.Words != 2001 {
		t.Fatalf("total=%d words=%d truncated=%v err=%v", r.Total, r.Words, r.Truncated, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := CheckSpelling(ctx, dir, root, "", nil, checker); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	failure := errors.New("error simulado")
	if _, err := CheckSpelling(t.Context(), dir, root, "", nil, func(context.Context, string, []string) (map[string][]string, error) { return nil, failure }); !errors.Is(err, failure) {
		t.Fatal(err)
	}
}

func TestSpellUniqueWordLimit(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "main.tex")
	var source strings.Builder
	source.WriteString(`\begin{document}`)
	// Base-26 suffixes generate distinct words without digits.
	for i := 0; i < 20001; i++ {
		source.WriteString(" word")
		for n := i; ; n /= 26 {
			source.WriteByte(byte('a' + n%26))
			if n < 26 {
				break
			}
		}
	}
	writeFile(t, root, source.String())
	calls := 0
	report, err := CheckSpelling(t.Context(), dir, root, "", nil, func(_ context.Context, lang string, words []string) (map[string][]string, error) {
		calls++
		if lang != "" || len(words) != 20000 {
			t.Fatalf("lang %q, unique words %d", lang, len(words))
		}
		return nil, nil
	})
	if err != nil || calls != 1 || report.Words != 20000 || !report.Truncated {
		t.Fatal(report, err)
	}
}
