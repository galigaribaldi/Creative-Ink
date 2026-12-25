import { GetCompletionIndex } from '../../wailsjs/go/main/App.js'

let index = { labels: [], citations: [], commands: [], environments: [], truncated: true }
let pending = null
let queued = false
export function getCompletionIndex() { return index }
export function refreshCompletionIndex() {
  if (pending) { queued = true; return pending }
  pending = (async () => {
    do {
      queued = false
      try { index = await GetCompletionIndex() } catch { index = { labels: [], citations: [], commands: [], environments: [], truncated: true } }
    } while (queued)
    pending = null // in the same turn as the last `queued` check: no request is lost
  })()
  return pending
}
