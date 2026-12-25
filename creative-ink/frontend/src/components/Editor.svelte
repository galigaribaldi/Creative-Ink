<script>
  import { onMount, untrack } from 'svelte'
  import { Compartment, EditorSelection, EditorState, Transaction } from '@codemirror/state'
  import {
    EditorView,
    keymap,
    lineNumbers,
    highlightActiveLine,
    highlightActiveLineGutter,
    highlightSpecialChars,
    drawSelection,
    dropCursor,
    rectangularSelection
  } from '@codemirror/view'
  import { defaultKeymap, history, historyKeymap, indentWithTab, toggleComment } from '@codemirror/commands'
  import { bracketMatching, indentOnInput, foldService, foldGutter, codeFolding, foldKeymap } from '@codemirror/language'
  import { latexFoldService } from '../lib/latex-folding.js'
  import { lintGutter } from '@codemirror/lint'
  import { applyCompileDiagnostics, compileDiagnostics, referenceLinter } from '../lib/latex-lint.js'
  import { texSpellcheck } from '../lib/spellcheck.js'
  import { countLatexWords } from '../lib/latex-words.js'
  import { wordCount, refreshWordCount } from '../lib/wordcount.svelte.js'
  import { environmentAt } from '../lib/latex-environment.js'
  import { definitionAt, resolveFile } from '../lib/latex-definition.js'
  import { autocompletion, completionKeymap, acceptCompletion, closeBrackets } from '@codemirror/autocomplete'
  import { latexCompletion, environmentCompletion, projectCompletion } from '../lib/latex-completions.js'
  import { getCompletionIndex, refreshCompletionIndex } from '../lib/completion-index.svelte.js'
  import { refreshOutline, outlineCursor } from '../lib/outline.svelte.js'
  import {
    search,
    searchKeymap,
    highlightSelectionMatches,
    openSearchPanel,
    findNext,
    findPrevious,
    selectNextOccurrence,
    gotoLine
  } from '@codemirror/search'
  import { LoadFile, OpenFile, RequestCompile, SaveContent } from '../../wailsjs/go/main/App.js'
  import { UNTITLED_BLOCKS, closeTab, focusPane, markActiveDocument, registerEditor, openFile, runCommand } from '../lib/actions.js'
  import { compilation } from '../lib/compilation.svelte.js'
  import { config } from '../lib/config.svelte.js'
  import { editorTheme } from '../lib/editor-theme.js'
  import { languageFor } from '../lib/languages.js'
  import { sync, syncForward } from '../lib/synctex.svelte.js'
  import { showToast, ui } from '../lib/ui.svelte.js'
  import { openPanes, panes, remapPath } from '../lib/panes.svelte.js'
  import { baseName, compileTarget, isTeXPath, workspace } from '../lib/workspace.svelte.js'

  /**
   * pane: 'primary' is Go's active document (OpenFile: it decides what is
   * compiled); 'secondary' is the second pane of the split editor
   * (LoadFile: it only edits and saves in place).
   * @type {{ pane?: import('../lib/ui.svelte.js').EditorPane }}
   */
  let { pane = 'p1' } = $props()
  // A pane never changes role: read once.
  const paneId = untrack(() => pane) // a pane never changes id
  // The focused pane is Go's active document: it opens files with OpenFile
  // (what is compiled follows it); the others only read them (LoadFile).
  let isFocused = $derived(panes.focused === paneId)

  // Two inactivity windows, both restarted by every keystroke:
  //  - 1 s → save to disk (cheap: protects the text early).
  //  - adaptive → ask Go to compile (expensive). The delay is
  //    max(3 s, 2 × last compile duration) from compilation.svelte.js, and
  //    auto-compile pauses for heavy documents (> 10 s).
  //    Cmd/Ctrl+S skips both and does both now.
  const SAVE_DELAY_MS = 1000
  const IS_MAC = navigator.platform.toUpperCase().includes('MAC')
  // macOS shows ⌘S, Linux/Windows Ctrl+S in the paused-compile notice.
  const SAVE_SHORTCUT = IS_MAC ? '⌘S' : 'Ctrl+S'

  // Commands the native menu (macOS) can run in the focused pane.
  const COMMANDS = {
    find: openSearchPanel,
    'find-next': findNext,
    'find-previous': findPrevious,
    'select-next': selectNextOccurrence,
    'goto-line': gotoLine,
    'toggle-comment': toggleComment,
    'goto-definition': goToDefinition,
    'rename-environment': renameEnvironment
  }

  // Spanish labels for the search panel and "go to line" dialog.
  const PHRASES = {
    Find: 'Buscar',
    Replace: 'Reemplazar',
    next: 'siguiente',
    previous: 'anterior',
    all: 'todas',
    'match case': 'mayúsculas',
    regexp: 'expresión regular',
    'by word': 'palabra completa',
    replace: 'reemplazar',
    'replace all': 'reemplazar todas',
    close: 'cerrar',
    'current match': 'coincidencia actual',
    'replaced $ matches': '$ coincidencias reemplazadas',
    'replaced match on line $': 'coincidencia reemplazada en la línea $',
    'on line': 'en la línea',
    'Go to line': 'Ir a la línea',
    go: 'ir',
    'No completions': 'Sin sugerencias'
  }

  const LABELS = {
    empty: 'Sin documento',
    loading: 'Abriendo…',
    saved: 'Guardado',
    dirty: 'Sin guardar',
    saving: 'Guardando…',
    error: 'Error al guardar',
    untitled: `Sin título · ${SAVE_SHORTCUT} para guardar`,
    loadError: 'No se pudo abrir el archivo'
  }

  /** @type {HTMLDivElement} */
  let container
  /** @type {EditorView | null} */
  let view = null
  // Read-only while there is no document or a file switch is in progress.
  const editability = new Compartment()
  const spelling = new Compartment()
  const spellAttributes = (enabled) => EditorView.contentAttributes.of(enabled ? { spellcheck: 'true', autocorrect: 'off', autocapitalize: 'off' } : { spellcheck: 'false' })
  let selectionWords = $state(null)
  let selectionTimer = null

  // ── Save bookkeeping (non-reactive: never rendered) ──────────────────────
  // docFile is the file whose text is in CodeMirror. Every save captures it
  // at flush time, so text can never be written to another file.
  let docFile = ''
  // untitled: CodeMirror holds the ⌘N document (main pane only). It has no
  // file yet: no autosave, no compile; ⌘S saves it (actions.js saveUntitled).
  let untitled = false
  // affects: saving docFile can change the PDF (Go: core.AffectsBuild). A
  // README.md that no document reads is only saved, never compiled.
  let affects = false
  // The CodeMirror state of each open tab of this pane (cursor, selection,
  // undo history), kept while the tab is open. The text always comes from
  // disk: a cached state is reused only if the file did not change.
  /** @type {Map<string, EditorState>} */
  const tabStates = new Map()
  let timer = null // pending save debounce
  let outlineTimer = null
  let compileTimer = null // pending compile debounce
  let saving = $state(false) // a SaveContent call is in flight
  let pending = false // a save was requested while another was in flight
  let dirty = false // the editor holds edits not yet sent to Go
  /** @type {((clean: boolean) => void)[]} */
  let idleWaiters = []
  let switchSeq = 0 // identifies the latest file switch

  /** @type {keyof typeof LABELS} */
  let status = $state('empty')
  let errorMsg = $state('')
  let fileName = $state('')
  let filePath = $state('')
  let conflict = $state('')
  let reloadNotice = $state(false)
  let noticeTimer = null
  let changeSeq = 0
  let editSeq = 0
  let reloading = false
  let conflictAffectsBuild = false

  // Tooltip of the large-project warning ("" = no warning).
  let healthTooltip = $derived(
    workspace.healthWarnings.length
      ? [...workspace.healthWarnings.map((w) => `• ${w.message}`), '', 'Solo es un aviso: no cambia nada.'].join('\n')
      : ''
  )

  // Called on every document change: restart both inactivity timers.
  // Keystrokes only reset timers; nothing crosses the IPC bridge here.
  function scheduleSave() {
    dirty = true
    if (untitled) {
      status = 'untitled' // nothing to save to until ⌘S picks a name
      return
    }
    status = 'dirty'
    if (reloading) conflict = 'changed'
    if (conflict) return
    clearTimeout(timer)
    timer = setTimeout(flush, SAVE_DELAY_MS)
    clearTimeout(compileTimer)
    compileTimer = null
    // Read at scheduling time: the delay adapts after every compilation.
    // compile.auto off (the default): typing never compiles; ⌘S does.
    if (config.autoCompile && !compilation.autoCompilePaused) {
      compileTimer = setTimeout(saveAndCompile, compilation.autoCompileDelayMs)
    }
  }

  /**
   * Saves pending edits now and, once they are on disk, asks Go to compile
   * (Go compiles the project's main file when there is one). Used by
   * Cmd/Ctrl+S, the toolbar and the 3 s idle timer. A failed save does not
   * compile: the PDF would not match the text.
   */
  async function saveAndCompile() {
    clearTimeout(compileTimer)
    compileTimer = null
    const clean = await waitIdle()
    // Nothing to compile without a document (e.g. behind the first-run screen).
    // "auto": Go rejects it if compile.auto was turned off meanwhile, and
    // may cancel it if a newer request makes it obsolete.
    if (clean && affects && compileTarget()) void RequestCompile('auto')
  }

  function cancelScheduledCompile() {
    clearTimeout(compileTimer)
    compileTimer = null
  }

  // Sends the latest content of docFile to Go. At most one SaveContent is in
  // flight; requests arriving meanwhile are coalesced into one follow-up.
  async function flush() {
    clearTimeout(timer)
    timer = null
    if (conflict || reloading) return settle()
    if (saving) {
      pending = true
      return
    }
    // The untitled document is "clean" only while it is empty: with text,
    // waitIdle() reports unsaved edits (so nothing switches away from it and
    // closing the window asks first).
    if (untitled) {
      dirty = (view?.state.doc.length ?? 0) > 0
      return settle()
    }
    if (!view || !docFile || !dirty) return settle()

    saving = true
    dirty = false
    status = 'saving'
    const path = docFile
    try {
      // Go saves and answers at once with { saved }; it does not wait for latexmk.
      const result = await SaveContent(path, view.state.doc.toString())
      if (result.affectsBuild) { void refreshCompletionIndex(); void refreshOutline(); void refreshWordCount() }
      if (path === docFile) affects = result.affectsBuild
      // If the user typed during the save, status is already 'dirty': keep it.
      if (status === 'saving') status = 'saved'
      errorMsg = ''
    } catch (err) {
      dirty = true // still unsaved: the next edit or Cmd+S retries
      status = 'error'
      errorMsg = String(err)
    } finally {
      saving = false
      if (pending) {
        pending = false
        flush()
      } else {
        settle()
      }
    }
  }

  // Resolves waitIdle() callers once nothing is pending.
  function settle() {
    if (saving || pending || timer) return
    const clean = !dirty && !conflict && !reloading
    idleWaiters.splice(0).forEach((resolve) => resolve(clean))
  }

  /** Saves pending edits now; resolves true if everything reached the disk. */
  function waitIdle() {
    const done = new Promise((resolve) => idleWaiters.push(resolve))
    flush()
    return done
  }

  function editabilityFor(canEdit) {
    return [EditorView.editable.of(canEdit), EditorState.readOnly.of(!canEdit)]
  }

  function setEditable(canEdit) {
    view?.dispatch({ effects: editability.reconfigure(editabilityFor(canEdit)) })
  }

  function goToDefinition(v) {
    if (!isTeXPath(docFile)) return false
    const cursor = v.state.selection.main.head
    const line = v.state.doc.lineAt(cursor)
    const definition = definitionAt(line.text, cursor - line.from)
    if (!definition) return false
    const { kind, name } = definition
    const index = getCompletionIndex()
    let target = null
    if (kind === 'label') {
      const lines = v.state.doc.toString().split('\n')
      for (let i = 0; i < lines.length; i++) {
        const clean = lines[i].replace(/(^|[^\\])(?:\\\\)*%.*/, '$1')
        if ([...clean.matchAll(/\\label\{([^{}]+)\}/g)].some((m) => m[1] === name)) { target = { file: docFile, line: i + 1 }; break }
      }
      target ||= (index.labels || []).find((item) => item.name === name)
    } else if (kind === 'cite') target = (index.citations || []).find((item) => item.key === name)
    else {
      const directory = (path) => path.replace(/[\\/][^\\/]*$/, '')
      const file = resolveFile(name, kind, [directory(compileTarget() || docFile), directory(docFile)], workspace.fileTree)
      if (file) target = { file, line: 1 }
    }
    if (target?.file && !/^(?:[A-Za-z]:[\\/]|[\\/])/.test(target.file)) {
      // Index paths are relative with "/": join them with the folder's own separator (Windows) so the
      // "one file never in two panes" comparison sees the same string as the tree.
      const sep = workspace.currentFolderPath.includes('\\') ? '\\' : '/'
      target = { ...target, file: `${workspace.currentFolderPath.replace(/[\\/]$/, '')}${sep}${target.file.replace(/\//g, sep)}` }
    }
    if (!target?.file) showToast(`No se encontró la definición de ${name}`, 'warning')
    else if (/\.(?:png|jpe?g|gif|svg|pdf|eps)$/i.test(target.file)) showToast('No se puede abrir este archivo en el editor', 'warning')
    else {
      sync.reveal = { file: target.file, line: target.line || 1, column: 0, length: 0, nonce: Date.now() }
      openFile(target.file)
    }
    return true
  }

  function renameEnvironment(v) {
    if (!isTeXPath(docFile)) return false
    const result = environmentAt(v.state.doc.toString(), v.state.selection.main.head)
    if (!result) return false
    if (!result.pair) {
      showToast(`Este \\begin{${result.current.name}} no tiene su \\end`, 'warning')
      return true
    }
    const ranges = [result.current, result.pair].sort((a, b) => a.from - b.from)
      .map((token) => EditorSelection.range(token.from, token.to))
    v.dispatch({ selection: EditorSelection.create(ranges) })
    return true
  }

  /** Selects the file of this pane ("" = none) in the shared state. */
  function select(path) {
    panes.files[paneId] = path
  }

  /**
   * Basic editor commands, all built into CodeMirror (no shortcuts of our own
   * except SyncTeX): undo/redo, find & replace (⌘F, ⌘G, ⇧⌘G), go to line
   * (⌥⌘G), next occurrence (⌘D), extra cursors with ⌥-click and column
   * selection with ⇧⌥-drag (like VS Code; ⌘-click stays SyncTeX), toggle
   * comment (⌘/), move/copy lines (⌥↑/↓, ⇧⌥↑/↓), delete line (⇧⌘K), indent
   * (⌘[ / ⌘]). On Linux/Windows ⌘ is Ctrl and ⌥ is Alt.
   */
  function createState(doc, canEdit, path = '') {
    return EditorState.create({
      doc,
      extensions: [
        lineNumbers(),
        lintGutter(),
        compileDiagnostics,
        referenceLinter(() => isTeXPath(path) ? getCompletionIndex() : null),
        spelling.of(spellAttributes(ui.spellcheck)),
        highlightActiveLineGutter(),
        highlightActiveLine(),
        highlightSpecialChars(),
        drawSelection(),
        dropCursor(),
        EditorState.allowMultipleSelections.of(true),
        EditorView.clickAddsSelectionRange.of((event) => event.altKey && !event.shiftKey),
        rectangularSelection({ eventFilter: (event) => event.altKey && event.shiftKey }),
        history(),
        indentOnInput(),
        bracketMatching(),
        ...(isTeXPath(path) ? [
          texSpellcheck,
          foldService.of(latexFoldService),
          foldGutter(),
          codeFolding(),
          closeBrackets({ brackets: ['{'] }),
          autocompletion({
            override: [
              (context) => environmentCompletion(context, getCompletionIndex()),
              (context) => projectCompletion(context, getCompletionIndex(), workspace.fileTree, path, compileTarget()),
              (context) => latexCompletion(context, getCompletionIndex())
            ],
            activateOnTyping: true,
            icons: false,
            maxRenderedOptions: 50
          })
        ] : []),
        highlightSelectionMatches(),
        search({ top: true }),
        EditorState.phrases.of(PHRASES),
        languageFor(path),
        EditorView.lineWrapping,
        editability.of(editabilityFor(canEdit)),
        // SyncTeX forward: ⌘-click (Ctrl-click on Linux/Windows) on a line.
        EditorView.domEventHandlers({
          focus() {
            if (panes.focused !== paneId) focusPane(paneId, false)
            return false
          },
          mousedown(event, v) {
            const mod = IS_MAC ? event.metaKey : event.ctrlKey
            if (!mod || event.button !== 0 || !isTeXPath(docFile)) return false
            const pos = v.posAtCoords({ x: event.clientX, y: event.clientY })
            if (pos == null) return false
            event.preventDefault()
            void syncForward(docFile, v.state.doc.lineAt(pos).number)
            return true
          }
        }),
        keymap.of([
          // SyncTeX forward from the cursor line, without the mouse.
          {
            key: 'Mod-Alt-j',
            preventDefault: true,
            run: (v) => {
              if (isTeXPath(docFile)) void syncForward(docFile, v.state.doc.lineAt(v.state.selection.main.head).number)
              return true
            }
          },
          ...(isTeXPath(path) ? [{ key: 'Tab', run: acceptCompletion }, ...completionKeymap] : []),
          ...(isTeXPath(path) ? [{ key: 'F12', run: goToDefinition }] : []),
          ...(isTeXPath(path) ? [{ key: 'F2', run: renameEnvironment }] : []),
          ...(isTeXPath(path) ? foldKeymap : []),
          ...defaultKeymap,
          ...historyKeymap,
          ...searchKeymap,
          indentWithTab
        ]),
        // Tokens only (lib/editor-theme.js): follows the light/dark theme
        // through CSS variables, without reconfiguring the view.
        editorTheme,
        EditorView.updateListener.of((update) => {
          if (update.docChanged && !update.transactions.every((tr) => tr.isUserEvent('external'))) { editSeq++; scheduleSave() }
          if (update.selectionSet || update.docChanged) {
            clearTimeout(selectionTimer)
            const selection = update.state.selection.main
            selectionWords = null
            if (!selection.empty) {
              const selectedState = update.state
              selectionTimer = setTimeout(() => { selectionWords = countLatexWords(selectedState.sliceDoc(selection.from, selection.to)) }, 200)
            }
          }
          if (update.selectionSet && panes.focused === paneId) {
            clearTimeout(outlineTimer)
            const file = docFile
            const line = update.state.doc.lineAt(update.state.selection.main.head).number
            outlineTimer = setTimeout(() => {
              if (panes.focused === paneId && docFile === file) Object.assign(outlineCursor, { file, line, pane: paneId })
            }, 200)
          }
        })
      ]
    })
  }

  function externalChange(event) {
    if (!view || untitled || event.path !== docFile) return false
    const revision = ++changeSeq
    conflictAffectsBuild ||= event.affectsBuild
    clearTimeout(timer)
    timer = null
    cancelScheduledCompile()
    if (event.removed || dirty || saving || conflict) {
      conflict = event.removed ? 'removed' : (conflict === 'removed' ? 'removed' : 'changed')
      settle()
    } else {
      void reloadExternal(revision, false)
    }
    return true
  }

  async function reloadExternal(revision, discard) {
    const path = docFile
    const seq = switchSeq
    const folder = workspace.currentFolderPath
    const edits = editSeq
    reloading = true
    try {
      const file = await LoadFile(path)
      if (!view || seq !== switchSeq || path !== docFile || folder !== workspace.currentFolderPath || revision !== changeSeq) return
      if (edits !== editSeq || (!discard && (dirty || saving || conflict))) {
        conflict = 'changed'
        clearTimeout(timer)
        timer = null
        cancelScheduledCompile()
        settle()
        return
      }
      const length = file.content.length
      const selection = EditorSelection.create(view.state.selection.ranges.map((range) =>
        EditorSelection.range(Math.min(range.anchor, length), Math.min(range.head, length))
      ), view.state.selection.mainIndex)
      const top = view.scrollDOM.scrollTop
      const left = view.scrollDOM.scrollLeft
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: file.content }, selection,
        annotations: [Transaction.userEvent.of('external'), Transaction.addToHistory.of(false)] })
      view.scrollDOM.scrollTop = top
      view.scrollDOM.scrollLeft = left
      dirty = false
      conflict = ''
      affects = file.affectsBuild
      status = 'saved'
      errorMsg = ''
      reloadNotice = true
      clearTimeout(noticeTimer)
      noticeTimer = setTimeout(() => { reloadNotice = false }, 3000)
      if (conflictAffectsBuild) {
        void refreshOutline()
        void refreshCompletionIndex()
        void refreshWordCount()
        if (config.autoCompile) void RequestCompile('auto')
      }
      conflictAffectsBuild = false
    } catch (err) {
      if (seq !== switchSeq || path !== docFile || revision !== changeSeq) return
      conflict = 'changed'
      errorMsg = String(err)
      status = 'loadError'
    } finally {
      if (revision === changeSeq) { reloading = false; settle() }
    }
  }

  async function keepChanges() {
    if (!conflict || saving) return
    const previousConflict = conflict
    conflict = ''
    dirty = true
    await flush()
    if (dirty && !conflict) conflict = previousConflict
    else conflictAffectsBuild = false
  }

  async function closeRemoved() {
    if (saving) return
    conflict = ''
    dirty = false
    conflictAffectsBuild = false
    await closeTab(paneId, docFile)
  }

  /** Shows `content` as the document `path`. setState fires no update listener (no autosave) and starts a fresh undo history for the file. */
  function load(path, content, target = '', affectsBuild = false) {
    if (isTeXPath(path)) { void refreshCompletionIndex(); void refreshOutline(); void refreshWordCount() }
    affects = affectsBuild
    clearTimeout(compileTimer) // OpenFile already queued a compile in Go
    compileTimer = null
    docFile = path
    dirty = false
    const cached = path ? tabStates.get(path) : undefined
    if (cached && cached.doc.toString() === content) {
      view.setState(cached) // back to a tab: same cursor and undo history
      setEditable(true)
    } else {
      view.setState(createState(content, path !== '', path))
    }
    // Go's compile target without a main file is the last .tex of this pane.
    const active = untrack(() => panes.focused === paneId)
    if (active && isTeXPath(path)) workspace.texFilePath = path
    // What Go compiles now (a chapter of a collection: its document's main.tex).
    if (active && target) workspace.compileTargetPath = target
    adopt(path)
    view.dispatch({ effects: spelling.reconfigure(spellAttributes(ui.spellcheck)) })
    applyCompileDiagnostics(view, path, compilation.diagnostics)
    status = path ? 'saved' : 'empty'
    errorMsg = ''
    if (path) view.focus()
    // A backward search may have asked for a line of this file.
    if (sync.reveal && sync.reveal.file === path) revealLine(sync.reveal.line, sync.reveal.column, sync.reveal.length)
  }

  /**
   * Selects line n (1-based), or only `length` characters from `column`
   * (1-based, a search match), and scrolls it to the middle.
   */
  function revealLine(n, column = 0, length = 0) {
    if (!view) return
    const line = view.state.doc.line(Math.min(Math.max(1, n), view.state.doc.lines))
    const from = column > 0 ? Math.min(line.from + column - 1, line.to) : line.from
    const to = column > 0 ? Math.min(from + length, line.to) : line.to
    view.dispatch({
      selection: { anchor: from, head: to },
      effects: EditorView.scrollIntoView(line.from, { y: 'center' })
    })
    view.focus()
    sync.reveal = null
  }

  /** Renames the current document in place (Save As): same text, new file. */
  function adopt(path) {
    if (untitled) {
      // ⌘S saved the untitled document: it is that file now.
      untitled = false
      dirty = false
      status = 'saved'
    }
    docFile = path
    filePath = path
    fileName = baseName(path)
  }

  /** ⌘N: an empty untitled document, after saving the current file. */
  async function showUntitled() {
    if (!view) return
    if (untitled) return view.focus()
    if (docFile) tabStates.set(docFile, view.state) // its tab keeps cursor and undo
    const seq = ++switchSeq
    changeSeq++
    reloading = false
    setEditable(false)
    const clean = await waitIdle()
    if (seq !== switchSeq) return
    if (!clean) {
      panes.untitled = '' // the current file could not be saved: stay on it
      setEditable(docFile !== '')
      return
    }
    clearTimeout(compileTimer)
    compileTimer = null
    untitled = true
    docFile = ''
    dirty = false
    view.setState(createState('', true, 'sin-titulo.tex'))
    filePath = ''
    fileName = 'Sin título'
    status = 'untitled'
    errorMsg = ''
    select('')
    view.focus()
  }

  /** Switches the editor to `target`, saving the current file first. */
  async function switchTo(target) {
    if (!view || (target === docFile && !untitled)) return
    // Remember the tab being left (before the read-only switch below).
    if (docFile && !untitled) tabStates.set(docFile, view.state)
    const seq = ++switchSeq
    changeSeq++
    reloading = false
    setEditable(false)

    const clean = await waitIdle()
    if (seq !== switchSeq) return
    if (!clean && untitled) {
      // The untitled document has text: never thrown away silently.
      panes.untitled = paneId
      setEditable(true)
      select('')
      showToast(UNTITLED_BLOCKS.replace('otro proyecto', 'otro archivo'), 'warning')
      return
    }
    untitled = false
    if (!clean) {
      // The current file could not be saved: stay on it instead of losing edits.
      sync.reveal = null // a pending SyncTeX jump must not fire later
      setEditable(docFile !== '')
      select(docFile)
      return
    }

    if (!target) return load('', '')
    status = 'loading'
    try {
      // The main pane makes it Go's active document; the second one only reads it.
      const opening = untrack(() => panes.focused === paneId)
      const file = await (opening ? OpenFile(target) : LoadFile(target))
      if (opening) markActiveDocument(file.path)
      if (seq !== switchSeq) return
      load(file.path, file.content, opening ? file.compileTarget : '', file.affectsBuild)
    } catch (err) {
      if (seq !== switchSeq) return
      status = 'loadError'
      errorMsg = String(err)
      sync.reveal = null
      setEditable(docFile !== '')
      // Keep the explorer selection truthful: the old file is still open.
      select(docFile)
    }
  }

  // Declared before the $effect below: effects run in order, so the view
  // exists when the first file switch happens.
  onMount(() => {
    view = new EditorView({ parent: container, state: createState('', false) })
    const unregister = registerEditor(pane, {
      save: flush,
      externalChange,
      forgetTab: (path) => tabStates.delete(path),
      cancelScheduledCompile,
      waitIdle,
      isDirty: () => dirty || saving || timer !== null,
      getContent: () => view?.state.doc.toString() ?? '',
      adopt,
      isUntitled: () => untitled,
      hasUntitledText: () => untitled && (view?.state.doc.length ?? 0) > 0,
      affectsBuild: () => affects,
      // The explorer moved a file or folder: same text, new path (no reload).
      renamePaths: (from, to) => {
        for (const [path, state] of [...tabStates]) {
          const moved = remapPath(path, from, to)
          if (moved !== path) {
            tabStates.delete(path)
            tabStates.set(moved, state)
          }
        }
        const moved = remapPath(docFile, from, to)
        if (moved !== docFile) adopt(moved)
      },
      focus: () => view?.focus(),
      run: (id) => {
        const command = COMMANDS[id]
        if (!view || !command) return false
        view.focus()
        return command(view)
      }
    })

    return () => {
      unregister()
      clearTimeout(compileTimer)
      clearTimeout(outlineTimer)
      clearTimeout(selectionTimer)
      clearTimeout(noticeTimer)
      switchSeq++ // abandon an in-flight switch
      if (dirty) flush() // persist edits still inside the debounce window
      view?.destroy()
      view = null
    }
  })

  // SyncTeX backward into the file already open. For another file, load()
  // reveals the line once the switch finishes.
  $effect(() => {
    const reveal = sync.reveal
    if (reveal) untrack(() => reveal.file === docFile && revealLine(reveal.line, reveal.column, reveal.length))
  })

  $effect(() => {
    const diagnostics = compilation.diagnostics
    untrack(() => { if (view) applyCompileDiagnostics(view, docFile, diagnostics) })
  })

  $effect(() => {
    const enabled = ui.spellcheck
    untrack(() => { if (view) view.dispatch({ effects: spelling.reconfigure(spellAttributes(enabled)) }) })
  })

  // A heavy result pauses auto-compile, and `ci config autocompile off`
  // disables it: drop a compile already scheduled so it does not fire.
  $effect(() => {
    if (compilation.autoCompilePaused || !config.autoCompile) {
      untrack(() => {
        clearTimeout(compileTimer)
        compileTimer = null
      })
    }
  })

  // The only place where the editor's document changes: when the selected
  // file changes. CodeMirror itself is never remounted.
  // A closed tab forgets its state.
  $effect(() => {
    const open = panes.tabs[paneId]
    const keep = new Set(open)
    untrack(() => {
      for (const path of tabStates.keys()) if (!keep.has(path)) tabStates.delete(path)
    })
  })

  // ⌘+ / ⌘- change the text size through a CSS variable: CodeMirror does not
  // notice (no resize), so it measures its lines again.
  $effect(() => {
    void ui.zoom
    untrack(() => view?.requestMeasure())
  })

  // ⌘N shows the untitled document in this pane instead.
  $effect(() => {
    const target = panes.files[paneId]
    const wantUntitled = panes.untitled === paneId
    untrack(() => void (wantUntitled ? showUntitled() : switchTo(target)))
  })
</script>

<div class="editor" class:focused={openPanes().length > 1 && isFocused}>
  {#if conflict}
    <div class="conflict" role="status">
      <span class="conflict-icon" aria-hidden="true">⚠</span>
      <span>{conflict === 'removed' ? 'Este archivo se borró o se movió fuera del editor.' : 'Este archivo cambió en disco.'}</span>
      {#if conflict === 'removed'}
        <button onclick={closeRemoved} disabled={saving}>Cerrar pestaña</button>
        <button class="primary" onclick={keepChanges} disabled={saving}>Volver a guardarlo</button>
      {:else}
        <button class="primary" onclick={() => reloadExternal(++changeSeq, true)} disabled={saving}>Recargar</button>
        <button onclick={keepChanges} disabled={saving}>Mantener mis cambios</button>
      {/if}
    </div>
  {/if}
  <div class="surface" bind:this={container}></div>
  {#if status === 'empty'}
    {#if openPanes().length === 1}
      <p class="empty">Abre una carpeta y elige un archivo (<code>.tex</code>, <code>.bib</code>…) en el explorador.</p>
    {:else}
      <p class="empty">Panel vacío: elige un archivo en el explorador o arrástralo aquí.</p>
    {/if}
  {/if}
  <footer class="statusbar">
    <span class="file" title={filePath}>{fileName}</span>
    {#if isFocused && healthTooltip}
      <!-- Large-project detector: only a warning with a tooltip, it changes nothing. -->
      <span class="health" role="note" title={healthTooltip} aria-label={healthTooltip}>⚠ Proyecto grande</span>
    {/if}
    {#if isFocused && !config.autoCompile && status !== 'empty'}
      <span class="auto-off" title="Actívala en la terminal: ci config autocompile on (o --project solo para este proyecto)">
        Compilación automática: off · {SAVE_SHORTCUT} compila
      </span>
    {:else if compilation.autoCompilePaused && status !== 'empty'}
      <span
        class="paused"
        role="status"
        title="La última compilación tardó {(compilation.durationMs / 1000).toFixed(1)} s"
      >
        Auto-compilación pausada (Documento pesado). Usa {SAVE_SHORTCUT} para compilar
      </span>
    {/if}
    {#if isTeXPath(filePath)}
      <span class="word-count" title="documento completo · {wordCount.files} archivos (sin comandos, comentarios ni matemáticas)">{selectionWords === null ? '' : `${selectionWords} de `}{wordCount.words} palabras</span>
    {/if}
    <button class="spelling" aria-pressed={ui.spellcheck} onclick={() => runCommand('toggle-spellcheck')}>Ortografía</button>
    <span class="status status-{status}" title={errorMsg}>{reloadNotice ? 'Recargado: cambió en disco' : LABELS[status]}</span>
  </footer>
</div>

<style>
  .editor {
    position: relative;
    height: 100%;
    display: flex;
    flex-direction: column;
    min-width: 0;
    background: var(--surface-editor);
  }

  /* Split editor: a thin accent marks the pane the explorer opens files in
     (A2, accent rule 2: the focused pane). */
  .editor.focused {
    box-shadow: inset 0 2px 0 var(--accent);
  }

  .conflict {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem;
    background: var(--surface-raised);
    border-bottom: 1px solid var(--border);
    color: var(--text-primary);
    font-size: var(--text-md);
    flex-wrap: wrap;
  }

  .conflict-icon { color: var(--warning); }
  .conflict button {
    min-height: 28px;
    padding: 0 0.5rem;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-primary);
    cursor: pointer;
  }
  .conflict button:hover { background: var(--surface-hover); }
  .conflict button.primary { background: var(--accent); color: var(--accent-contrast); }
  .conflict button:disabled { opacity: 0.5; cursor: default; }

  .surface {
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }

  .empty {
    position: absolute;
    inset: 0 0 1.6rem;
    display: grid;
    place-items: center;
    margin: 0;
    padding: 2rem;
    text-align: center;
    font-size: var(--text-md);
    color: var(--text-muted);
    pointer-events: none;
  }

  .empty code {
    font-family: var(--font-mono);
    color: var(--text-secondary);
  }

  /* Chrome: quiet, and stable while typing (A1: items keep their slot). */
  .statusbar {
    display: flex;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.25rem 0.75rem;
    border-top: 1px solid var(--border);
    background: var(--surface-base);
    font-size: var(--text-sm);
    color: var(--text-muted);
  }

  .paused {
    flex-shrink: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--warning);
  }

  .health {
    flex-shrink: 0;
    color: var(--warning);
    cursor: help;
  }

  .auto-off {
    flex-shrink: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text-muted);
    cursor: help;
  }

  .file {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    color: var(--text-secondary);
  }

  .word-count { flex: 0 0 130px; font-variant-numeric: tabular-nums; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
  .spelling { color: var(--text-muted); background: transparent; border: 0; cursor: pointer; transition: color var(--transition), background-color var(--transition); }
  .spelling:hover, .spelling[aria-pressed="true"] { color: var(--text-primary); background: var(--surface-hover); }

  .status {
    flex: 0 0 180px;
    text-align: right;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* Quiet success, visible problems (A1). */
  .status-saved {
    color: var(--text-muted);
  }

  .status-dirty,
  .status-saving,
  .status-loading {
    color: var(--text-secondary);
  }

  .status-error,
  .status-loadError {
    color: var(--danger);
  }
</style>
