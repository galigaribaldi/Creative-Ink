// Preserve offsets while ignoring TeX comments, as in latex-folding.js.
export function environmentAt(text, position) {
  const clean = text.replace(/(^|[^\\])((?:\\\\)*)%[^\n]*/gm, (match, prefix, escapes) => prefix + escapes + ' '.repeat(match.length - prefix.length - escapes.length))
  const tokens = [...clean.matchAll(/\\(begin|end)\{([^{}]+)\}/g)].map((match) => ({
    kind: match[1], name: match[2], start: match.index, end: match.index + match[0].length,
    from: match.index + match[0].indexOf('{') + 1, to: match.index + match[0].length - 1
  }))
  const index = tokens.findIndex((token) => position >= token.start && position <= token.end)
  if (index < 0) return null
  const current = tokens[index]
  const step = current.kind === 'begin' ? 1 : -1
  let depth = 1
  for (let i = index + step; i >= 0 && i < tokens.length; i += step) {
    const token = tokens[i]
    if (token.name !== current.name) continue
    depth += token.kind === current.kind ? 1 : -1
    if (!depth) return { current, pair: token }
  }
  return { current, pair: null }
}
