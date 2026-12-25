import { Decoration, ViewPlugin } from '@codemirror/view'
import { maskComments } from './latex-lint.js'

const disabled = Decoration.mark({ attributes: { spellcheck: 'false' } })
function decorations(view) {
  const ranges = []
  for (const { from, to } of view.visibleRanges) {
    const text = maskComments(view.state.sliceDoc(from, to))
    const pattern = /\$\$[\s\S]*?\$\$|\$[^$\n]*\$|\\\([^\n]*?\\\)|\\\[[\s\S]*?\\\]|\\(?:label|[A-Za-z]*ref|[A-Za-z]*cite[A-Za-z]*|input|include|includegraphics|usepackage|begin|end)\*?(?:\s*\[[^\]]*\])*\s*\{[^{}]*\}|\\[A-Za-z]+\*?/gi
    for (const match of text.matchAll(pattern)) ranges.push(disabled.range(from + match.index, from + match.index + match[0].length))
  }
  return Decoration.set(ranges, true)
}
// WebKitGTK may not support spellchecking; context-menu suggestions depend on the WebView.
export const texSpellcheck = ViewPlugin.fromClass(class {
  constructor(view) { this.decorations = decorations(view) }
  update(update) { if (update.docChanged || update.viewportChanged) this.decorations = decorations(update.view) }
}, { decorations: (plugin) => plugin.decorations })
