<script>
  // Bottom panel (docs/MAP.md §4.3.4): "Errores LaTeX" | "Terminal CI" |
  // "Terminal". The two terminals can also be shown side by side (⊟ button),
  // the Terminal CI on the left and the real terminal (PTY) on the right, with
  // a draggable divider.
  //
  // Both terminals live in ONE container and are never moved in the DOM:
  // switching tabs or the side-by-side mode only changes their rectangle, so
  // xterm (and the CI history) are never remounted. A terminal that is not
  // shown is hidden with CSS and does not fit nor draw (its `active` is false).
  import { untrack } from 'svelte'
  import { compilation } from '../lib/compilation.svelte.js'
  import { terminal } from '../lib/terminal.svelte.js'
  import { closeBottomPanel, resetLayoutRatio, setLayoutRatio, toggleBottomSideBySide, ui } from '../lib/ui.svelte.js'
  import CompileLog from './CompileLog.svelte'
  import LocationBanner from './LocationBanner.svelte'
  import ShellPanel from './ShellPanel.svelte'
  import Splitter from './Splitter.svelte'
  import TerminalPanel from './TerminalPanel.svelte'

  /** @type {{ id: import('../lib/ui.svelte.js').BottomTab | 'both', label: string }[]} */
  const SINGLE_TABS = [
    { id: 'problems', label: 'Errores LaTeX' },
    { id: 'terminal', label: 'Terminal CI' },
    { id: 'shell', label: 'Terminal' }
  ]
  /** @type {{ id: import('../lib/ui.svelte.js').BottomTab | 'both', label: string }[]} */
  const SIDE_TABS = [
    { id: 'problems', label: 'Errores LaTeX' },
    { id: 'both', label: 'Terminal CI · Terminal' }
  ]

  /** @type {HTMLDivElement | undefined} */
  let termsEl = $state()

  let failed = $derived(compilation.status === 'error' && compilation.logs !== '')
  let side = $derived(ui.bottomSideBySide)
  let tabs = $derived(side ? SIDE_TABS : SINGLE_TABS)
  let showTerms = $derived(ui.bottomTab !== 'problems')
  let ciShown = $derived(showTerms && (side || ui.bottomTab === 'terminal'))
  let shellShown = $derived(showTerms && (side || ui.bottomTab === 'shell'))
  let ratio = $derived(ui.bottomSplitRatio)

  // A compile error opens the panel on its tab, unless the user already has
  // the panel open (then only the tab's red dot tells). If the error opened
  // it, a later successful compilation closes it again.
  $effect(() => {
    const status = compilation.status
    untrack(() => {
      if (status === 'error' && failed && !ui.bottomPanelOpen) {
        ui.bottomTab = 'problems'
        ui.bottomPanelOpen = true
        ui.bottomAutoOpened = true
      } else if (status === 'success' && ui.bottomAutoOpened) {
        closeBottomPanel()
      }
    })
  })

  /** @param {import('../lib/ui.svelte.js').BottomTab | 'both'} id */
  function isSelected(id) {
    return id === 'both' ? showTerms : ui.bottomTab === id
  }

  /** @param {import('../lib/ui.svelte.js').BottomTab | 'both'} id */
  function select(id) {
    // Side by side, the joint tab keeps whichever terminal was last chosen.
    if (id === 'both') {
      if (!showTerms) ui.bottomTab = 'terminal'
    } else {
      ui.bottomTab = id
    }
    ui.bottomAutoOpened = false
  }

  /** @param {boolean} shown @param {'left' | 'right'} at */
  function rect(shown, at) {
    if (!shown) return ''
    if (!side) return 'left:0;width:100%'
    return at === 'left' ? `left:0;width:${ratio * 100}%` : `left:${ratio * 100}%;width:${(1 - ratio) * 100}%`
  }
</script>

<!-- Always mounted (hidden when closed): the terminals keep their screen,
     scroll and half-typed command when the panel, the tab or the mode changes. -->
<section class="panel" class:closed={!ui.bottomPanelOpen} aria-label="Panel inferior">
  <div class="tabs" role="tablist">
    {#each tabs as tab (tab.id)}
      <button
        role="tab"
        id="tab-{tab.id}"
        aria-selected={isSelected(tab.id)}
        aria-controls={tab.id === 'problems' ? 'tabpanel-problems' : 'tabpanel-terms'}
        class:selected={isSelected(tab.id)}
        onclick={() => select(tab.id)}
      >
        {tab.label}
        {#if tab.id === 'problems' && failed}<span class="dot dot-error" aria-label="hay errores"></span>{/if}
        {#if tab.id !== 'problems' && tab.id !== 'shell' && terminal.running}
          <span class="dot dot-busy" aria-label="ejecutando"></span>
        {/if}
      </button>
    {/each}
    <button
      class="tool"
      class:on={side}
      aria-pressed={side}
      aria-label="Terminal CI y Terminal lado a lado"
      title={side ? 'Ver una terminal a la vez' : 'Ver la Terminal CI y la Terminal lado a lado'}
      onclick={toggleBottomSideBySide}
    >
      <!-- Lucide "square-split-horizontal" -->
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <path d="M8 19H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h3" />
        <path d="M16 5h3a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2h-3" />
        <path d="M12 4v16" />
      </svg>
    </button>
    <button class="close" onclick={closeBottomPanel} aria-label="Cerrar panel" title="Cerrar panel">✕</button>
  </div>

  <div id="tabpanel-problems" role="tabpanel" aria-labelledby="tab-problems" class="content" hidden={showTerms}>
    <CompileLog logs={compilation.logs} {failed} />
  </div>

  <!-- Both terminals: Terminal CI (internal `ci` commands, adds the prefix
       itself) and Terminal (the user's shell in a PTY). -->
  <div
    id="tabpanel-terms"
    role="tabpanel"
    aria-labelledby={side ? 'tab-both' : ui.bottomTab === 'shell' ? 'tab-shell' : 'tab-terminal'}
    class="content terms-wrap"
    hidden={!showTerms}
  >
    <LocationBanner />
    <div class="terms" bind:this={termsEl}>
      <div class="term" class:hidden={!ciShown} style={rect(ciShown, 'left')}>
        <TerminalPanel active={ui.bottomPanelOpen && ciShown} />
      </div>
      <div class="term" class:hidden={!shellShown} class:right={side} style={rect(shellShown, 'right')}>
        <ShellPanel active={ui.bottomPanelOpen && shellShown} />
      </div>
      {#if side}
        <div class="handle" style="left:calc({ratio * 100}% - 2px)">
          <Splitter
            orientation="vertical"
            {ratio}
            label="Ancho de la Terminal CI"
            container={() => termsEl}
            onchange={(r, persist) => setLayoutRatio('bottomSplitRatio', r, persist)}
            onreset={() => resetLayoutRatio('bottomSplitRatio')}
          />
        </div>
      {/if}
    </div>
  </div>
</section>

<style>
  /* Tabs on the chrome surface; the content (log, terminal) on the editor's
     surface, like a text canvas. One hairline separates it from the editor. */
  /* Its height comes from Workspace.svelte (.bottom), dragged on the divider. */
  .panel {
    flex: 1;
    min-height: 120px;
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--border);
    background: var(--surface-editor);
  }

  .panel.closed {
    display: none;
  }

  .tabs {
    display: flex;
    align-items: center;
    gap: 0.15rem;
    padding: 0.2rem 0.4rem;
    background: var(--surface-base);
  }

  .tabs button {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    padding: 0.2rem 0.6rem;
    border: 0;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-muted);
    font: inherit;
    font-size: var(--text-xs);
    font-weight: 500;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    cursor: pointer;
    transition: background-color var(--transition), color var(--transition);
  }

  .tabs button:hover {
    color: var(--text-primary);
    background: var(--surface-hover);
  }

  /* Active tab and pressed toggle: neutral (A2: the accent is not for tabs). */
  .tabs button.selected,
  .tabs .tool.on {
    color: var(--text-primary);
    background: var(--surface-active);
  }

  .tabs button:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  .tabs .tool {
    margin-left: auto;
    padding: 0.2rem 0.35rem;
  }

  .tool svg {
    width: 16px;
    height: 16px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--icon-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
  }

  .tabs .close {
    text-transform: none;
  }

  .dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
  }

  .dot-error {
    background: var(--danger);
  }

  .dot-busy {
    background: var(--text-secondary);
  }

  .content {
    flex: 1;
    min-height: 0;
  }

  .content[hidden] {
    display: none;
  }

  .terms-wrap {
    display: flex;
    flex-direction: column;
  }

  .terms {
    position: relative;
    flex: 1;
    min-height: 0;
  }

  .term {
    position: absolute;
    top: 0;
    bottom: 0;
    min-width: 0;
    box-sizing: border-box;
  }

  .term.hidden {
    display: none;
  }

  /* Side by side: one hairline between the two (the divider sits on it). */
  .term.right {
    border-left: 1px solid var(--border);
  }

  .handle {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 2;
    display: flex;
  }
</style>
