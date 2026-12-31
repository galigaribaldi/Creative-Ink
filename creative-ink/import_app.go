package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"creative-ink/internal/core"
)

// Importing a project (docs/MAP.md §4.7, phase 2). InspectImport opens the
// folder dialog and keeps the chosen path under an id: the UI only ever
// sends that id back, never a path. ImportProject copies in a goroutine and
// reports with import:progress / import:finished; the original folder is
// never modified.

// Import events.
const (
	EventImportProgress = "import:progress"
	EventImportFinished = "import:finished"
)

// importSpaceMargin is left free on the disk after a copy.
const importSpaceMargin = 256 << 20

// importProgressEvery throttles import:progress (plus the final one).
const importProgressEvery = 250 * time.Millisecond

// maxPendingImports bounds the previews kept in memory.
const maxPendingImports = 4

var (
	errImportUnknown = errors.New("ese análisis de importación ya no existe: vuelve a elegir la carpeta")
	errImportBusy    = errors.New("ya hay una importación en curso")
)

// ImportOptions are the choices of the import summary.
type ImportOptions struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	MainFile   string `json:"mainFile"`   // one of the preview's mainCandidates ("" = none)
	IncludeGit bool   `json:"includeGit"` // copy the .git history (only if the folder has one; always in an exact copy)
	// Mode is "partial" (default, the filtered copy) or "exact" (an identical
	// copy, with the agents' memory; docs/MAP.md §4.7).
	Mode string `json:"mode"`
	// IncludeSensitive (exact copy only) also copies the files that look like
	// secrets (.env, .claude/settings.local.json, keys…); by default they
	// stay in the original.
	IncludeSensitive bool `json:"includeSensitive"`
}

// ImportProgressEvent is import:progress.
type ImportProgressEvent struct {
	ID         string `json:"id"`
	Files      int    `json:"files"`
	Bytes      int64  `json:"bytes"`
	TotalFiles int    `json:"totalFiles"`
	TotalBytes int64  `json:"totalBytes"`
}

// ImportFinishedEvent is import:finished. On success the UI opens Folder
// with OpenProject (it is a project of the repository now).
type ImportFinishedEvent struct {
	ID       string `json:"id"`
	Success  bool   `json:"success"`
	Canceled bool   `json:"canceled"`
	Error    string `json:"error"`
	Folder   string `json:"folder"`
	// Warnings: what went wrong or is worth knowing after a successful
	// copy (the agents' memory), never a reason to undo it.
	Warnings []string `json:"warnings"`
}

// InspectImport asks for a folder (native dialog) and analyses it without
// changing anything: size, documents, git, references outside it… The
// summary's notices are Go's default messages. Canceled if the dialog is
// closed.
func (a *App) InspectImport() (core.ImportPreview, error) {
	root := a.repository()
	if root == "" {
		return core.ImportPreview{}, errors.New("el repositorio central no está configurado")
	}
	start, _ := a.workspace()
	if start == "" || isInsideDir(root, start) {
		start = filepath.Dir(root) // usually ~/Documents
	} else {
		start = filepath.Dir(start)
	}
	dir, err := a.pickFolder(start)
	if err != nil {
		return core.ImportPreview{}, fmt.Errorf("importar: %w", err)
	}
	if dir == "" {
		return core.ImportPreview{Canceled: true}, nil
	}
	dir = filepath.Clean(dir)
	if err := core.CheckProjectFolder(root, dir); err != nil {
		return core.ImportPreview{}, err
	}
	a.cleanStaleImports(root)
	p, err := core.InspectImport(context.Background(), root, dir)
	if err != nil {
		return core.ImportPreview{}, err
	}
	p.ID = newImportID()
	return a.finishPreview(root, p), nil
}

// finishPreview adds what needs the App (free disk space, the notices) and
// keeps the preview under its id.
func (a *App) finishPreview(root string, p core.ImportPreview) core.ImportPreview {
	if free, err := a.freeBytes(root); err == nil {
		p.FreeBytes = free
		if p.CanCopy && uint64(p.Bytes)+importSpaceMargin > free {
			p.CanCopy = false
			p.CopyBlocked = fmt.Sprintf("no hay espacio en el disco: hacen falta %s y quedan %s",
				core.FormatBytes(p.Bytes), core.FormatBytes(int64(free)))
		}
	}
	p.Notices = core.ImportNotices(p)
	a.rememberImport(p)
	return p
}

// ImportProject starts copying a previewed folder into the repository as
// <repo>/<Slugify(name)>/ and returns at once. The copy goes to a staging
// folder and is renamed at the end, so a failed or canceled import leaves
// nothing behind.
func (a *App) ImportProject(opts ImportOptions) error {
	root := a.repository()
	p, ok := a.pendingImport(opts.ID)
	switch {
	case root == "":
		return errors.New("el repositorio central no está configurado")
	case !ok:
		return errImportUnknown
	case !p.CanCopy:
		return fmt.Errorf("no se puede copiar: %s", p.CopyBlocked)
	case opts.MainFile != "" && !slices.Contains(p.MainCandidates, opts.MainFile):
		return fmt.Errorf("%q no es un documento de esa carpeta", opts.MainFile)
	}
	switch opts.Mode {
	case "", core.ImportPartial:
		opts.Mode = core.ImportPartial
	case core.ImportExact:
		if p.File != "" {
			opts.Mode = core.ImportPartial // one file: there is nothing else to copy
		}
	default:
		return fmt.Errorf("modo de importación desconocido: %q", opts.Mode)
	}
	exact := opts.Mode == core.ImportExact
	secrets := exact && opts.IncludeSensitive
	if opts.MainFile == "" && len(p.MainCandidates) > 0 {
		opts.MainFile = p.MainCandidates[0]
	}
	withGit := (opts.IncludeGit || exact) && p.HasGit
	dir := "" // a single file goes to a new quick document (chosen when copying)
	if p.File == "" {
		var err error
		if dir, err = core.ImportedProjectDir(root, opts.Name); err != nil {
			return err
		}
	}
	need := p.Bytes
	if exact {
		need = p.ExactBytes
	}
	if secrets {
		need += p.SensitiveBytes
	}
	if withGit {
		need += p.GitBytes
	}
	if free, err := a.freeBytes(root); err == nil && uint64(need)+importSpaceMargin > free {
		return fmt.Errorf("no hay espacio en el disco: hacen falta %s y quedan %s", core.FormatBytes(need), core.FormatBytes(int64(free)))
	}

	ctx, cancel := context.WithCancel(context.Background())
	a.importMu.Lock()
	if a.importCancel != nil {
		a.importMu.Unlock()
		cancel()
		return errImportBusy
	}
	a.importCancel = cancel
	a.importMu.Unlock()

	go a.runImport(ctx, root, dir, p, opts.MainFile, withGit, exact, secrets)
	return nil
}

// CancelImport stops the copy in progress (no-op if none).
func (a *App) CancelImport() {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.importCancel != nil {
		a.importCancel()
	}
}

// OpenImportInPlace opens the previewed folder where it is, without
// copying (the recommended option for git repositories and the only one
// for collections of documents).
func (a *App) OpenImportInPlace(id string) (WorkspaceState, error) {
	p, ok := a.pendingImport(id)
	if !ok {
		return WorkspaceState{}, errImportUnknown
	}
	root := a.repository()
	if p.File != "" {
		return a.openFileInPlace(root, p.File)
	}
	if project := repositoryProjectOf(root, filepath.Join(p.Source, "x")); project != "" && project != p.Source {
		p.Source = project // a subfolder of a project of the repository: the project
	}
	if err := core.CheckProjectFolder(root, p.Source); err != nil {
		return WorkspaceState{}, err
	}
	doc := core.DefaultTeXFile(p.Source)
	if len(p.MainCandidates) > 0 && !p.Collection {
		doc = filepath.Join(p.Source, filepath.FromSlash(p.MainCandidates[0]))
	}
	if err := a.setWorkspace(p.Source, doc); err != nil {
		return WorkspaceState{}, err
	}
	return a.workspaceState()
}

// openFileInPlace opens one text file where it is: inside the repository,
// its project; in a project folder elsewhere, that folder; in Desktop or
// Downloads (not projects), only that file (single-file mode).
func (a *App) openFileInPlace(root, file string) (WorkspaceState, error) {
	if !core.IsEditableFile(file) {
		return WorkspaceState{}, core.ErrNotEditable
	}
	var err error
	switch project, parent := repositoryProjectOf(root, file), filepath.Dir(file); {
	case project != "":
		err = a.setWorkspace(project, file)
	case core.CheckProjectFolder(root, parent) == nil:
		err = a.setWorkspace(parent, file)
	default:
		err = a.setWorkspaceMode(parent, file, file)
	}
	if err != nil {
		return WorkspaceState{}, err
	}
	return a.workspaceState()
}

// repositoryProjectOf returns the project of the repository that holds file
// (<repo>/<Project>/ or <repo>/tmp-Workspaces/<doc>/), "" if none.
func repositoryProjectOf(root, file string) string {
	if root == "" || !isInsideDir(root, file) {
		return ""
	}
	rel, _ := filepath.Rel(root, file)
	parts := strings.Split(rel, string(filepath.Separator))
	switch {
	case len(parts) >= 3 && parts[0] == core.QuickDocsDirName:
		return filepath.Join(root, parts[0], parts[1])
	case len(parts) >= 2 && parts[0] != core.QuickDocsDirName && parts[0] != core.MetaDirName:
		return filepath.Join(root, parts[0])
	}
	return ""
}

func (a *App) runImport(ctx context.Context, root, dir string, p core.ImportPreview, mainRel string, withGit, exact, secrets bool) {
	staging := core.ImportStagingDir(root, p.ID)
	finished := ImportFinishedEvent{ID: p.ID, Warnings: []string{}}
	// Held while copying: another window's cleanup (cleanStaleImports) only
	// removes staging folders whose lock is free.
	unlock, lockErr := core.LockFile(staging + ".lock")
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[import] panic: %v", r)
			finished.Success, finished.Error = false, fmt.Sprint(r)
		}
		if !finished.Success {
			_ = os.RemoveAll(staging)
		}
		if unlock != nil {
			unlock()
			_ = os.Remove(staging + ".lock")
		}
		a.importMu.Lock()
		a.importCancel = nil
		a.importMu.Unlock()
		a.emit(EventImportFinished, finished)
	}()
	if lockErr != nil {
		finished.Error = lockErr.Error()
		return
	}

	if p.File != "" { // one dropped file: straight into a new quick document
		quick, _, err := core.CopyFileToQuickDoc(root, p)
		if err != nil {
			finished.Error = err.Error()
			return
		}
		finished.Success, finished.Folder = true, quick
		a.forgetImport(p.ID)
		return
	}
	total := ImportProgressEvent{ID: p.ID, TotalFiles: p.Files, TotalBytes: p.Bytes}
	mode := core.ImportPartial
	if exact {
		mode = core.ImportExact
		total.TotalFiles, total.TotalBytes = p.ExactFiles, p.ExactBytes
	}
	if secrets {
		total.TotalFiles += p.SensitiveCount
		total.TotalBytes += p.SensitiveBytes
	}
	if withGit {
		total.TotalFiles += p.GitFiles
		total.TotalBytes += p.GitBytes
	}
	_ = os.RemoveAll(staging) // a leftover of a crash
	last := time.Time{}
	err := core.CopyTree(ctx, p.Source, staging, core.CopyOptions{
		HiddenFiles:   core.ImportHiddenFiles(),
		IncludeGit:    withGit,
		Exact:         exact,
		SkipSensitive: !secrets,
		Progress: func(c core.CopyProgress) {
			if now := time.Now(); now.Sub(last) >= importProgressEvery {
				last = now
				ev := total
				ev.Files, ev.Bytes = c.Files, c.Bytes
				a.emit(EventImportProgress, ev)
			}
		},
	})
	if err == nil {
		err = core.FinishImport(staging, dir, mainRel, p, withGit, mode)
	}
	switch {
	case ctx.Err() != nil:
		finished.Canceled = true
	case err != nil:
		finished.Error = err.Error()
	default:
		finished.Success, finished.Folder = true, dir
		a.forgetImport(p.ID)
		if exact {
			home, _ := os.UserHomeDir()
			finished.Warnings = append(finished.Warnings, core.CopyAgentMemories(home, p.Source, dir)...)
		}
		finished.Warnings = append(finished.Warnings, core.ImportAfterWarnings(p, exact, secrets)...)
	}
}

func (a *App) rememberImport(p core.ImportPreview) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	if a.imports == nil {
		a.imports = map[string]core.ImportPreview{}
	}
	a.imports[p.ID] = p
	a.importOrder = append(a.importOrder, p.ID)
	for len(a.importOrder) > maxPendingImports {
		delete(a.imports, a.importOrder[0])
		a.importOrder = a.importOrder[1:]
	}
}

func (a *App) pendingImport(id string) (core.ImportPreview, bool) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	p, ok := a.imports[id]
	return p, ok
}

func (a *App) forgetImport(id string) {
	a.importMu.Lock()
	defer a.importMu.Unlock()
	delete(a.imports, id)
	a.importOrder = slices.DeleteFunc(a.importOrder, func(s string) bool { return s == id })
}

// cleanStaleImports removes staging folders left by a crash. A copy in
// progress, in this window or in another one, holds the lock of its staging
// folder, so only abandoned ones are removed.
func (a *App) cleanStaleImports(root string) {
	parent := filepath.Dir(core.ImportStagingDir(root, "x"))
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		staging := filepath.Join(parent, e.Name())
		unlock, err := core.TryLockFile(staging + ".lock")
		if err != nil {
			continue // being copied right now
		}
		_ = os.RemoveAll(staging)
		unlock()
		_ = os.Remove(staging + ".lock")
	}
}

func newImportID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// isInsideDir reports whether path is root or below it.
func isInsideDir(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !filepath.IsAbs(rel) && (rel == "." || !startsWithParent(rel))
}

func startsWithParent(rel string) bool {
	return len(rel) >= 3 && rel[:2] == ".." && os.IsPathSeparator(rel[2])
}
