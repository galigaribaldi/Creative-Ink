<script>
  // One terminal pane: an xterm.js view of one PTY session in Go
  // (internal/shell, docs/MAP.md §4.3.4). Always mounted while its session
  // lives (hidden with CSS, never {#if}): unmounting would lose the screen
  // and the scrollback.
  //
  // Hot path rules (see lib/shells.svelte.js): output goes straight from the
  // global listener to term.write, never through $state; a chunk is
  // acknowledged to Go once xterm has parsed it (flow control). Resizes are
  // debounced and only reach Go when the grid (cols × rows) really changes.
  //
  // Security: the PTY only receives what xterm's onData gives (keys the user
  // typed, pastes, and the terminal's standard replies to queries). Links
  // inside the output never navigate the WebView.
  import { onDestroy, onMount } from 'svelte'
  import { Terminal } from '@xterm/xterm'
  import { FitAddon } from '@xterm/addon-fit'
  import '@xterm/xterm/css/xterm.css'
  import { ResizeShell, WriteShell } from '../../wailsjs/go/main/App.js'
  import { attachWriter, closeTerminal, focusTerminal, setTitle, shells } from '../lib/shells.svelte.js'
  import { theme } from '../lib/theme.svelte.js'

  /** @type {{ id: string, visible: boolean, focused: boolean }} */
  let { id, visible, focused } = $props()

  const IS_MAC = navigator.platform.toUpperCase().includes('MAC')
  const FIT_DELAY_MS = 100
  const FONT_WAIT_MS = 1500

  /** @type {HTMLDivElement | undefined} */
  let host = $state()
  /** @type {Terminal | undefined} */
  let term
  /** @type {FitAddon | undefined} */
  let fit
  let ready = $state(false)
  let destroyed = false
  /** @type {(() => void) | undefined} */
  let detach
  /** @type {ResizeObserver | undefined} */
  let observer
  /** @type {ReturnType<typeof setTimeout> | undefined} */
  let fitTimer

  let session = $derived(shells.sessions[id])
  let palette = $derived(theme.resolved === 'light' ? shells.appearance.light : shells.appearance.dark)

  /** @param {import('../lib/shells.svelte.js').Palette} p */
  function xtermTheme(p) {
    const a = p.ansi
    return {
      background: p.background,
      foreground: p.foreground,
      cursor: p.cursor,
      cursorAccent: p.background,
      selectionBackground: p.selection,
      black: a[0], red: a[1], green: a[2], yellow: a[3], blue: a[4], magenta: a[5], cyan: a[6], white: a[7],
      brightBlack: a[8], brightRed: a[9], brightGreen: a[10], brightYellow: a[11],
      brightBlue: a[12], brightMagenta: a[13], brightCyan: a[14], brightWhite: a[15]
    }
  }

  /** Waits (bounded) for the profile's font, so xterm measures the right cell. */
  async function waitForFont(/** @type {string} */ family, /** @type {number} */ size) {
    if (!document.fonts?.load) return
    const timeout = new Promise((resolve) => setTimeout(resolve, FONT_WAIT_MS))
    const load = Promise.all([
      document.fonts.load(`${size}px ${family}`),
      document.fonts.load(`bold ${size}px ${family}`)
    ]).catch(() => {})
    await Promise.race([load, timeout])
  }

  /** Fits the grid to the pane. Skipped while hidden or not laid out. */
  function fitNow() {
    if (!term || !fit || !host || !visible) return
    if (host.clientWidth === 0 || host.clientHeight === 0) return
    const dims = fit.proposeDimensions()
    if (!dims || !Number.isFinite(dims.cols) || !Number.isFinite(dims.rows)) return
    if (dims.cols === term.cols && dims.rows === term.rows) return
    fit.fit() // term.onResize sends the new grid to Go
  }

  function scheduleFit() {
    clearTimeout(fitTimer)
    fitTimer = setTimeout(fitNow, FIT_DELAY_MS)
  }

  /**
   * Which keys stay with the app instead of the shell. Returning false makes
   * xterm ignore the key and let it bubble to App.svelte's shortcuts.
   * @param {KeyboardEvent} event
   */
  function keyFilter(event) {
    if (!term) return true
    const key = event.key.toLowerCase()
    if (event.ctrlKey && !event.metaKey && event.code === 'Backquote') return false // toggle terminal
    if (IS_MAC) {
      if (!event.metaKey) return true // Ctrl and ⌥ belong to the shell
      if (event.type === 'keydown') {
        if (key === 'k' && !event.shiftKey && !event.altKey) {
          event.preventDefault()
          term.clear()
        } else if (key === 'a' && !event.shiftKey && !event.altKey) {
          event.preventDefault()
          term.selectAll()
        }
      }
      // ⌘C / ⌘V: the native Edit menu copies and pastes through xterm's
      // textarea. Every other ⌘ shortcut is the app's.
      return false
    }
    // Linux and Windows: Ctrl is the shell's (Ctrl+C, Ctrl+R, Ctrl+J…) except
    // copy/paste with Shift and the app shortcuts that never mean anything
    // to a shell.
    if (!event.ctrlKey) return true
    if (event.shiftKey && !event.altKey && (key === 'c' || key === 'v')) {
      if (event.type === 'keydown') {
        event.preventDefault()
        if (key === 'c') {
          if (term.hasSelection()) navigator.clipboard?.writeText(term.getSelection()).catch(() => {})
        } else {
          navigator.clipboard?.readText().then((text) => {
            if (text && term && !destroyed) term.paste(text)
          }).catch(() => {})
        }
      }
      return false
    }
    if (event.shiftKey && !event.altKey && (key === 'n' || key === 's' || key === 'f')) return false
    if (event.altKey && !event.shiftKey && (key === 'n' || key === 'p' || event.code === 'KeyN' || event.code === 'KeyP')) return false
    return true
  }

  onMount(async () => {
    const look = shells.appearance
    await waitForFont(look.fontFamily, look.fontSize)
    if (destroyed || !host) return
    term = new Terminal({
      fontFamily: look.fontFamily,
      fontSize: look.fontSize,
      lineHeight: look.lineHeight,
      cursorStyle: look.cursorStyle,
      cursorBlink: look.cursorBlink,
      cursorInactiveStyle: 'outline',
      scrollback: 5000,
      theme: xtermTheme(palette),
      // OSC 8 and detected links: never navigate the WebView.
      linkHandler: { activate() {}, allowNonHttpProtocols: false },
      macOptionIsMeta: false, // ⌥ writes @, [, { … on Spanish keyboards
      macOptionClickForcesSelection: true,
      minimumContrastRatio: 1,
      smoothScrollDuration: 0,
      allowProposedApi: false
    })
    fit = new FitAddon()
    term.loadAddon(fit)
    term.attachCustomKeyEventHandler(keyFilter)
    term.open(host)

    term.onData((data) => {
      if (shells.sessions[id]?.exited) return
      WriteShell(id, data).catch(() => {}) // the session may have just ended
    })
    term.onTitleChange((title) => setTitle(id, title))
    term.onResize(({ cols, rows }) => {
      ResizeShell(id, cols, rows).catch(() => {})
    })
    term.textarea?.addEventListener('focus', () => focusTerminal(id))

    observer = new ResizeObserver(scheduleFit)
    observer.observe(host)
    fitNow()
    // Output kept while mounting is written now; from here on, straight in.
    detach = attachWriter(id, (data, done) => term?.write(data, done))
    ready = true
    if (focused && visible) term.focus()
  })

  // Profile or theme changed (Terminal.app edited, light/dark switched).
  $effect(() => {
    const look = shells.appearance
    const colors = xtermTheme(palette)
    if (!ready || !term) return
    const o = term.options
    if (o.fontFamily !== look.fontFamily) o.fontFamily = look.fontFamily
    if (o.fontSize !== look.fontSize) o.fontSize = look.fontSize
    if (o.lineHeight !== look.lineHeight) o.lineHeight = look.lineHeight
    if (o.cursorStyle !== look.cursorStyle) o.cursorStyle = look.cursorStyle
    if (o.cursorBlink !== look.cursorBlink) o.cursorBlink = look.cursorBlink
    o.theme = colors
    scheduleFit() // a new font changes the cell size
  })

  // Shown again (tab, group or panel): fit to what changed while hidden.
  $effect(() => {
    if (ready && visible) scheduleFit()
  })

  $effect(() => {
    if (ready && visible && focused && term && document.activeElement !== term.textarea) term.focus()
  })

  onDestroy(() => {
    destroyed = true
    clearTimeout(fitTimer)
    observer?.disconnect()
    detach?.()
    term?.dispose()
    term = undefined
  })
</script>

<div class="pane" class:focused style:background={palette.background}>
  <div class="host" bind:this={host}></div>
  {#if session?.exited}
    <div class="exited" role="status">
      <span>El proceso terminó con el código {session.code}.</span>
      <button onclick={() => closeTerminal(id)}>Cerrar terminal</button>
    </div>
  {/if}
</div>

<style>
  /* The pane paints with the profile's background (Go data, not a token):
     the terminal is the user's own, like the PDF sheet is the document's. */
  .pane {
    position: relative;
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    box-sizing: border-box;
    padding: 4px 0 0 8px;
  }

  .host {
    width: 100%;
    height: 100%;
  }

  /* xterm's own scrollbar area keeps the terminal's colors. */
  .host :global(.xterm-viewport) {
    background-color: transparent !important;
  }

  .exited {
    position: absolute;
    left: 8px;
    right: 8px;
    bottom: 8px;
    display: flex;
    align-items: center;
    gap: 0.6rem;
    padding: 0.35rem 0.6rem;
    border-radius: var(--radius-sm);
    background: var(--surface-raised);
    box-shadow: var(--shadow-overlay);
    color: var(--text-secondary);
    font: var(--text-sm) var(--font-ui);
  }

  .exited button {
    margin-left: auto;
    padding: 0.15rem 0.6rem;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-primary);
    font: inherit;
    cursor: pointer;
    transition: background-color var(--transition);
  }

  .exited button:hover {
    background: var(--surface-hover);
  }
</style>
