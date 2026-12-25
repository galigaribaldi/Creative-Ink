import { GetOutline } from '../../wailsjs/go/main/App.js'

export const outline = $state({ root: '', items: [], missing: [], truncated: false })
export const outlineCursor = $state({ file: '', line: 0, pane: '' })
let pending = null
let queued = false

export function refreshOutline() {
  if (pending) { queued = true; return pending }
  pending = (async () => {
    do {
      queued = false
      try {
        const result = await GetOutline()
        Object.assign(outline, result)
      } catch { /* Keep the last successful outline. */ }
    } while (queued)
    pending = null
  })()
  return pending
}
