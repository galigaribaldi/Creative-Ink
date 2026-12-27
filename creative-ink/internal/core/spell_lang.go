package core

import (
	"io"
	"os"
	"regexp"
	"slices"
	"strings"
)

type DocLanguages struct {
	Main   string   `json:"main"`
	Others []string `json:"others"`
	Source string   `json:"source"`
}

var languageCodes = map[string]string{
	"spanish": "es", "mexican": "es-MX",
	"english": "en", "american": "en-US", "usenglish": "en-US",
	"british": "en-GB", "ukenglish": "en-GB",
	"french": "fr", "german": "de", "ngerman": "de",
	"portuguese": "pt", "brazil": "pt-BR", "brazilian": "pt-BR",
	"italian": "it", "catalan": "ca",
}
var codePattern = regexp.MustCompile("^[a-z]{2}(-[A-Z]{2})?$")

func LanguageCode(name string) string {
	if codePattern.MatchString(name) {
		return name
	}
	return languageCodes[strings.ToLower(name)]
}

func LanguageName(nameOrCode string, langs DocLanguages) string {
	names := append([]string{langs.Main}, langs.Others...)
	if slices.Contains(names, nameOrCode) {
		return nameOrCode
	}
	code := LanguageCode(nameOrCode)
	for _, n := range names {
		if code != "" && LanguageCode(n) == code {
			return n
		}
	}
	return ""
}

var beginDocument = regexp.MustCompile(`\\begin\s*\{document\}`)
var magicSpell = regexp.MustCompile(`(?i)^\s*%\s*!\s*tex\s+spellcheck\s*=\s*([a-z]{2}(?:-[a-z]{2})?)\s*$`)
var babelPackage = regexp.MustCompile(`\\usepackage\s*\[([^\]]*)\]\s*\{babel\}`)
var polyLanguage = regexp.MustCompile(`\\set(mainlanguage|defaultlanguage|otherlanguages?)\s*(?:\[[^\]]*\]\s*)?\{([^{}]*)\}`)

func spellPreamble(path string) (string, string) {
	if !isRegularFile(path) {
		return "", ""
	}
	f, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 256<<10))
	if err != nil {
		return "", ""
	}
	var out strings.Builder
	magic := ""
	magicOffset := -1
	for i, line := range strings.Split(string(data), "\n") {
		if i < 20 && magic == "" {
			if m := magicSpell.FindStringSubmatch(line); m != nil {
				magicOffset = out.Len()
				parts := strings.Split(m[1], "-")
				magic = strings.ToLower(parts[0])
				if len(parts) > 1 {
					magic += "-" + strings.ToUpper(parts[1])
				}
			}
		}
		line = stripTeXComment(line)
		out.WriteString(line)
		out.WriteByte('\n')
		if beginDocument.MatchString(line) {
			break
		}
	}
	pre := out.String()
	if loc := beginDocument.FindStringIndex(pre); loc != nil {
		pre = pre[:loc[0]]
		if magicOffset >= loc[0] {
			magic = ""
		}
	}
	return pre, magic
}

func DocumentLanguages(root string) DocLanguages {
	pre, magic := spellPreamble(root)
	var langs DocLanguages
	var names []string
	add := func(n string) {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	explicit := ""
	for _, m := range babelPackage.FindAllStringSubmatch(pre, -1) {
		for _, opt := range strings.Split(m[1], ",") {
			n := strings.TrimSpace(opt)
			key, value, ok := strings.Cut(n, "=")
			if ok && strings.TrimSpace(key) == "main" {
				n = strings.TrimSpace(value)
				if LanguageCode(n) != "" {
					explicit = n
				}
			}
			if LanguageCode(n) != "" {
				add(n)
				langs.Main = n
				langs.Source = "babel"
			}
		}
	}
	if explicit != "" {
		langs.Main = explicit
	}
	if langs.Source == "" {
		for _, m := range polyLanguage.FindAllStringSubmatch(pre, -1) {
			for _, opt := range strings.Split(m[2], ",") {
				n := strings.TrimSpace(opt)
				if !dictionaryLang.MatchString(n) {
					continue
				}
				langs.Source = "polyglossia"
				add(n)
				if m[1] == "mainlanguage" || m[1] == "defaultlanguage" {
					langs.Main = n
				}
			}
		}
	}
	if magic != "" {
		langs.Source = "magic"
		langs.Main = magic
		for _, n := range []string{"spanish", "mexican", "english", "american", "british", "french", "german", "portuguese", "brazilian", "italian", "catalan"} {
			if LanguageCode(n) == magic {
				langs.Main = n
				break
			}
		}
	}
	for _, n := range names {
		if n != langs.Main {
			langs.Others = append(langs.Others, n)
		}
	}
	return langs
}
