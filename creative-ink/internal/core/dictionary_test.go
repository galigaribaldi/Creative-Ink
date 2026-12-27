package core

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestDictionaryRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user", ProjectDictionaryFile)
	d, err := LoadDictionary(path)
	if err != nil || len(d.Words()) != 0 {
		t.Fatal(d, err)
	}
	added, notes, err := AddDictionaryWords(path, "spanish", []string{"periurbano", "Sub-cen-tros", "clús-ter", "SUBCENTROS"}, true)
	if err != nil || len(added) != 3 || len(notes) != 1 {
		t.Fatal(added, notes, err)
	}
	d, err = LoadDictionary(path)
	if err != nil || !reflect.DeepEqual(d.Words()["spanish"], []string{"Sub-cen-tros", "clús-ter", "periurbano"}) || !d.Contains("", "sUbcentros") || !d.Contains("spanish", "PE-RIURBANO") {
		t.Fatal(d, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{`\babelhyphenation[spanish]{Sub-cen-tros}`, `%! cortes[spanish]: clús-ter`, `%! palabras[spanish]: Subcentros clúster periurbano`} {
		if !strings.Contains(string(data), line) {
			t.Errorf("missing %q in %s", line, data)
		}
	}
	removed, err := RemoveDictionaryWords(path, "", []string{"SUBCENTROS", "clúster", "periurbano"})
	if err != nil || len(removed) != 3 {
		t.Fatal(removed, err)
	}
	data, err = os.ReadFile(path)
	if err != nil || strings.Contains(string(data), "[spanish]") {
		t.Fatal(string(data), err)
	}
}

func TestDictionaryValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), ProjectDictionaryFile)
	for _, word := range []string{`\foo`, "a}b", "x-", strings.Repeat("é", 65)} {
		_, _, err := AddDictionaryWords(path, "spanish", []string{"valid", word}, false)
		if !errors.Is(err, ErrBadWord) {
			t.Errorf("%s: %v", word, err)
		}
	}
	src := "% comentario\n" + `\def\x{}`
	writeFile(t, path, src)
	_, err := LoadDictionary(path)
	if !errors.Is(err, ErrDictionarySyntax) || !strings.Contains(err.Error(), ProjectDictionaryFile+":2:") {
		t.Fatal(err)
	}
	_, _, err = AddDictionaryWords(path, "spanish", []string{"bueno"}, false)
	if !errors.Is(err, ErrDictionarySyntax) {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != src {
		t.Fatal(string(data), err)
	}
}

func TestDictionaryConcurrentEdits(t *testing.T) {
	path := filepath.Join(t.TempDir(), "user", ProjectDictionaryFile)
	errs := make(chan error, 2)
	for _, word := range []string{"uno", "dos"} {
		go func() { _, _, err := AddDictionaryWords(path, "spanish", []string{word}, false); errs <- err }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	d, err := LoadDictionary(path)
	if err != nil || !d.Contains("", "uno") || !d.Contains("", "dos") {
		t.Fatal(d, err)
	}
}

func TestDictionaryWithoutLanguage(t *testing.T) {
	path := filepath.Join(t.TempDir(), ProjectDictionaryFile)
	_, _, err := AddDictionaryWords(path, "", []string{"pe-ri"}, false)
	if err != nil {
		t.Fatal(err)
	}
	d, err := LoadDictionary(path)
	if err != nil || !reflect.DeepEqual(d.Words()[""], []string{"pe-ri"}) {
		t.Fatal(d, err)
	}
	if _, _, err := AddDictionaryWords(path, "", []string{"periurbano"}, false); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if strings.Contains(string(data), `\hyphenation{periurbano`) || !strings.Contains(string(data), "%! palabras: periurbano") {
		t.Fatalf("a plain word without language must not forbid hyphenation:\n%s", data)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatal(info, err)
	}
	d, err = LoadDictionary(path)
	if err != nil || !d.Contains("", "Periurbano") || !d.Contains("", "peri") {
		t.Fatal(d, err)
	}
	_, _, err = AddDictionaryWords(path, "", []string{"clús-ter"}, true)
	if err == nil {
		t.Fatal("expected a language for pdflatex cut comments")
	}
}
