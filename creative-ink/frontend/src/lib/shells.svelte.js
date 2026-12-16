// Integrated terminals of the "Terminal" tab (docs/MAP.md §4.3.4): real PTY
// sessions in Go (internal/shell), drawn with xterm.js. Like VS Code, they are
// arranged in groups: the list on the right shows one row per group, and a
// group can hold several panes side by side (split).
//
// Performance rules (the output of a busy command is the hot path):
//  - ONE listener per event (`shell:data`, `shell:exit`) for every session; it
//    dispatches by id through a plain Map, never through reactive state.
//  - Output never touches $state: it goes straight to xterm, which parses and
//    paints it on its own schedule.
//  - Flow control: Go stops reading the PTY once 256 KB are emitted and not
//    acknowledged. A chunk is acknowledged (AckShell) only when xterm has
//    parsed it, so a flood (`yes`, a huge `cat`) cannot fill the WebView's
//    memory: the shell simply waits.
//  - Output that arrives before its view is mounted is kept (bounded by that
//    same window) and written when the view attaches.
//
// Security: a session only receives what the user typed in it (ShellView's
// onData). Nothing here builds input from documents, logs or file names.

import { AckShell, CloseShellSession, OpenShellSession } from '../../wailsjs/go/main/App.js'
import { EventsOn } from '../../wailsjs/runtime/runtime.js'

/** Same limit as Go (internal/shell, MaxSessions). */
export const MAX_SESSIONS = 8
/** Panes of one group: more than this is unreadable in the bottom panel. */
export const MAX_PANES = 4

/** Size a session starts with; the view fits it as soon as it is laid out. */
const START_COLS = 80
const START_ROWS = 24

/**
 * @typedef {{ background: string, foreground: string, cursor: string, selection: string, ansi: string[] }} Palette
 * @typedef {{
 *   source: string, profile: string, fontFamily: string, fontSize: number, lineHeight: number,
 *   cursorStyle: 'block' | 'underline' | 'bar', cursorBlink: boolean,
 *   light: Palette, dark: Palette, warnings: string[]
 * }} Appearance
 * @typedef {{ id: string, panes: string[], sizes: number[] }} Group
 * @typedef {{ title: string, exited: boolean, code: number }} Session
 * @typedef {(data: string, done: () => void) => void} Writer
 */

// Terminal.app's "Basic" profile, the same defaults as Go
// (internal/shell/appearance.go). Used until GetTerminalAppearance answers, or
// if it fails.
const ANSI = [
  '#000000', '#990000', '#00a600', '#999900', '#0000b2', '#b200b2', '#00a6b2', '#bfbfbf',
  '#666666', '#e50000', '#00d900', '#e5e500', '#0000ff', '#e500e5', '#00e5e5', '#e5e5e5'
]

/** @type {Appearance} */
const DEFAULT_APPEARANCE = {
  source: 'default',
  profile: '',
  fontFamily: 'Menlo, "SF Mono", Consolas, "DejaVu Sans Mono", "Liberation Mono", monospace',
  fontSize: 13,
  lineHeight: 1,
  cursorStyle: 'block',
  cursorBlink: false,
  light: { background: '#ffffff', foreground: '#000000', cursor: '#929292', selection: '#b3d7ff', ansi: ANSI },
  dark: { background: '#1e1e1e', foreground: '#dfdfdf', cursor: '#929292', selection: '#3f638b', ansi: ANSI },
  warnings: []
}

export const shells = $state({
  /** @type {Group[]} */
  groups: [],
  /** Group shown in the panel. */
  active: '',
  /** Session with the keyboard (one per panel, like the editor's focused pane). */
  focused: '',
  /** @type {Record<string, Session>} */
  sessions: {},
  /** @type {Appearance} */
  appearance: DEFAULT_APPEARANCE,
  /** A session is being opened (the + and split buttons wait for it). */
  opening: false,
  /** Last error opening a terminal, shown in the panel until the next try. */
  error: ''
})

// --- Output dispatch (not reactive) ---------------------------------------

/** @type {Map<string, Writer>} */
const writers = new Map()
/** Output of sessions whose view is not mounted yet. @type {Map<string, { data: string, size: number }[]>} */
const pending = new Map()
/** Sessions closed by the UI: late events for them are dropped. @type {Set<string>} */
const closed = new Set()

/** Writes one chunk and acknowledges it once xterm has parsed it. */
function deliver(/** @type {Writer} */ write, /** @type {string} */ id, /** @type {string} */ data, /** @type {number} */ size) {
  write(data, () => {
    if (!closed.has(id)) AckShell(id, size).catch(() => {}) // the session may have ended meanwhile
  })
}

/**
 * The view of a session is ready to draw: it receives the output kept so far
 * and everything that follows. Returns the detach function.
 * @param {string} id @param {Writer} write
 */
export function attachWriter(id, write) {
  writers.set(id, write)
  const queued = pending.get(id)
  pending.delete(id)
  for (const chunk of queued ?? []) deliver(write, id, chunk.data, chunk.size)
  return () => {
    if (writers.get(id) === write) writers.delete(id)
  }
}

/**
 * Subscribes to the PTY events once for the whole app (App.svelte, onDestroy).
 * @returns {() => void}
 */
export function listenShellEvents() {
  const offData = EventsOn('shell:data', (/** @type {{ id: string, data: string, size: number }} */ event) => {
    const { id, data, size } = event
    if (closed.has(id)) return
    const write = writers.get(id)
    if (write) deliver(write, id, data, size)
    else {
      // Not attached yet. Bounded: Go sends at most 256 KB unacknowledged.
      const queue = pending.get(id)
      if (queue) queue.push({ data, size })
      else pending.set(id, [{ data, size }])
    }
  })
  const offExit = EventsOn('shell:exit', (/** @type {{ id: string, code: number }} */ event) => {
    const session = shells.sessions[event.id]
    if (!session || closed.has(event.id)) return
    if (event.code === 0) {
      // `exit` or Ctrl+D: the pane closes, as in VS Code.
      void closeTerminal(event.id)
      return
    }
    // Any other end (a crash, a killed shell) stays visible with its code.
    session.exited = true
    session.code = event.code
  })
  const onFocus = () => void refreshAppearance()
  window.addEventListener('focus', onFocus)
  return () => {
    offData()
    offExit()
    window.removeEventListener('focus', onFocus)
  }
}

// --- Appearance ----------------------------------------------------------

let appearanceKey = ''
let appearanceLoaded = false

/**
 * Reads the user's Terminal.app profile again (Go). Called when the first
 * terminal opens and when the window gets the focus back (the user may have
 * changed the profile meanwhile). Only replaces the state if it changed, so
 * the views do not reapply their options for nothing.
 */
export async function refreshAppearance() {
  if (shells.groups.length === 0 && appearanceLoaded) return // nothing to repaint
  // Not in App.js until `wails dev` regenerates the bindings: call it guarded.
  const get = /** @type {any} */ (window).go?.main?.App?.GetTerminalAppearance
  if (typeof get !== 'function') return
  try {
    const next = /** @type {Appearance} */ (await get())
    appearanceLoaded = true
    const key = JSON.stringify(next)
    if (key === appearanceKey || !validAppearance(next)) return
    appearanceKey = key
    shells.appearance = next
  } catch {
    // Keep what we have: the terminal still works with the defaults.
  }
}

/** @param {any} a @returns {a is Appearance} */
function validAppearance(a) {
  const palette = (/** @type {any} */ p) => p && typeof p.background === 'string' && Array.isArray(p.ansi) && p.ansi.length === 16
  return !!a && typeof a.fontFamily === 'string' && a.fontSize > 0 && palette(a.light) && palette(a.dark)
}

// --- Sessions and groups --------------------------------------------------

let nextGroup = 1
let nextTitle = 1

export function sessionCount() {
  return Object.keys(shells.sessions).length
}

/** Opens one PTY session in Go and registers it. @returns {Promise<string>} id, or '' if it failed */
async function openSession() {
  if (shells.opening) return ''
  if (sessionCount() >= MAX_SESSIONS) {
    shells.error = `Como mucho ${MAX_SESSIONS} terminales abiertas. Cierra alguna para abrir otra.`
    return ''
  }
  shells.opening = true
  shells.error = ''
  try {
    const id = await OpenShellSession(START_COLS, START_ROWS)
    closed.delete(id)
    shells.sessions[id] = { title: `Terminal ${nextTitle++}`, exited: false, code: 0 }
    void refreshAppearance()
    return id
  } catch (err) {
    shells.error = String(err)
    return ''
  } finally {
    shells.opening = false
  }
}

/** (+): a new terminal in a group of its own. */
export async function newTerminal() {
  const id = await openSession()
  if (!id) return
  const group = { id: `g${nextGroup++}`, panes: [id], sizes: [1] }
  shells.groups.push(group)
  shells.active = group.id
  shells.focused = id
}

/** ⊞: a new terminal next to the focused one, in the same group. */
export async function splitTerminal() {
  const group = activeGroup()
  if (!group) return newTerminal()
  if (group.panes.length >= MAX_PANES) {
    shells.error = `Como mucho ${MAX_PANES} terminales lado a lado.`
    return
  }
  const id = await openSession()
  if (!id) return
  // The group may have changed while Go opened the session.
  const target = shells.groups.find((g) => g.id === group.id)
  if (!target) {
    shells.groups.push({ id: `g${nextGroup++}`, panes: [id], sizes: [1] })
    shells.active = shells.groups[shells.groups.length - 1].id
  } else {
    const at = Math.max(0, target.panes.indexOf(shells.focused)) + 1
    target.panes.splice(at, 0, id)
    target.sizes = evenSizes(target.panes.length) // as VS Code: a split shares the width equally
    shells.active = target.id
  }
  shells.focused = id
}

/** Closes one terminal (✕, `exit`): ends its process and removes its pane. @param {string} id */
export async function closeTerminal(id) {
  if (!shells.sessions[id]) return
  closed.add(id)
  writers.delete(id)
  pending.delete(id)
  const index = shells.groups.findIndex((g) => g.panes.includes(id))
  if (index >= 0) {
    const group = shells.groups[index]
    const at = group.panes.indexOf(id)
    group.panes.splice(at, 1)
    if (group.panes.length === 0) {
      shells.groups.splice(index, 1)
      if (shells.active === group.id) shells.active = shells.groups[Math.min(index, shells.groups.length - 1)]?.id ?? ''
    } else {
      group.sizes = removeSize(group.sizes, at)
    }
  }
  delete shells.sessions[id]
  if (shells.focused === id) shells.focused = activeGroup()?.panes[0] ?? ''
  try {
    await CloseShellSession(id) // nil if it had already ended
  } catch {
    // Already gone in Go: nothing to do.
  }
}

/** Closes every terminal of a group (✕ of a row of the list). @param {string} groupId */
export async function closeGroup(groupId) {
  const group = shells.groups.find((g) => g.id === groupId)
  if (!group) return
  await Promise.all([...group.panes].map((id) => closeTerminal(id)))
}

/** @param {string} groupId */
export function showGroup(groupId) {
  const group = shells.groups.find((g) => g.id === groupId)
  if (!group) return
  shells.active = group.id
  if (!group.panes.includes(shells.focused)) shells.focused = group.panes[0]
}

/** @param {string} id */
export function focusTerminal(id) {
  if (!shells.sessions[id]) return
  shells.focused = id
  const group = shells.groups.find((g) => g.panes.includes(id))
  if (group) shells.active = group.id
}

/** @param {string} id @param {string} title */
export function setTitle(id, title) {
  const session = shells.sessions[id]
  const clean = title.replace(/[\u0000-\u001f\u007f]/g, '').trim().slice(0, 80)
  if (session && clean && session.title !== clean) session.title = clean
}

export function activeGroup() {
  return shells.groups.find((g) => g.id === shells.active)
}

/**
 * Divider between panes `at` and `at + 1` of a group: ratio is the share of
 * the first one inside the pair. Each pane keeps at least `min` of the group.
 * @param {string} groupId @param {number} at @param {number} ratio @param {number} min
 */
export function resizePanes(groupId, at, ratio, min) {
  const group = shells.groups.find((g) => g.id === groupId)
  if (!group || at < 0 || at + 1 >= group.sizes.length) return
  const pair = group.sizes[at] + group.sizes[at + 1]
  const first = Math.min(pair - min, Math.max(min, ratio * pair))
  if (!(first > 0) || pair - first <= 0) return
  group.sizes[at] = first
  group.sizes[at + 1] = pair - first
}

/** @param {string} groupId @param {number} at */
export function resetPanes(groupId, at) {
  const group = shells.groups.find((g) => g.id === groupId)
  if (!group || at + 1 >= group.sizes.length) return
  const half = (group.sizes[at] + group.sizes[at + 1]) / 2
  group.sizes[at] = half
  group.sizes[at + 1] = half
}

/** @param {number} n */
function evenSizes(n) {
  return Array.from({ length: n }, () => 1 / n)
}

/** The removed pane's space goes to the neighbours, proportionally. @param {number[]} sizes @param {number} at */
function removeSize(sizes, at) {
  const rest = sizes.filter((_, i) => i !== at)
  const total = rest.reduce((a, b) => a + b, 0)
  return total > 0 ? rest.map((s) => s / total) : evenSizes(rest.length)
}
