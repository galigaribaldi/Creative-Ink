<script>
  // Outline of the compile target (GetOutline), grouped by document: one
  // group per run of consecutive items from the same file, in reading order
  // (main.tex can show up again at the end, e.g. "Referencias"). With a single
  // file there are no group headers. Big outlines start with every group
  // collapsed except the one holding the cursor, so the panel is never flooded.
  import { outline, outlineCursor } from '../lib/outline.svelte.js'
  import { panes } from '../lib/panes.svelte.js'
  import { openFile } from '../lib/actions.js'
  import { sync } from '../lib/synctex.svelte.js'
  import { workspace } from '../lib/workspace.svelte.js'

  /** Above this many sections, groups start collapsed. */
  const COLLAPSE_ABOVE = 25

  let items = $derived(outline.items || [])
  let minimum = $derived(items.length ? Math.min(...items.map((item) => item.level)) : 0)

  /** @typedef {{ key: string, file: string, start: number, end: number }} Group */
  let groups = $derived.by(() => {
    /** @type {Group[]} */
    const out = []
    /** @type {Record<string, number>} */
    const seen = {}
    for (let i = 0; i < items.length; i++) {
      const file = items[i].file
      const last = out[out.length - 1]
      if (last && last.file === file) {
        last.end = i + 1
        continue
      }
      seen[file] = (seen[file] || 0) + 1
      out.push({ key: `${file}#${seen[file]}`, file, start: i, end: i + 1 })
    }
    return out
  })
  let grouped = $derived(new Set(items.map((item) => item.file)).size > 1)

  let active = $derived.by(() => {
    if (outlineCursor.pane !== panes.focused || panes.files[panes.focused] !== outlineCursor.file) return -1
    let found = -1
    for (let i = 0; i < items.length; i++) {
      if (items[i].file === outlineCursor.file && items[i].line <= outlineCursor.line && (found < 0 || items[i].line >= items[found].line)) found = i
    }
    return found
  })

  // The user's choices, by group key and by item index; reset with another root.
  /** @type {Record<string, boolean>} */
  let groupChoice = $state({})
  /** @type {Record<number, boolean>} */
  let sectionCollapsed = $state({})
  let lastRoot = ''
  $effect.pre(() => {
    if (outline.root !== lastRoot) {
      lastRoot = outline.root
      groupChoice = {}
      sectionCollapsed = {}
    }
  })

  /** @param {Group} g */
  function groupOpen(g) {
    if (g.key in groupChoice) return groupChoice[g.key]
    return items.length <= COLLAPSE_ABOVE || (active >= g.start && active < g.end)
  }
  /** @param {Group} g */
  function toggleGroup(g) {
    groupChoice[g.key] = !groupOpen(g)
  }
  function setAll(/** @type {boolean} */ open) {
    groupChoice = Object.fromEntries(groups.map((g) => [g.key, open]))
  }

  /** Hidden by a collapsed parent section inside the same group. @param {number} index @param {Group} g */
  function visible(index, g) {
    let level = items[index].level
    for (let i = index - 1; i >= g.start; i--) {
      if (items[i].level < level) {
        if (sectionCollapsed[i]) return false
        level = items[i].level
      }
    }
    return true
  }
  /** @param {number} i @param {Group} g */
  function hasChildren(i, g) {
    return i + 1 < g.end && items[i + 1].level > items[i].level
  }

  /** Path relative to the open folder, with '/', for display only. */
  function relative(/** @type {string} */ file) {
    const base = (workspace.currentFolderPath || '').replace(/[\\/]$/, '')
    if (base && (file.startsWith(base + '/') || file.startsWith(base + '\\'))) return file.slice(base.length + 1).replace(/\\/g, '/')
    return file
  }
  const baseName = (/** @type {string} */ file) => file.split(/[\\/]/).pop() || file
  function folderOf(/** @type {string} */ file) {
    const rel = relative(file)
    const cut = rel.lastIndexOf('/')
    return cut > 0 ? rel.slice(0, cut) : ''
  }

  function jump(/** @type {{ file: string, line: number }} */ item) {
    sync.reveal = { file: item.file, line: item.line, column: 0, length: 0, nonce: Date.now() }
    openFile(item.file)
  }
</script>

{#if !outline.root}
  <p class="empty">Abre un .tex para ver su esquema</p>
{:else if !items.length && !(outline.missing || []).length}
  <p class="empty">Este documento no tiene secciones</p>
{:else}
  {#if grouped}
    <div class="tools">
      <span>{groups.length} documentos · {items.length} secciones</span>
      <button class="tool" title="Expandir todo" aria-label="Expandir todo" onclick={() => setAll(true)}>
        <!-- Lucide chevrons-up-down (ISC) -->
        <svg viewBox="0 0 24 24"><path d="m7 15 5 5 5-5" /><path d="m7 9 5-5 5 5" /></svg>
      </button>
      <button class="tool" title="Contraer todo" aria-label="Contraer todo" onclick={() => setAll(false)}>
        <!-- Lucide chevrons-down-up (ISC) -->
        <svg viewBox="0 0 24 24"><path d="m7 20 5-5 5 5" /><path d="m7 4 5 5 5-5" /></svg>
      </button>
    </div>
  {/if}
  <div class="items">
    {#each groups as g (g.key)}
      {@const open = !grouped || groupOpen(g)}
      {#if grouped}
        <button
          class="group"
          class:holds-active={!open && active >= g.start && active < g.end}
          aria-expanded={open}
          title={relative(g.file)}
          onclick={() => toggleGroup(g)}
        >
          <span class="chevron" class:open>
            <svg viewBox="0 0 24 24"><path d="m9 18 6-6-6-6" /></svg>
          </span>
          <!-- Lucide file-text (ISC) -->
          <svg class="file-icon" viewBox="0 0 24 24"><path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7Z" /><path d="M14 2v4a2 2 0 0 0 2 2h4" /><path d="M10 13H8" /><path d="M16 17H8" /></svg>
          <span class="name">{baseName(g.file)}</span>
          {#if folderOf(g.file)}<span class="dir">{folderOf(g.file)}</span>{/if}
          <span class="count">{g.end - g.start}</span>
        </button>
      {/if}
      {#if open}
        {#each items.slice(g.start, g.end) as item, k (g.start + k)}
          {@const i = g.start + k}
          {#if visible(i, g)}
            <div
              class="row"
              class:active={active === i}
              style:padding-left="{(item.level - minimum) * 14 + (grouped ? 22 : 6)}px"
            >
              {#if hasChildren(i, g)}
                <button
                  class="toggle"
                  aria-label={sectionCollapsed[i] ? 'Expandir sección' : 'Plegar sección'}
                  onclick={() => (sectionCollapsed[i] = !sectionCollapsed[i])}
                >
                  <span class="chevron" class:open={!sectionCollapsed[i]}>
                    <svg viewBox="0 0 24 24"><path d="m9 18 6-6-6-6" /></svg>
                  </span>
                </button>
              {:else}<span class="spacer"></span>{/if}
              <button
                class="entry"
                class:starred={item.starred}
                title="{item.title || '(sin título)'} — {relative(item.file)}, línea {item.line}"
                onclick={() => jump(item)}
              >
                {item.title || '(sin título)'}
              </button>
            </div>
          {/if}
        {/each}
      {/if}
    {/each}
    {#if outline.truncated}<p class="empty">Esquema incompleto: el documento es demasiado grande</p>{/if}
    {#each outline.missing || [] as file}<p class="warning" title={file}>No se encontró {file}</p>{/each}
  </div>
{/if}

<style>
  .empty,
  .warning {
    margin: 0;
    padding: 0.6rem 0.9rem;
    color: var(--text-muted);
    font-size: var(--text-sm);
  }
  .warning {
    color: var(--warning);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .tools {
    display: flex;
    align-items: center;
    gap: 2px;
    padding: 0 0.4rem 0.3rem 0.9rem;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .tools span {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  button {
    border: 0;
    background: transparent;
    color: var(--text-secondary);
    font: inherit;
    cursor: pointer;
    transition: color var(--transition), background-color var(--transition);
  }
  button:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: -2px;
  }

  .tool {
    display: grid;
    place-items: center;
    width: 24px;
    height: 24px;
    padding: 0;
    border-radius: var(--radius-sm);
  }
  .tool:hover {
    color: var(--text-primary);
    background: var(--surface-hover);
  }

  svg {
    width: 14px;
    height: 14px;
    fill: none;
    stroke: currentColor;
    stroke-width: var(--icon-stroke);
    stroke-linecap: round;
    stroke-linejoin: round;
    flex-shrink: 0;
  }

  /* Document header: one per file run. */
  .group {
    display: flex;
    align-items: center;
    gap: 6px;
    width: 100%;
    height: 26px;
    margin-top: 2px;
    padding: 0 0.6rem 0 4px;
    text-align: left;
    font-size: var(--text-sm);
    color: var(--text-primary);
  }
  .group:hover {
    background: var(--surface-hover);
  }
  /* Collapsed group that holds the cursor's section: a quiet hint, not the accent. */
  .group.holds-active .name {
    text-decoration: underline;
    text-decoration-color: var(--text-muted);
    text-underline-offset: 3px;
  }
  .file-icon {
    color: var(--text-muted);
  }
  .name {
    flex: 0 1 auto;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-weight: 500;
  }
  .dir {
    flex: 1 1 0;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: var(--text-xs);
    color: var(--text-muted);
  }
  .count {
    margin-left: auto;
    min-width: 18px;
    padding: 0 5px;
    border-radius: 8px;
    background: var(--surface-active);
    font-size: var(--text-xs);
    text-align: center;
    color: var(--text-muted);
  }

  .chevron {
    display: grid;
    place-items: center;
    width: 16px;
    height: 16px;
    color: var(--text-muted);
    transition: transform var(--transition);
  }
  .chevron.open {
    transform: rotate(90deg);
  }

  /* Sections. */
  .row {
    display: flex;
    align-items: center;
    min-width: 0;
    height: 24px;
    transition: background-color var(--transition);
  }
  .row:hover {
    background: var(--surface-hover);
  }
  .row.active {
    background: var(--accent-soft);
    box-shadow: inset 2px 0 var(--accent);
  }
  .row.active .entry {
    color: var(--text-primary);
  }
  .toggle,
  .spacer {
    display: grid;
    place-items: center;
    flex: 0 0 18px;
    width: 18px;
    height: 18px;
    padding: 0;
  }
  .entry {
    flex: 1;
    min-width: 0;
    height: 100%;
    padding: 0 0.6rem 0 2px;
    text-align: left;
    font-size: var(--text-sm);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .entry:hover {
    color: var(--text-primary);
  }
  .starred {
    color: var(--text-muted);
  }
</style>
