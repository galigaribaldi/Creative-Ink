package core

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// Default messages about where a project lives (docs/MAP.md §4.7). They
// are written here, in Go, so the Terminal CI, the Shell, `ci status` and
// the start screen all say the same thing. The UI only shows them.

// NoticeLevel is how loud a notice is.
type NoticeLevel string

const (
	// NoticeInfo: light, does not affect the files' integrity.
	NoticeInfo NoticeLevel = "info"
	// NoticeWarning: strong, shown with the warning colour.
	NoticeWarning NoticeLevel = "warning"
)

// LocationNotice is one default message.
type LocationNotice struct {
	ID    string      `json:"id"` // stable: "external", "external-git", "synced", "git-copy"
	Level NoticeLevel `json:"level"`
	Title string      `json:"title"`
	Text  string      `json:"text"`
	// Steps are optional instructions, one per line (e.g. how to save in git).
	Steps []string `json:"steps"`
}

// Notice IDs.
const (
	NoticeCollection  = "collection"
	NoticeSingleFile  = "single-file"
	NoticeExternal    = "external"
	NoticeExternalGit = "external-git"
	NoticeSynced      = "synced"
	NoticeGitCopy     = "git-copy"
)

// gitSaveSteps explain how to keep changes in git, from the Shell tab or
// the system terminal.
// Never "git add -A": it would also stage what should not be versioned
// (secrets, builds, files of another tool).
var gitSaveSteps = []string{
	"git status                     ← qué archivos cambiaron",
	"git diff <archivo>             ← revisa qué cambió en cada uno",
	"git add <archivo> <archivo>…   ← prepara solo los archivos que cambiaste tú",
	`git commit -m "Describe el cambio"  ← los guarda en el historial local`,
	"git push                       ← los sube al remoto (GitHub, GitLab…)",
	"Para credenciales o el editor del commit, usa «Terminal del sistema» (pestaña Shell).",
}

// externalNotices are the notices for an external folder: light without
// git, strong with git, plus the sync warning when it applies.
func externalNotices(loc ProjectLocation) []LocationNotice {
	var notices []LocationNotice
	if loc.GitRoot != "" {
		notices = append(notices, ExternalGitNotice(loc.Folder, loc.GitRoot))
	} else {
		notices = append(notices, ExternalNotice(loc.Folder))
	}
	if loc.SyncService != "" {
		notices = append(notices, SyncedNotice(loc.SyncService))
	}
	if loc.Collection {
		notices = append(notices, CollectionNotice(loc.Documents))
	}
	return notices
}

// ExternalNotice (light): a folder outside the repository without git.
// Copying it into the repository is only a suggestion.
func ExternalNotice(folder string) LocationNotice {
	return LocationNotice{
		ID:    NoticeExternal,
		Level: NoticeInfo,
		Title: "Fuera de My-Creative-Ink-Repository",
		Text: fmt.Sprintf("Estás trabajando en %s, fuera del repositorio de Creative-ink. "+
			"Todo funciona igual: la compilación, la Terminal CI y la Shell. "+
			"Sugerencia (opcional): cópialo al repositorio para tenerlo junto a los demás (Inicio → Importar proyecto…).", folder),
		Steps: []string{},
	}
}

// ExternalGitNotice (strong): a folder outside the repository that is
// under git. Copying it is NOT recommended: the copy and the original
// would drift apart, and commits made in one would not reach the other.
func ExternalGitNotice(folder, gitRoot string) LocationNotice {
	where := "Esta carpeta es un repositorio git"
	if gitRoot != folder {
		where = fmt.Sprintf("Esta carpeta está dentro del repositorio git %s", gitRoot)
	}
	return LocationNotice{
		ID:    NoticeExternalGit,
		Level: NoticeWarning,
		Title: "Repositorio git fuera de Creative-ink",
		Text: where + ". Trabaja aquí, en su ubicación: NO se recomienda copiarla al repositorio de Creative-ink, " +
			"porque la copia y el original se separarían y tus commits quedarían en uno solo. " +
			"La compilación, la Terminal CI y la Shell funcionan igual. Guarda tus cambios con git:",
		Steps: gitSaveSteps,
	}
}

// CollectionNotice (light): the folder is a collection of documents.
func CollectionNotice(documents int) LocationNotice {
	return LocationNotice{
		ID:    NoticeCollection,
		Level: NoticeInfo,
		Title: fmt.Sprintf("Colección de %d documentos", documents),
		Text: "Cada documento se compila por su cuenta: al abrir cualquier archivo de un documento (un capítulo, una sección) " +
			"se compila el main.tex de su carpeta. No hace falta marcar un archivo principal.",
		Steps: []string{},
	}
}

// SingleFileNotice (strong): one loose file opened where it is, in a folder
// that is not a project (Desktop, Downloads…).
func SingleFileNotice(file string) LocationNotice {
	return LocationNotice{
		ID:    NoticeSingleFile,
		Level: NoticeWarning,
		Title: "Archivo suelto",
		Text: fmt.Sprintf("Abriste solo %s, en una carpeta que no es de proyecto. LaTeX escribirá sus auxiliares "+
			"(.aux, .log, .pdf) junto a él. Aquí no se pueden crear archivos ni marcar un principal; para un proyecto, "+
			"arrástralo de nuevo y elige «Copiar a Creative-ink», o usa Inicio → Importar proyecto….", filepath.Base(file)),
		Steps: []string{},
	}
}

// SyncedNotice (strong): the folder is synced by a cloud service.
func SyncedNotice(service string) LocationNotice {
	return LocationNotice{
		ID:    NoticeSynced,
		Level: NoticeWarning,
		Title: "Carpeta sincronizada con " + service,
		Text: fmt.Sprintf("%s subirá cada .aux, .log y .pdf de cada compilación, y puede bloquear archivos mientras "+
			"LaTeX los escribe (errores raros o compilaciones lentas). Si pasa, trabaja en una carpeta local.", service),
		Steps: []string{},
	}
}

// GitCopyNoteName is the note written into a copy of a git project.
const GitCopyNoteName = "COPIA-DE-GIT.md"

// GitCopyNotice (strong) is shown every time a copy of a git project is
// opened: the user works on a copy, and has to save in git (or copy the
// files back) for the original to get the changes. Two variants: the whole
// repository copied with its history, or a part of a repository (no .git).
func GitCopyNotice(info ImportInfo) LocationNotice {
	n := LocationNotice{ID: NoticeGitCopy, Level: NoticeWarning, Title: "Estás trabajando con una COPIA de un proyecto git"}
	if info.WithHistory {
		n.Text = fmt.Sprintf("Este proyecto se copió de %s con su historial (.git). Los cambios que hagas aquí NO llegan al original: "+
			"guárdalos en git y súbelos al remoto desde esta copia; después, en el original, tráelos con git pull:", info.From)
		n.Steps = append(slices.Clone(gitSaveSteps[:5]), "En el original: git pull   ← trae los cambios de la copia")
		if info.LFS {
			n.Text += " " + lfsAdvice
		}
		return n
	}
	n.Text = fmt.Sprintf("Este proyecto se copió de %s, que forma parte del repositorio git %s. La copia NO tiene historial: "+
		"los cambios que hagas aquí no llegan a git. Para conservarlos en el repositorio:", info.From, info.GitRoot)
	n.Steps = []string{
		"1. Copia los archivos cambiados de vuelta a " + info.From,
		"2. Allí: git status, git add <archivo>… (solo los que cambiaste), git commit -m \"Describe el cambio\" y git push",
		"O trabaja directamente en el original: Inicio → Importar proyecto… → Abrir en su ubicación.",
	}
	return n
}

// lfsAdvice explains Git LFS to someone who works in a copy.
const lfsAdvice = "El repositorio usa Git LFS (filter=lfs en .gitattributes): instala git-lfs y ejecuta «git lfs install» " +
	"(una vez por cuenta) antes de usar git aquí. Sin él, git verá los archivos grandes como modificados y un commit " +
	"los guardaría como archivos normales."

// GitCopyNoteFile is the content of COPIA-DE-GIT.md, so the warning
// travels with the folder, even outside Creative-ink.
func GitCopyNoteFile(info ImportInfo) string {
	n := GitCopyNotice(info)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", n.Title, n.Text)
	b.WriteString("```sh\n")
	for _, s := range n.Steps {
		b.WriteString(s + "\n")
	}
	b.WriteString("```\n\nCreado por Creative-ink al importar el proyecto. Puedes borrar este archivo; el aviso de la terminal sale de .creative-ink-meta.\n")
	return b.String()
}

// ImportNotices are the default messages of the import summary, most
// important first. The size is always reported (decided on 2026-11-10).
func ImportNotices(p ImportPreview) []LocationNotice {
	var out []LocationNotice
	if p.Collection {
		out = append(out, LocationNotice{
			ID: "import-collection", Level: NoticeWarning, Title: "Colección de documentos",
			Text: fmt.Sprintf("Esta carpeta contiene %d documentos en subcarpetas distintas: no se copia como un todo. "+
				"Ábrela en su ubicación, o importa la carpeta de uno de ellos.", p.DocumentCount),
			Steps: []string{},
		})
	}
	switch {
	case p.HasGit:
		out = append(out, LocationNotice{
			ID: "import-git", Level: NoticeWarning, Title: "Repositorio git",
			Text: "Esta carpeta es un repositorio git. NO se recomienda copiarla: la copia y el original se separarían y tus commits " +
				"quedarían en uno solo. Recomendado: «Abrir en su ubicación». Si la copias, se incluye su historial (.git), se añade " +
				GitCopyNoteName + " y la terminal te lo recordará al abrirla.",
			Steps: []string{},
		})
	case p.GitRoot != "":
		what := "Esta carpeta forma"
		if p.File != "" {
			what = "Este archivo forma"
		}
		out = append(out, LocationNotice{
			ID: "import-git-part", Level: NoticeWarning, Title: "Parte de un repositorio git",
			Text: fmt.Sprintf(what+" parte del repositorio git %s. NO se recomienda copiarla: la copia no tendrá historial "+
				"y sus cambios no llegarán a git. Recomendado: «Abrir en su ubicación». Si la copias, se añade %s y la terminal "+
				"te lo recordará al abrirla.", p.GitRoot, GitCopyNoteName),
			Steps: []string{},
		})
	}
	if !p.Collection {
		size := LocationNotice{
			ID: "import-size", Level: NoticeInfo, Title: "Tamaño de la copia",
			Text: fmt.Sprintf("Se copiarán %d archivos (%s)", p.Files, FormatBytes(p.Bytes)), Steps: []string{},
		}
		if p.File != "" {
			size.Text = fmt.Sprintf("Se copiará %s (%s) a un documento rápido nuevo (tmp-Workspaces)", filepath.Base(p.File), FormatBytes(p.Bytes))
		}
		if p.HasGit {
			size.Text += fmt.Sprintf(", más el historial git: %d archivos (%s)", p.GitFiles, FormatBytes(p.GitBytes))
		}
		size.Text += ". El original no se modifica."
		if p.File == "" {
			size.Title = "Tamaño de la copia"
			size.Text = "Copia parcial (recomendada): " + strings.Replace(size.Text, "Se copiarán", "se copiarán", 1)
			if p.ExcludedCount > 0 {
				size.Text += fmt.Sprintf(" Deja fuera %d elementos que no son del documento (auxiliares de LaTeX, carpetas ocultas, node_modules…; p. ej. %s).",
					p.ExcludedCount, strings.Join(firstN(p.Excluded, 4), ", "))
			}
			size.Text += fmt.Sprintf(" Copia exacta: %d archivos (%s)", p.ExactFiles, FormatBytes(p.ExactBytes))
			if p.HasGit {
				size.Text += fmt.Sprintf(" más el historial git (%s, siempre incluido)", FormatBytes(p.GitBytes))
			}
			size.Text += ", idéntica al original."
		}
		if p.Large {
			size.Level = NoticeWarning
			size.Title = "Copia muy grande: puede tardar"
			size.Text += " Son más de 2 GB: la copia puede tardar varios minutos y ocupará ese espacio en el disco. Puedes cancelarla en cualquier momento."
		}
		out = append(out, size)
	}
	if p.File != "" && p.InPlaceSingle {
		out = append(out, LocationNotice{
			ID: "import-single", Level: NoticeInfo, Title: "Abrir en su ubicación: solo este archivo",
			Text: fmt.Sprintf("%s no es una carpeta de proyecto: «Abrir en su ubicación» abrirá solo este archivo, sin el resto "+
				"de la carpeta, y LaTeX escribirá sus auxiliares junto a él.", p.Source),
			Steps: []string{},
		})
	}
	if p.ExternalRefCount > 0 {
		examples := []string{}
		for _, r := range p.ExternalRefs {
			if len(examples) < 3 {
				examples = append(examples, r.Ref)
			}
		}
		out = append(out, LocationNotice{
			ID: "import-external", Level: NoticeWarning, Title: "Archivos fuera de la carpeta",
			Text: fmt.Sprintf("%d referencias apuntan fuera de %s (p. ej. %s). Esos archivos no se copian: en la copia, "+
				"el documento no compilará igual hasta que los añadas a mano.", p.ExternalRefCount, outsideOf(p), strings.Join(examples, ", ")),
			Steps: []string{},
		})
	}
	if p.HasGit && p.ExcludedHidden && !p.Collection && p.File == "" {
		out = append(out, LocationNotice{
			ID: "import-partial-hidden", Level: NoticeWarning, Title: "La copia parcial deja fuera configuración oculta",
			Text: "La copia parcial no copia carpetas y archivos ocultos como .claude, .github o .vscode. Si git los sigue, " +
				"en la copia aparecerán como borrados (git status). Para una copia idéntica al repositorio, elige «Copia exacta».",
			Steps: []string{},
		})
	}
	if p.SensitiveCount > 0 && !p.Collection && p.File == "" {
		out = append(out, LocationNotice{
			ID: "import-sensitive", Level: NoticeWarning, Title: "Archivos con posibles secretos",
			Text: fmt.Sprintf("%d archivos parecen guardar claves o configuración personal (p. ej. %s): ninguna copia los incluye, "+
				"se quedan en el original. Si de verdad los necesitas en la copia, marca «Incluir archivos con secretos» en la copia exacta.",
				p.SensitiveCount, strings.Join(firstN(p.Sensitive, 4), ", ")),
			Steps: []string{},
		})
	}
	if p.HasLFS && p.HasGit && !p.Collection {
		out = append(out, LocationNotice{
			ID: "import-lfs", Level: NoticeWarning, Title: "Repositorio con Git LFS",
			Text:  lfsAdvice + " Si el original se clonó sin git-lfs, sus imágenes son solo punteros de texto y el documento no compilará en ninguno de los dos.",
			Steps: []string{},
		})
	}
	if p.OriginRefCount > 0 && !p.Collection && p.File == "" {
		var where []string
		seen := map[string]bool{}
		for _, r := range p.OriginRefs {
			if !seen[r.File] && len(where) < 4 {
				seen[r.File] = true
				where = append(where, fmt.Sprintf("%s:%d", r.File, r.Line))
			}
		}
		out = append(out, LocationNotice{
			ID: "import-origin-paths", Level: NoticeWarning, Title: "Archivos que apuntan a la carpeta original",
			Text: fmt.Sprintf("%d líneas citan la ruta de la carpeta original (p. ej. %s). En la copia seguirían leyendo o ejecutando "+
				"los archivos del original (hooks de .claude/settings.json, un Makefile, scripts, .vscode…). Creative-ink no los "+
				"cambia: revísalos después de copiar y pon la ruta nueva (o una relativa).", p.OriginRefCount, strings.Join(where, ", ")),
			Steps: []string{},
		})
	}
	if len(p.AgentMemories) > 0 && !p.Collection && p.File == "" {
		var who []string
		for _, m := range p.AgentMemories {
			who = append(who, fmt.Sprintf("%s (%d archivos)", m.Agent, m.Files))
		}
		out = append(out, LocationNotice{
			ID: "import-agent-memory", Level: NoticeInfo, Title: "Memoria de agentes de IA",
			Text: "Hay memoria de " + strings.Join(who, ", ") + " sobre esta carpeta, guardada fuera de ella y ligada a su ruta. " +
				"Solo la «Copia exacta» la copia a la ruta nueva (sin sustituir notas que ya existan); con la copia parcial, el agente " +
				"empezará sin ella en la copia.",
			Steps: []string{},
		})
	}
	if len(p.RCFiles) > 0 {
		text := "Se copia " + strings.Join(p.RCFiles, " y ") + " pero sin confianza: la primera compilación usa -norc y " +
			"te preguntará si confías en él (es código que latexmk ejecuta)."
		if p.RCHints != nil {
			if sum := p.RCHints.Summary(); sum != "" {
				text += " Indica: " + sum + "."
			}
			if p.RCHints.Engine != "" {
				text += " La copia compilará con " + p.RCHints.Engine + " (compile.engine del proyecto), aunque el .latexmkrc siga restringido."
			}
		}
		out = append(out, LocationNotice{ID: "import-rc", Level: NoticeInfo, Title: "Configuración de latexmk", Text: text, Steps: []string{}})
		if p.RCHints != nil && p.RCHints.ShellEscape {
			out = append(out, LocationNotice{
				ID: "import-shell-escape", Level: NoticeWarning, Title: "El documento espera --shell-escape",
				Text: "El .latexmkrc activa --shell-escape (minted, externalización de TikZ…). Creative-ink no lo pasa: si faltan las " +
					"figuras externalizadas o la caché de minted, el documento no compilará igual.",
				Steps: []string{},
			})
		}
	}
	if len(p.NotUTF8) > 0 {
		out = append(out, LocationNotice{
			ID: "import-encoding", Level: NoticeInfo, Title: "Archivos que no son UTF-8",
			Text: fmt.Sprintf("%d archivos de texto no están en UTF-8 (p. ej. %s): se copian, pero el editor no los abrirá "+
				"hasta convertirlos.", len(p.NotUTF8), p.NotUTF8[0]),
			Steps: []string{},
		})
	}
	if len(p.Symlinks) > 0 {
		out = append(out, LocationNotice{
			ID: "import-symlinks", Level: NoticeInfo, Title: "Enlaces simbólicos",
			Text:  fmt.Sprintf("%d enlaces simbólicos no se copian (podrían apuntar fuera de la carpeta).", len(p.Symlinks)),
			Steps: []string{},
		})
	}
	return out
}

// ImportAfterWarnings are the reminders shown when an import finishes
// (import:finished.warnings): what the user still has to check in the copy.
func ImportAfterWarnings(p ImportPreview, exact, includedSensitive bool) []string {
	out := []string{}
	if p.File != "" {
		return out
	}
	if p.SensitiveCount > 0 {
		if includedSensitive {
			out = append(out, fmt.Sprintf("Se copiaron %d archivos con posibles secretos: no los subas a git ni los compartas.", p.SensitiveCount))
		} else {
			out = append(out, fmt.Sprintf("%d archivos con posibles secretos se quedaron en el original (p. ej. %s).", p.SensitiveCount, strings.Join(firstN(p.Sensitive, 2), ", ")))
		}
	}
	var copied []string // files with origin paths that are in the copy
	for _, r := range p.OriginRefs {
		if (exact || partialExclusion(filepath.FromSlash(r.File), false) == "") && !slices.Contains(copied, r.File) {
			copied = append(copied, r.File)
		}
	}
	if len(copied) > 0 {
		out = append(out, "Revisa en la copia las rutas a la carpeta original: "+strings.Join(firstN(copied, 3), ", ")+".")
	}
	return out
}

func outsideOf(p ImportPreview) string {
	if p.File != "" {
		return "este archivo"
	}
	return "esta carpeta"
}

// FormatBytes writes a size for people, with a decimal comma: "476 KB",
// "31,2 MB", "1,8 GB".
func FormatBytes(n int64) string {
	switch {
	case n >= 1<<30:
		return strings.Replace(fmt.Sprintf("%.1f GB", float64(n)/(1<<30)), ".", ",", 1)
	case n >= 1<<20:
		return strings.Replace(fmt.Sprintf("%.1f MB", float64(n)/(1<<20)), ".", ",", 1)
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", (n+1023)>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}

// firstN returns at most n elements of list.
func firstN(list []string, n int) []string {
	if len(list) > n {
		return list[:n]
	}
	return list
}
