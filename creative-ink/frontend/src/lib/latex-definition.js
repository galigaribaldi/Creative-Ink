/** Find the referenced argument at a zero-based cursor column. */
export function definitionAt(lineText, column) {
  const comment = /(^|[^\\])(?:\\\\)*%/.exec(lineText)
  const end = comment ? comment.index + comment[0].length - 1 : lineText.length
  if (column > end) return null
  const pattern = /\\([A-Za-z]+)\*?(?:\[[^\]]*\])*\{([^{}]*)\}/g
  for (const match of lineText.slice(0, end).matchAll(pattern)) {
    const start = match.index + match[0].lastIndexOf('{') + 1
    const finish = start + match[2].length
    if (column < start || column > finish) continue
    const command = match[1]
    const kind = /^(?:[A-Za-z]*ref)$/.test(command) ? 'label' : /cite/i.test(command) ? 'cite' : /^(?:input|include|subfile|includegraphics|bibliography|addbibresource)$/.test(command) ? 'file' : null
    if (!kind) return null
    const before = match[2].slice(0, column - start)
    const index = before.split(',').length - 1
    const name = match[2].split(',')[index]?.trim()
    return name ? { kind, name } : null
  }
  return null
}

/** Resolve a TeX argument against ordered base directories and the file tree. */
export function resolveFile(name, kind, baseDirs, tree) {
  const files = []
  const visit = (node) => { if (!node) return; if (node.isDir) (node.children || []).forEach(visit); else files.push(node.path) }
  visit(tree)
  const normalize = (path) => {
    const parts = []
    for (const part of path.replace(/\\/g, '/').split('/')) {
      if (part === '..') parts.pop()
      else if (part && part !== '.') parts.push(part)
    }
    return parts.join('/')
  }
  const extensions = kind === 'cite' ? ['', '.bib'] : ['', '.tex', '.bib', '.pdf', '.png', '.jpg', '.jpeg', '.eps', '.svg', '.gif']
  for (const base of baseDirs) for (const ext of extensions) {
    const candidate = normalize(`${base}/${name}${ext}`)
    const found = files.find((path) => normalize(path) === candidate)
    if (found) return found
  }
  return null
}
