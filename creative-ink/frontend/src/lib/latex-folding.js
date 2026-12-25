// Replace comments with spaces so offsets remain those of the original text.
function uncomment(text) {
  return text.replace(/(^|[^\\])((?:\\\\)*)%[^\n]*/gm, (match, prefix, escapes) => prefix + escapes + ' '.repeat(match.length - prefix.length - escapes.length))
}

export function latexFoldRange(text, lineFrom, lineTo, clean = uncomment(text)) {
  const line = clean.slice(lineFrom, lineTo)
  const begin = /\\begin\{([^{}]+)\}/.exec(line)
  if (begin) {
    const tokens = /\\(begin|end)\{([^{}]+)\}/g
    tokens.lastIndex = lineFrom + begin.index + begin[0].length
    let depth = 1
    for (const token of clean.matchAll(tokens)) {
      if (token[2] !== begin[1]) continue
      depth += token[1] === 'begin' ? 1 : -1
      if (!depth) return token.index > lineTo ? { from: lineTo, to: token.index } : null
    }
    return null
  }
  const levels = ['part', 'chapter', 'section', 'subsection', 'subsubsection', 'paragraph', 'subparagraph']
  const section = /\\(part|chapter|section|subsection|subsubsection|paragraph|subparagraph)\*?(?=\s*(?:\[|\{))/.exec(line)
  if (!section) return null
  const tokens = /\\(part|chapter|section|subsection|subsubsection|paragraph|subparagraph)\*?(?=\s*(?:\[|\{))|\\end\{document\}/g
  tokens.lastIndex = lineTo
  for (const token of clean.matchAll(tokens)) {
    if (!token[1] || levels.indexOf(token[1]) <= levels.indexOf(section[1])) {
      const to = clean.lastIndexOf('\n', token.index) + 1
      return to > lineTo ? { from: lineTo, to: to - 1 } : null
    }
  }
  return text.length > lineTo ? { from: lineTo, to: text.length } : null
}

// CodeMirror asks for every visible line on each update: reject lines without a candidate cheaply and
// convert/uncomment the document once per version (Text is immutable, so it is a valid cache key).
const CANDIDATE = /\\(?:begin|part|chapter|section|subsection|subsubsection|paragraph|subparagraph)\b/
const cache = new WeakMap()
export function latexFoldService(state, lineFrom, lineTo) {
  if (!CANDIDATE.test(state.doc.sliceString(lineFrom, lineTo))) return null
  let entry = cache.get(state.doc)
  if (!entry) {
    const text = state.doc.toString()
    entry = { text, clean: uncomment(text) }
    cache.set(state.doc, entry)
  }
  return latexFoldRange(entry.text, lineFrom, lineTo, entry.clean)
}
