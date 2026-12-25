<script>
  // Drag handle on the Sidebar | Workspace boundary. It lives in the shell,
  // not inside the sidebar: the aside clips its children (overflow + contain)
  // and its scroller sits on the same pixels, so a handle inside it never got
  // the pointer in WKWebView. ←/→ with the keyboard, Home or double click reset.
  import { setSidebarWidth, ui } from '../lib/ui.svelte.js'

  const DEFAULT_WIDTH = 260
  let resizing = $state(false)

  /** @param {PointerEvent} event */
  function start(event) {
    if (event.button !== 0) return
    event.preventDefault()
    const handle = /** @type {HTMLElement} */ (event.currentTarget)
    try {
      handle.setPointerCapture(event.pointerId)
    } catch {
      // Window listeners below still follow the pointer.
    }
    const startX = event.clientX
    const startWidth = ui.sidebarWidth
    const widthAt = (/** @type {PointerEvent} */ e) => startWidth + (e.clientX - startX)
    resizing = true
    document.body.classList.add('resizing', 'resizing-col')
    const onmove = (/** @type {PointerEvent} */ e) => setSidebarWidth(widthAt(e))
    const onup = (/** @type {PointerEvent} */ e) => {
      resizing = false
      document.body.classList.remove('resizing', 'resizing-col')
      window.removeEventListener('pointermove', onmove)
      window.removeEventListener('pointerup', onup)
      window.removeEventListener('pointercancel', onup)
      setSidebarWidth(widthAt(e), true)
    }
    window.addEventListener('pointermove', onmove)
    window.addEventListener('pointerup', onup)
    window.addEventListener('pointercancel', onup)
  }

  /** @param {KeyboardEvent} event */
  function key(event) {
    const step = event.key === 'ArrowLeft' ? -16 : event.key === 'ArrowRight' ? 16 : 0
    if (step) setSidebarWidth(ui.sidebarWidth + step, true)
    else if (event.key === 'Home') setSidebarWidth(DEFAULT_WIDTH, true)
    else return
    event.preventDefault()
  }
</script>

<!-- A focusable separator is an ARIA widget: it takes the keyboard. -->
<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
<div
  class="resizer"
  class:resizing
  role="separator"
  aria-orientation="vertical"
  aria-label="Ancho de la barra lateral"
  aria-valuemin="180"
  aria-valuemax="560"
  aria-valuenow={ui.sidebarWidth}
  tabindex="0"
  title="Arrastra para cambiar el ancho · doble clic para restablecer"
  onpointerdown={start}
  onkeydown={key}
  ondblclick={() => setSidebarWidth(DEFAULT_WIDTH, true)}
></div>

<style>
  .resizer {
    position: absolute;
    top: 0;
    bottom: 0;
    /* Straddles the boundary: 3 px over the sidebar, 3 px over the editor. */
    left: calc(var(--actionbar-w) + var(--sidebar-w) - 3px);
    width: 6px;
    /* Above the workspace panes (z-index ≤ 5), below modals (≥ 10). */
    z-index: 8;
    cursor: col-resize;
    touch-action: none;
    background: transparent;
    transition: background-color var(--transition);
  }

  /* While dragging, body.resizing * drops pointer events; the handle keeps them. */
  :global(body.resizing) .resizer {
    pointer-events: auto;
  }

  .resizer::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    left: 2px;
    width: 2px;
    background: transparent;
    transition: background-color var(--transition);
  }

  .resizer:hover::after,
  .resizer.resizing::after,
  .resizer:focus-visible::after {
    background: var(--border-strong);
  }

  .resizer:focus-visible {
    outline: none;
  }
</style>
