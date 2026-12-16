<script>
  // The "Terminal" tab (docs/MAP.md §4.3.4): real PTY sessions arranged like
  // VS Code's terminal panel. Groups on the left (one visible at a time, each
  // with up to MAX_PANES side by side and draggable dividers) and the list of
  // groups on the right with +, split and "Terminal del sistema".
  //
  // Every pane of every group stays mounted (hidden with CSS, never {#if}):
  // unmounting would lose the screen and the scrollback, and remounting xterm
  // is the expensive part. A hidden pane never fits nor draws (ShellView skips
  // it while `visible` is false).
  import { openSystemTerminal } from '../lib/actions.js'
  import {
    MAX_PANES,
    MAX_SESSIONS,
    closeGroup,
    newTerminal,
    resetPanes,
    resizePanes,
    sessionCount,
    shells,
    showGroup,
    splitTerminal
  } from '../lib/shells.svelte.js'
  import ShellView from './ShellView.svelte'
  import Splitter from './Splitter.svelte'

  /** @type {{ active: boolean }} */
  let { active } = $props()

  /** Narrowest pane along a divider (px). */
  const MIN_PANE_PX = 120

  /** @type {Record<string, HTMLDivElement>} */
  const groupEls = {}
  let nativeError = $state('')
  /** The first terminal opens by itself once, when the tab is first shown empty. */
  let autoOpened = false

  $effect(() => {
    if (!active) {
      autoOpened = false // shown empty again later: open one again, as VS Code
      return
    }
    if (!autoOpened && shells.groups.length === 0 && !shells.opening) {
      autoOpened = true
      void newTerminal()
    }
  })

  let full = $derived(sessionCount() >= MAX_SESSIONS)
  let groupFull = $derived((shells.groups.find((g) => g.id === shells.active)?.panes.length ?? 0) >= MAX_PANES)

  /** @param {import('../lib/shells.svelte.js').Group} group */
  function label(group) {
    return group.panes.map((id) => shells.sessions[id]?.title ?? '').filter(Boolean).join(' · ')
  }

  /** Start of pane `at` inside its group (fraction). @param {number[]} sizes @param {number} at */
  function startOf(sizes, at) {
    let x = 0
    for (let i = 0; i < at; i++) x += sizes[i]
    return x
  }

  /** @param {number[]} sizes @param {number} at */
  function paneStyle(sizes, at) {
    return `left:${startOf(sizes, at) * 100}%;width:${sizes[at] * 100}%`
  }

  /** The two panes a divider separates, as a box the Splitter can measure. @param {string} groupId @param {number} at */
  function pairBox(groupId, at) {
    return /** @type {HTMLElement} */ (
      /** @type {unknown} */ ({
        getBoundingClientRect() {
          const group = shells.groups.find((g) => g.id === groupId)
          const box = groupEls[groupId]?.getBoundingClientRect()
          if (!group || !box) return { left: 0, top: 0, width: 0, height: 0 }
          const x = startOf(group.sizes, at)
          return {
            left: box.left + x * box.width,
            top: box.top,
            width: (group.sizes[at] + group.sizes[at + 1]) * box.width,
            height: box.height
          }
        }
      })
    )
  }

  /** @param {import('../lib/shells.svelte.js').Group} group @param {number} at */
  function pairRatio(group, at) {
    const pair = group.sizes[at] + group.sizes[at + 1]
    return pair > 0 ? group.sizes[at] / pair : 0.5
  }

  /** @param {string} groupId @param {number} at @param {number} ratio */
  function onresize(groupId, at, ratio) {
    const width = groupEls[groupId]?.clientWidth ?? 0
    if (width <= 0) return
    resizePanes(groupId, at, ratio, Math.min(0.45, MIN_PANE_PX / width))
  }

  async function openNative() {
    nativeError = await openSystemTerminal()
  }
</script>

<div class="shell-panel">
  <div class="groups">
    {#each shells.groups as group (group.id)}
      <div class="group" class:hidden={group.id !== shells.active} bind:this={groupEls[group.id]}>
        {#each group.panes as id, at (id)}
          <div class="pane" class:split={group.panes.length > 1} style={paneStyle(group.sizes, at)}>
            <ShellView {id} visible={active && group.id === shells.active} focused={shells.focused === id} />
          </div>
        {/each}
        {#each group.panes.slice(0, -1) as id, at (id)}
          <div class="handle" style="left:calc({startOf(group.sizes, at + 1) * 100}% - 2px)">
            <Splitter
              orientation="vertical"
              ratio={pairRatio(group, at)}
              label="Ancho de las terminales"
              container={() => pairBox(group.id, at)}
              onchange={(r) => onresize(group.id, at, r)}
              onreset={() => resetPanes(group.id, at)}
            />
          </div>
        {/each}
      </div>
    {/each}

    {#if shells.groups.length === 0 && !shells.opening}
      <div class="empty">
        <span>No hay terminales abiertas.</span>
        <button class="text-button" onclick={() => newTerminal()}>Nueva terminal</button>
      </div>
    {/if}
  </div>

  <aside class="side" aria-label="Terminales">
    <div class="toolbar">
      <button
        class="icon-button"
        aria-label="Nueva terminal"
        title={full ? `Como mucho ${MAX_SESSIONS} terminales` : 'Nueva terminal'}
        disabled={shells.opening || full}
        onclick={() => newTerminal()}
      >
        <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12h14" /><path d="M12 5v14" /></svg>
      </button>
      <button
        class="icon-button"
        aria-label="Dividir la terminal"
        title={groupFull ? `Como mucho ${MAX_PANES} terminales lado a lado` : 'Dividir la terminal'}
        disabled={shells.opening || full || groupFull}
        onclick={() => splitTerminal()}
      >
        <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="3" width="18" height="18" rx="2" /><path d="M12 3v18" /></svg>
      </button>
      <button
        class="icon-button"
        aria-label="Terminal del sistema"
        title="Abrir la terminal del sistema en la carpeta del proyecto (sudo, comandos interactivos…)"
        onclick={openNative}
      >
        <svg viewBox="0 0 24 24" aria-hidden="true">
          <path d="M15 3h6v6" /><path d="M10 14 21 3" /><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" />
        </svg>
      </button>
    </div>

    <ul class="list">
      {#each shells.groups as group (group.id)}
        <li class="row" class:selected={group.id === shells.active}>
          <button class="row-main" title={label(group)} onclick={() => showGroup(group.id)}>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="m4 17 6-6-6-6" /><path d="M12 19h8" /></svg>
            <span class="name">{label(group)}</span>
            {#if group.panes.length > 1}<span class="count">{group.panes.length}</span>{/if}
          </button>
          <button class="row-close" aria-label="Cerrar {label(group)}" title="Cerrar" onclick={() => closeGroup(group.id)}>
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M18 6 6 18" /><path d="m6 6 12 12" /></svg>
          </button>
        </li>
      {/each}
    </ul>

    {#if shells.error || nativeError}
      <p class="error" role="alert">{shells.error || nativeError}</p>
    {/if}
  </aside>
</div>

<style>
  .shell-panel {
    display: flex;
    height: 100%;
    min-height: 0;
  }

  .groups {
    position: relative;
    flex: 1;
    min-width: 0;
    min-height: 0;
  }

  .group {
    position: absolute;
    inset: 0;
  }

  .group.hidden {
    display: none;
  }

  .pane {
    position: absolute;
    top: 0;
    bottom: 0;
    box-sizing: border-box;
  }

  /* Hairline between panes of one group (the divider sits on top of it). */
  .pane.split + .pane.split {
    border-left: 1px solid var(--border);
  }

  .handle {
    position: absolute;
    top: 0;
    bottom: 0;
    z-index: 2;
    display: flex;
  }

  .empty {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
    color: var(--text-muted);
    font: var(--text-sm) var(--font-ui);
  }

  .side {
    display: flex;
    flex-direction: column;
    width: 168px;
    flex-shrink: 0;
    min-height: 0;
    background: var(--surface-base);
    border-left: 1px solid var(--border);
  }

  .toolbar {
    display: flex;
    gap: 2px;
    padding: 4px;
  }

  .icon-button,
  .row-close {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    padding: 0;
    border: none;
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-secondary);
    cursor: pointer;
    transition: background-color var(--transition), color var(--transition), opacity var(--transition);
  }

  .icon-button:hover:not(:disabled),
  .row-close:hover {
    background: var(--surface-hover);
    color: var(--text-primary);
  }

  .icon-button:disabled {
    color: var(--text-disabled);
    cursor: default;
  }

  svg {
    width: var(--icon-size);
    height: var(--icon-size);
    fill: none;
    stroke: currentColor;
    stroke-width: var(--icon-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
    flex-shrink: 0;
  }

  .list {
    flex: 1;
    min-height: 0;
    margin: 0;
    padding: 0 4px 4px;
    overflow-y: auto;
    list-style: none;
  }

  .row {
    display: flex;
    align-items: center;
    border-radius: var(--radius-sm);
    transition: background-color var(--transition);
  }

  .row:hover {
    background: var(--surface-hover);
  }

  .row.selected {
    background: var(--surface-active);
  }

  .row-main {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: 1;
    min-width: 0;
    height: 24px;
    padding: 0 4px 0 6px;
    border: none;
    background: transparent;
    color: var(--text-secondary);
    font: var(--text-sm) var(--font-ui);
    text-align: left;
    cursor: pointer;
    transition: color var(--transition);
  }

  .row.selected .row-main,
  .row-main:hover {
    color: var(--text-primary);
  }

  .row-main svg {
    width: 14px;
    height: 14px;
  }

  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .count {
    padding: 0 5px;
    border-radius: 999px;
    background: var(--surface-active);
    color: var(--text-muted);
    font-size: var(--text-xs);
  }

  /* ✕ only where it is needed: hover, keyboard focus or the shown group. */
  .row-close {
    width: 22px;
    height: 22px;
    opacity: 0;
  }

  .row-close svg {
    width: 14px;
    height: 14px;
  }

  .row:hover .row-close,
  .row.selected .row-close,
  .row-close:focus-visible {
    opacity: 1;
  }

  .text-button {
    padding: 0.2rem 0.7rem;
    border: 1px solid var(--border-strong);
    border-radius: var(--radius-sm);
    background: transparent;
    color: var(--text-primary);
    font: var(--text-sm) var(--font-ui);
    cursor: pointer;
    transition: background-color var(--transition);
  }

  .text-button:hover {
    background: var(--surface-hover);
  }

  .error {
    margin: 0;
    padding: 6px 8px;
    border-top: 1px solid var(--border);
    color: var(--danger);
    font: var(--text-xs) var(--font-ui);
    overflow-wrap: anywhere;
  }
</style>
