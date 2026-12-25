<script>
  import { compilation } from '../lib/compilation.svelte.js'
  import { workspace } from '../lib/workspace.svelte.js'
  import { openFile } from '../lib/actions.js'
  import { sync } from '../lib/synctex.svelte.js'

  let { logs, failed } = $props()
  let warnings = $derived(compilation.diagnostics.filter((item) => item.severity === 'warning').length)
  let diagnostics = $derived([...compilation.diagnostics].sort((a, b) => (a.severity === 'error' ? 0 : 1) - (b.severity === 'error' ? 0 : 1)))

  function location(item) {
    const folder = workspace.currentFolderPath.replace(/[\\/]$/, '')
    const relative = folder && item.file.startsWith(folder + (folder.includes('\\') ? '\\' : '/')) ? item.file.slice(folder.length + 1) : item.file
    return `${relative || 'Archivo desconocido'}${item.line ? `:${item.line}` : ''}`
  }

  function reveal(item) {
    sync.reveal = { file: item.file, line: item.line || 1, column: 0, length: 0, nonce: Date.now() }
    void openFile(item.file)
  }
</script>

<div class="content">
  {#if !failed}
    <p class="summary">✓ {warnings ? `Compilado · ${warnings} avisos` : 'Sin errores de compilación.'}</p>
  {/if}
  {#each diagnostics as item}
    <div class:warning={item.severity === 'warning'} class:error={item.severity === 'error'} class="diagnostic">
      <span aria-hidden="true">{item.severity === 'error' ? '✕' : '⚠'}</span>
      {#if item.file}
        <button onclick={() => reveal(item)}>{location(item)}</button>
      {:else}
        <span>{location(item)}</span>
      {/if}
      <span>{item.message}</span>
    </div>
  {/each}
  {#if logs}
    <details open={failed && !diagnostics.length}>
      <summary>Registro completo</summary>
      <pre class="log">{logs}</pre>
    </details>
  {/if}
</div>

<style>
  .content { height: 100%; overflow: auto; font-size: var(--text-sm); }
  .summary { margin: 0; padding: 0.5rem 0.75rem; color: var(--text-muted); }
  .diagnostic { display: flex; gap: 0.5rem; padding: 0.25rem 0.75rem; color: var(--text-primary); }
  .diagnostic.warning > span:first-child { color: var(--warning); }
  .diagnostic.error > span:first-child { color: var(--danger); }
  button { padding: 0; border: 0; background: none; color: var(--text-secondary); font: inherit; cursor: pointer; text-align: left; }
  button:hover { text-decoration: underline; }
  details { padding: 0.5rem 0.75rem; color: var(--text-muted); }
  summary { cursor: pointer; }
  .log { margin: 0; font-family: var(--font-mono); color: var(--text-primary); white-space: pre-wrap; word-break: break-word; }
</style>
