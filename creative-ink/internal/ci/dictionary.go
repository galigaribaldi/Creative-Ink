package ci

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"creative-ink/internal/core"
)

type dictionaryOptions struct {
	action, lang string
	user         bool
	words        []string
}

func parseDictionary(args []string) (dictionaryOptions, error) {
	var opts dictionaryOptions
	if len(args) == 0 || !slices.Contains([]string{"add", "remove", "list"}, args[0]) {
		return opts, usage("ci dictionary <add|remove|list>")
	}
	opts.action = args[0]
	for i := 1; i < len(args); i++ {
		switch args[i] {
		case "--user":
			if opts.user {
				return opts, usage("--user repetido")
			}
			opts.user = true
		case "--lang":
			if opts.lang != "" || i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return opts, usage("indica un solo idioma con --lang <idioma>")
			}
			i++
			opts.lang = args[i]
		default:
			if strings.HasPrefix(args[i], "--") {
				return opts, usage("opción desconocida %q", args[i])
			}
			opts.words = append(opts.words, args[i])
		}
	}
	if opts.action == "list" {
		if len(opts.words) != 0 || opts.lang != "" {
			return opts, usage("ci dictionary list [--user]")
		}
	} else if len(opts.words) == 0 {
		return opts, usage("ci dictionary %s <palabras…> [--lang <idioma>] [--user]", opts.action)
	}
	return opts, nil
}

func dictionaryLanguage(opts dictionaryOptions, langs core.DocLanguages) (string, error) {
	if opts.lang == "" {
		if opts.action == "remove" {
			return "", nil // Remove from every language.
		}
		if langs.Main == "" && !opts.user {
			return "", errors.New("el documento no declara un idioma principal: decláralo con babel/polyglossia o usa --user")
		}
		return langs.Main, nil
	}
	name := opts.lang
	if !strings.Contains(name, "-") {
		name = strings.ToLower(name)
	}
	if lang := core.LanguageName(name, langs); lang != "" {
		return lang, nil
	}
	if !opts.user {
		return "", fmt.Errorf("%s no está declarado: añádelo a babel/polyglossia o usa --user", languageLabel(opts.lang))
	}
	for _, lang := range spellLanguages {
		if name == lang.name || strings.EqualFold(opts.lang, core.LanguageCode(lang.name)) {
			return lang.name, nil
		}
	}
	return name, nil // Core validates the Babel name before writing.
}

func runDictionary(ctx context.Context, args []string, env Env) (string, error) {
	opts, err := parseDictionary(args)
	if err != nil {
		return "", err
	}
	path := env.UserDictionary
	if !opts.user {
		path, err = projectDictionary(env)
		if err != nil {
			return "", err
		}
	} else if path == "" {
		return "", errors.New("la ruta del diccionario del usuario no está disponible")
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if opts.action == "list" {
		dict, err := core.LoadDictionary(path)
		if err != nil {
			return "", err
		}
		var out strings.Builder
		fmt.Fprintln(&out, path)
		words := dict.Words()
		if len(words) == 0 {
			out.WriteString("El diccionario está vacío\n")
		}
		for _, lang := range slices.Sorted(maps.Keys(words)) {
			fmt.Fprintf(&out, "%-22s  %s\n", languageLabel(lang), strings.Join(words[lang], "  "))
		}
		return out.String(), nil
	}
	lang, err := dictionaryLanguage(opts, core.DocumentLanguages(env.Target))
	if err != nil {
		return "", err
	}
	if opts.action == "remove" {
		removed, err := core.RemoveDictionaryWords(path, lang, opts.words)
		if err != nil {
			return "", err
		}
		if len(removed) == 0 {
			return "Ninguna de esas palabras estaba en el diccionario.\n", nil
		}
		return "Eliminadas: " + strings.Join(removed, ", ") + "\n", nil
	}
	engine, _ := configuredEngine(env.Config, env.Target)
	added, notes, err := core.AddDictionaryWords(path, lang, opts.words, engine == "pdflatex")
	if err != nil {
		return "", err
	}
	var out strings.Builder
	if len(added) > 0 {
		fmt.Fprintln(&out, "Añadidas:", strings.Join(added, ", "))
	}
	key := func(word string) string { return strings.ToLower(strings.ReplaceAll(word, "-", "")) }
	newWords := make(map[string]bool)
	for _, word := range added {
		newWords[key(word)] = true
	}
	var existing []string
	for _, word := range opts.words {
		if !newWords[key(word)] {
			existing = append(existing, word)
		}
	}
	if len(existing) > 0 {
		fmt.Fprintln(&out, "Ya estaban:", strings.Join(existing, ", "))
	}
	for _, note := range notes {
		fmt.Fprintln(&out, note)
	}
	if !opts.user && len(added) > 0 {
		for _, word := range added {
			if strings.Contains(word, "-") && (engine != "pdflatex" || len(word) == len([]rune(word))) {
				out.WriteString("LaTeX cortará las palabras con guiones en los puntos indicados.\n")
				break
			}
		}
		if !core.DocumentInputsDictionary(env.Target) {
			fmt.Fprintln(&out, `Para que LaTeX corte bien estas palabras, añade en el preámbulo: \input{diccionario-creative-ink}`)
		}
	}
	return out.String(), nil
}
