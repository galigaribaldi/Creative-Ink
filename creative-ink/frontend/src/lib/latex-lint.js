import { StateEffect, StateField } from '@codemirror/state'
import { linter, forceLinting } from '@codemirror/lint'

const setCompile = StateEffect.define()
export const compileDiagnostics = StateField.define({
  create: () => [],
  update(value, transaction) {
    value = value.map((item) => ({ ...item, from: transaction.changes.mapPos(item.from), to: transaction.changes.mapPos(item.to, 1) }))
    for (const effect of transaction.effects) if (effect.is(setCompile)) value = effect.value
    return value
  }
})

export function applyCompileDiagnostics(view, file, diagnostics) {
  const marks = diagnostics.filter((item) => item.file === file && item.line > 0 && item.line <= view.state.doc.lines)
    .map((item) => {
      const line = view.state.doc.line(item.line)
      return { from: line.from, to: line.to, severity: item.severity === 'error' ? 'error' : 'warning', message: item.message }
    })
  view.dispatch({ effects: setCompile.of(marks) })
  forceLinting(view)
}

// Preserve character offsets while masking unescaped comments.
export function maskComments(text) {
  return text.replace(/(^|[^\\])((?:\\\\)*)%[^\n]*/gm, (match, prefix, escapes) => prefix + escapes + ' '.repeat(match.length - prefix.length - escapes.length))
}

// `text` starts at document offset `base` (a slice of a large document);
// `from`/`to` are document offsets.
export function missingReferences(text, index, from = 0, to = text.length, base = 0) {
  if (!index || index.truncated || !Array.isArray(index.labels) || !Array.isArray(index.citations)) return []
  const clean = maskComments(text)
  const labels = new Set(index.labels.map((item) => item.name))
  for (const match of clean.matchAll(/\\label\s*\{([^{}]+)\}/g)) labels.add(match[1].trim())
  const citations = new Set(index.citations.map((item) => item.key))
  const result = []
  for (const match of clean.matchAll(/\\([A-Za-z]+)\*?(?:\s*\[[^\]]*\])*\s*\{([^{}]*)\}/g)) {
    const kind = /ref$/i.test(match[1]) ? 'label' : /cite/i.test(match[1]) ? 'cite' : ''
    if (!kind) continue
    const start = base + match.index + match[0].lastIndexOf('{') + 1
    let offset = 0
    for (const part of match[2].split(',')) {
      const key = part.trim(), pos = start + offset + part.length - part.trimStart().length
      if (key && pos < to && pos + key.length > from && !(kind === 'label' ? labels : citations).has(key)) {
        result.push({ from: pos, to: pos + key.length, severity: 'warning', message: kind === 'label' ? `No hay ninguna \\label{${key}} en el proyecto` : `No hay ninguna entrada ${key} en los .bib` })
      }
      offset += part.length + 1
    }
  }
  return result
}

export const referenceLinter = (getCompletionIndex) => linter((view) => {
  const doc = view.state.doc
  const from = doc.length < 200 * 1024 ? 0 : Math.max(0, view.viewport.from - 2000)
  const to = doc.length < 200 * 1024 ? doc.length : Math.min(doc.length, view.viewport.to + 2000)
  // Large documents: only the visible slice (plus a margin) is scanned, so the
  // unsaved \label{} of this file outside it come from the index alone.
  const text = doc.sliceString(from, to)
  return [...view.state.field(compileDiagnostics), ...missingReferences(text, getCompletionIndex(), from, to, from)]
}, { delay: 1000 })
