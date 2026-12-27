package ci

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"creative-ink/internal/core"
)

// The first Babel name for a code is also its default in a personal dictionary.
var spellLanguages = []struct{ name, label string }{
	{"spanish", "español"}, {"mexican", "español de México"},
	{"english", "inglés"}, {"american", "inglés estadounidense"}, {"usenglish", "inglés estadounidense"},
	{"british", "inglés británico"}, {"ukenglish", "inglés británico"}, {"french", "francés"},
	{"german", "alemán"}, {"ngerman", "alemán"}, {"portuguese", "portugués"},
	{"brazil", "portugués de Brasil"}, {"brazilian", "portugués de Brasil"},
	{"italian", "italiano"}, {"catalan", "catalán"},
}

func languageLabel(name string) string {
	if name == "" {
		return "idioma del sistema"
	}
	for _, lang := range spellLanguages {
		if lang.name == name || strings.EqualFold(core.LanguageCode(lang.name), name) {
			return lang.label
		}
	}
	return name
}

func languageHeader(langs core.DocLanguages) string {
	header := "Idiomas: " + languageLabel(langs.Main)
	if langs.Main == "" {
		return header
	}
	header += " (principal)"
	for _, lang := range langs.Others {
		header += ", " + languageLabel(lang)
	}
	return header + " · " + langs.Source
}

func projectDictionary(env Env) (string, error) {
	if env.Target == "" {
		return "", fmt.Errorf("No hay documento: abre un .tex o marca el archivo principal (★). %w", core.ErrNoFolder)
	}
	dir := filepath.Dir(env.Target)
	return core.ResolveInFolder(dir, filepath.Join(dir, core.ProjectDictionaryFile))
}

func runSpellCheck(ctx context.Context, args []string, env Env) (string, error) {
	if len(args) < 1 || len(args) > 2 || (args[0] != "ortografia" && args[0] != "ortografía") {
		return "", usage("ci check ortografia [archivo]")
	}
	path, pathErr := projectDictionary(env)
	if errors.Is(pathErr, core.ErrNoFolder) {
		return "", pathErr
	}
	if env.Spell == nil {
		return "", errors.New("El corrector ortográfico solo está disponible en macOS por ahora.")
	}
	folder := env.Location.Folder
	if folder == "" {
		folder = filepath.Dir(env.Target)
	}
	var only string
	if len(args) == 2 {
		if !filepath.IsLocal(args[1]) || !core.IsTeXFile(args[1]) {
			return "", usage("indica un archivo .tex relativo a la carpeta abierta")
		}
		var err error
		only, err = core.ResolveInFolder(folder, filepath.Join(folder, args[1]))
		if err != nil {
			return "", err
		}
	}
	var dicts []core.Dictionary
	var warnings strings.Builder
	if pathErr != nil {
		fmt.Fprintf(&warnings, "⚠ %v\n", pathErr)
	}
	for _, p := range []string{path, env.UserDictionary} {
		if p == "" {
			continue
		}
		dict, err := core.LoadDictionary(p)
		if err != nil {
			fmt.Fprintf(&warnings, "⚠ %s: %v\n", p, err)
			continue
		}
		dicts = append(dicts, dict)
	}
	report, err := core.CheckSpelling(ctx, folder, env.Target, only, dicts, env.Spell)
	if err != nil {
		return warnings.String(), err
	}
	return formatSpellReport(report, warnings.String()), nil
}

func formatSpellReport(report core.SpellReport, warnings string) string {
	var out strings.Builder
	fmt.Fprintln(&out, languageHeader(report.Languages))
	out.WriteString(warnings)
	for _, message := range report.DictErrors {
		fmt.Fprintf(&out, "⚠ %s\n", message)
	}
	seen := make(map[string]map[string]bool)
	words := make(map[string][]string)
	var languages []string
	for _, file := range report.Files {
		fmt.Fprintln(&out, file.Rel)
		for _, issue := range file.Issues {
			lang := issue.Lang
			label := ""
			if lang == report.Languages.Main {
				lang = ""
			}
			if lang != "" {
				label = " [" + lang + "]"
			}
			guesses := strings.Join(issue.Guesses, ", ")
			if guesses == "" {
				guesses = "(sin sugerencias)"
			}
			fmt.Fprintf(&out, "  %d:%d  %s%s → %s\n", issue.Line, issue.Column, issue.Word, label, guesses)
			if seen[lang] == nil {
				seen[lang] = make(map[string]bool)
				languages = append(languages, lang)
			}
			key := strings.ToLower(issue.Word)
			if !seen[lang][key] {
				seen[lang][key] = true
				word := issue.Word
				if strings.ContainsAny(word, "'’") {
					word = `"` + word + `"`
				}
				words[lang] = append(words[lang], word)
			}
		}
	}
	if report.Total == 0 {
		fmt.Fprintf(&out, "✓ Sin errores (%d palabras)\n", report.Words)
	} else {
		fmt.Fprintf(&out, "✗ %d posibles errores en %d archivos\n", report.Total, len(report.Files))
	}
	for _, lang := range report.Unchecked {
		fmt.Fprintf(&out, "⚠ El corrector no tiene %s: instálalo en Ajustes del Sistema → Teclado → Ortografía\n", languageLabel(lang))
	}
	if report.Truncated {
		out.WriteString("⚠ Revisión incompleta: se alcanzó el límite de la revisión.\n")
	}
	for _, lang := range languages {
		options := ""
		if lang != "" {
			options = " --lang " + lang
		}
		if report.Languages.Main == "" {
			options += " --user"
		}
		for group := range slices.Chunk(words[lang], 20) {
			fmt.Fprintf(&out, "Para aceptarlas: ci dictionary add %s%s\n", strings.Join(group, " "), options)
		}
	}
	return out.String()
}
