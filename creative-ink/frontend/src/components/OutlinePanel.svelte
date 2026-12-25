<script>
  import { outline, outlineCursor } from '../lib/outline.svelte.js'
  import { panes } from '../lib/panes.svelte.js'
  import { openFile } from '../lib/actions.js'
  import { sync } from '../lib/synctex.svelte.js'
  import { workspace } from '../lib/workspace.svelte.js'

  let collapsed = $state({})
  let items = $derived(outline.items || [])
  let minimum = $derived(items.length ? Math.min(...items.map((item) => item.level)) : 0)
  let active = $derived.by(() => {
    if (outlineCursor.pane !== panes.focused || panes.files[panes.focused] !== outlineCursor.file) return -1
    let found = -1
    for (let i = 0; i < items.length; i++) {
      if (items[i].file === outlineCursor.file && items[i].line <= outlineCursor.line && (found < 0 || items[i].line >= items[found].line)) found = i
    }
    return found
  })
  function visible(index) {
    let level = items[index].level
    for (let i = index - 1; i >= 0; i--) {
      if (items[i].level < level) {
        if (collapsed[i]) return false
        level = items[i].level
      }
    }
    return true
  }
  /** Path relative to the open folder, for display only. */
  function relative(file) {
    const folder = workspace.currentFolderPath || ''
    const base = folder.replace(/[\\/]$/, '')
    if (base && (file.startsWith(base + '/') || file.startsWith(base + '\\'))) return file.slice(base.length + 1).replace(/\\/g, '/')
    return file
  }
  /** File name shown at the right of a row, only when it differs from the previous item's file. */
  function fileLabel(i) {
    const file = items[i].file
    if (file === outline.root && (i === 0 || items[i - 1].file === file)) return ''
    if (i > 0 && items[i - 1].file === file) return ''
    return file.split(/[\\/]/).pop()
  }
  function jump(item) {
    sync.reveal = { file: item.file, line: item.line, column: 0, length: 0, nonce: Date.now() }
    openFile(item.file)
  }
</script>

{#if !outline.root}
  <p class="empty">Abre un .tex para ver su esquema</p>
{:else}
  <div class="items">
    {#each items as item, i}
      {#if visible(i)}
        <div class="row" class:active={active === i} style:padding-left="{(item.level - minimum) * 14 + 8}px">
          {#if i + 1 < items.length && items[i + 1].level > item.level}
            <button class="toggle" aria-label={collapsed[i] ? 'Expandir sección' : 'Plegar sección'} onclick={() => collapsed[i] = !collapsed[i]}>{collapsed[i] ? '▸' : '▾'}</button>
          {:else}<span class="spacer"></span>{/if}
          <button class="entry" class:starred={item.starred} title="{relative(item.file)} · línea {item.line}" onclick={() => jump(item)}>
            <span class="title">{item.title || '(sin título)'}</span>
            {#if fileLabel(i)}<small>{fileLabel(i)}</small>{/if}
          </button>
        </div>
      {/if}
    {/each}
    {#each outline.missing || [] as file}<p class="warning" title={file}>No se encontró {file}</p>{/each}
  </div>
{/if}

<style>
  .empty, .warning { margin: 0; padding: .6rem .9rem; color: var(--text-muted); font-size: var(--text-sm); }
  .warning { color: var(--warning); }
  .row { display: flex; align-items: center; min-width: 0; transition: background-color var(--transition); }
  .row:hover { background: var(--surface-hover); }
  .row.active { background: var(--accent-soft); box-shadow: inset 2px 0 var(--accent); }
  button { border: 0; background: transparent; color: var(--text-secondary); font: inherit; cursor: pointer; transition: color var(--transition); }
  .entry:hover { color: var(--text-primary); }
  button:focus-visible { outline: 2px solid var(--accent); }
  .toggle, .spacer { flex: 0 0 20px; width: 20px; }
  .entry { display: flex; align-items: baseline; gap: .5rem; min-width: 0; flex: 1; padding: .25rem .6rem .25rem 0; text-align: left; font-size: var(--text-sm); }
  .title { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  small { flex: 0 1 auto; max-width: 45%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: var(--text-xs); font-family: var(--font-mono); color: var(--text-muted); }
  .starred { color: var(--text-muted); }
  .warning { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
