// Purely visual UI state (which drawer is open, which modal is visible).
// It lives only in the frontend and is never sent to Go.

/** @typedef {'explorer' | 'search' | 'outline'} SidebarTool */
/** @typedef {'problems' | 'terminal' | 'shell'} BottomTab  'terminal' = Terminal CI, 'shell' = Terminal (PTY) */
/** @typedef {import('./layout.js').PaneId} EditorPane  'p1'…'p4' (panes.svelte.js) */
/** @typedef {'pdf' | 'minimal' | 'multi'} EditorMode */

// Declared before `ui`: its initial values read them.

// Layout preferences (purely visual: localStorage, never Go). Ratios are the
// share of the first element: the editors next to the preview, the bottom
// panel inside the editor column.
const PREFS = {
  editorRatio: { key: 'creative-ink.editorRatio', min: 0.25, max: 0.8, def: 0.5 },
  bottomRatio: { key: 'creative-ink.bottomRatio', min: 0.15, max: 0.75, def: 0.35 },
  /** Side by side: share of the bottom panel's width for the Terminal CI. */
  bottomSplitRatio: { key: 'creative-ink.bottomSplitRatio', min: 0.2, max: 0.8, def: 0.4 },
  zoom: { key: 'creative-ink.zoom', min: 0.7, max: 2, def: 1 },
  /** Width of the sidebar drawer, in CSS px (dragged from its right edge). */
  sidebarWidth: { key: 'creative-ink.sidebarWidth', min: 180, max: 560, def: 260 }
}
export const ZOOM_STEP = 0.1

/** @param {keyof typeof PREFS} name */
function readPref(name) {
  const { key, min, max, def } = PREFS[name]
  try {
    const raw = localStorage.getItem(key)
    const saved = raw === null ? NaN : Number(raw)
    if (saved >= min && saved <= max) return saved
  } catch {
    // Storage unavailable: defaults.
  }
  return def
}

function readFlag(/** @type {string} */ key, /** @type {string} */ def) {
  try {
    return localStorage.getItem(key) ?? def
  } catch {
    return def
  }
}

/** @returns {EditorMode} */
function readMode() {
  const mode = readFlag('creative-ink.editorMode', 'minimal')
  return mode === 'pdf' || mode === 'multi' ? mode : 'minimal'
}

/** Remembers the editor mode (actions.js setEditorMode applies it). */
export function saveEditorMode(/** @type {EditorMode} */ mode) {
  ui.editorMode = mode
  writePref('creative-ink.editorMode', mode)
}

function writePref(/** @type {string} */ key, /** @type {string} */ value) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // Not persisted; it still applies for this session.
  }
}

export const ui = $state({
  spellcheck: readFlag('creative-ink.spellcheck', 'false') === 'true',
  sidebarOpen: false,
  /** Drawer width in px (setSidebarWidth). */
  sidebarWidth: readPref('sidebarWidth'),
  /** @type {SidebarTool} */
  activeTool: 'explorer',
  healthOpen: false,
  /** Explorer folders the user expanded or collapsed, by absolute path. */
  /** @type {Record<string, boolean>} */
  expandedDirs: {},
  /** Bottom panel under the editor: "Errores LaTeX" | "Terminal CI" | "Terminal". */
  bottomPanelOpen: false,
  /** @type {BottomTab} */
  bottomTab: 'problems',
  /** Opened by a compile error (not by the user): closes again on success. */
  bottomAutoOpened: false,
  /** Start screen reopened by the user while a project is open. */
  startOpen: false,
  // The editor panes, their files and their arrangement: panes.svelte.js.
  /** Minimalista: share of the width for the code next to the preview. */
  editorRatio: readPref('editorRatio'),
  /** Share of the editor column's height for the bottom panel. */
  bottomRatio: readPref('bottomRatio'),
  /** Terminal CI and Terminal side by side in the bottom panel (one tab, a divider). */
  bottomSideBySide: readFlag('creative-ink.bottomSideBySide', 'false') === 'true',
  /** Side by side: share of the width for the Terminal CI (left). */
  bottomSplitRatio: readPref('bottomSplitRatio'),
  /** The PDF preview is shown (it stays mounted when hidden: same PDF and page). */
  previewVisible: readFlag('creative-ink.previewVisible', 'true') !== 'false',
  /** @type {'left' | 'right'} */
  previewSide: readFlag('creative-ink.previewSide', 'right') === 'left' ? 'left' : 'right',
  /** UI and editor text zoom (⌘+ / ⌘- / ⌘0); the PDF has its own. */
  zoom: readPref('zoom'),
  /**
   * PDF view: 'continuous' (pdf.js PDFViewer: scroll, zoom, text) or
   * 'page' (the original one-page canvas). Block B2 of §4.4 #9, on trial.
   * @type {'continuous' | 'page'}
   */
  pdfMode: readFlag('creative-ink.pdfMode', 'continuous') === 'page' ? 'page' : 'continuous',
  /**
   * Editor mode (docs/MAP.md §4.4, #9): 'pdf' only the PDF (presenting
   * Beamer slides or an article, the code hidden), 'minimal' one code pane
   * and the viewer (the original idea), 'multi' panes with tabs (VS Code).
   * @type {EditorMode}
   */
  editorMode: readMode(),
  /** The mode menu of the ActionBar is open. */
  modeMenuOpen: false,
  /**
   * Explorer: the name field of a new file or folder (in `parent`), and the
   * right-click menu that opens it. @type {{ kind: 'file' | 'folder', parent: string } | null}
   */
  treeCreate: null,
  /** @type {{ x: number, y: number, parent: string } | null} */
  treeMenu: null,
  /** A short message at the bottom (dropped files that cannot be opened…). @type {{ id: number, text: string, level: 'info' | 'warning' } | null} */
  toast: null
})

let toastTimer = 0
let toastId = 0

/**
 * Shows a short message for a few seconds (purely visual). Go writes the
 * texts; the UI only shows them.
 * @param {string} text
 * @param {'info' | 'warning'} [level]
 */
export function showToast(text, level = 'info') {
  ui.toast = { id: ++toastId, text, level }
  clearTimeout(toastTimer)
  toastTimer = setTimeout(() => (ui.toast = null), 6000)
}


/**
 * Sets a layout ratio (clamped); with persist, it is remembered.
 * @param {'editorRatio' | 'bottomRatio' | 'bottomSplitRatio'} name
 * @param {number} ratio
 * @param {boolean} [persist]
 */
export function setLayoutRatio(name, ratio, persist = false) {
  const { key, min, max } = PREFS[name]
  ui[name] = Math.min(max, Math.max(min, ratio))
  if (persist) writePref(key, String(ui[name]))
}

/** Sets the sidebar width in px (clamped); with persist, it is remembered. */
export function setSidebarWidth(/** @type {number} */ px, persist = false) {
  const { key, min, max } = PREFS.sidebarWidth
  ui.sidebarWidth = Math.round(Math.min(max, Math.max(min, px)))
  if (persist) writePref(key, String(ui.sidebarWidth))
}

/** Restores a layout ratio to its default (double click on a divider). */
export function resetLayoutRatio(/** @type {'editorRatio' | 'bottomRatio' | 'bottomSplitRatio'} */ name) {
  setLayoutRatio(name, PREFS[name].def, true)
}

/** Shows or hides the PDF preview (⌥⌘P). In "Solo PDF" it brings the code back instead. */
export function togglePreview() {
  if (ui.editorMode === 'pdf') {
    saveEditorMode('minimal')
    return
  }
  ui.previewVisible = !ui.previewVisible
  writePref('creative-ink.previewVisible', String(ui.previewVisible))
}

/** Shows or hides the preview (remembered). */
export function setPreviewVisible(/** @type {boolean} */ visible) {
  ui.previewVisible = visible
  writePref('creative-ink.previewVisible', String(visible))
}

/** Moves the preview to the other side of the editors. */
export function swapPreviewSide() {
  ui.previewSide = ui.previewSide === 'right' ? 'left' : 'right'
  writePref('creative-ink.previewSide', ui.previewSide)
}

/** Switches the PDF view between continuous and one page. */
export function setPdfMode(/** @type {'continuous' | 'page'} */ mode) {
  ui.pdfMode = mode
  writePref('creative-ink.pdfMode', mode)
}

/** ⌘+ / ⌘- (step) and ⌘0 (0 = back to 100 %). */
export function zoomBy(/** @type {number} */ step) {
  const { key, min, max, def } = PREFS.zoom
  const next = step === 0 ? def : Math.round((ui.zoom + step) * 10) / 10
  ui.zoom = Math.min(max, Math.max(min, next))
  writePref(key, String(ui.zoom))
}

/**
 * Opens the sidebar on `tool`, or closes it if that tool is already showing
 * (the usual activity-bar behaviour).
 * @param {SidebarTool} tool
 */
export function toggleTool(tool) {
  if (ui.sidebarOpen && ui.activeTool === tool) {
    ui.sidebarOpen = false
  } else {
    ui.activeTool = tool
    ui.sidebarOpen = true
  }
}

export function toggleSidebar() {
  ui.sidebarOpen = !ui.sidebarOpen
}

/** Expands or collapses an explorer folder. */
export function setDirExpanded(/** @type {string} */ path, /** @type {boolean} */ expanded) {
  ui.expandedDirs[path] = expanded
}

/**
 * Shows a bottom-panel tab, or closes the panel if that tab is already
 * visible (Ctrl+` / ⌘J and the action bar toggle the terminal this way).
 * @param {BottomTab} tab
 */
export function toggleBottomTab(tab) {
  // Solo PDF hides the editor column, and the bottom panel lives in it:
  // bring the code back and show the tab (never close what was not visible).
  if (ui.editorMode === 'pdf') {
    saveEditorMode('minimal')
    ui.bottomTab = tab
    ui.bottomPanelOpen = true
    ui.bottomAutoOpened = false
    return
  }
  if (ui.bottomPanelOpen && ui.bottomTab === tab) {
    ui.bottomPanelOpen = false
  } else {
    ui.bottomTab = tab
    ui.bottomPanelOpen = true
  }
  ui.bottomAutoOpened = false // the user is in control now
}

/** Terminal tab shown last, reopened by toggleTerminals. @type {'terminal' | 'shell'} */
let lastTerminalTab = 'terminal'

/**
 * Ctrl+` / ⌘J and the action bar: show the terminals (the one seen last, or
 * both side by side) or close the panel if a terminal is already visible.
 */
export function toggleTerminals() {
  const onTerminal = ui.bottomTab === 'terminal' || ui.bottomTab === 'shell'
  if (onTerminal) lastTerminalTab = /** @type {'terminal' | 'shell'} */ (ui.bottomTab)
  if (ui.editorMode !== 'pdf' && ui.bottomPanelOpen && onTerminal) {
    ui.bottomPanelOpen = false
    ui.bottomAutoOpened = false
    return
  }
  toggleBottomTab(lastTerminalTab) // never visible here: it only opens
}

/**
 * Terminal CI | Terminal side by side, or one per tab. Side by side, both
 * tabs show the pair; leaving it keeps the tab that was shown.
 */
export function toggleBottomSideBySide() {
  ui.bottomSideBySide = !ui.bottomSideBySide
  writePref('creative-ink.bottomSideBySide', String(ui.bottomSideBySide))
  if (ui.bottomSideBySide && ui.bottomTab === 'problems') ui.bottomTab = 'terminal'
  ui.bottomPanelOpen = true
  ui.bottomAutoOpened = false
}

export function closeBottomPanel() {
  ui.bottomPanelOpen = false
  ui.bottomAutoOpened = false
}

export function toggleSpellcheck() {
  ui.spellcheck = !ui.spellcheck
  writePref('creative-ink.spellcheck', String(ui.spellcheck))
}
