import { GetWordCount } from '../../wailsjs/go/main/App.js'

export const wordCount = $state({ root: '', words: 0, files: 0, truncated: false })
let pending = null
let queued = false
export function refreshWordCount() {
  if (pending) { queued = true; return pending }
  pending = (async () => {
    do {
      queued = false
      try { Object.assign(wordCount, await GetWordCount()) } catch { /* Keep the previous result. */ }
    } while (queued)
    pending = null
  })()
  return pending
}
