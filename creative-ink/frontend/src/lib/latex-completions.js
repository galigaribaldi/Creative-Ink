import { snippetCompletion } from '@codemirror/autocomplete'

const commands = 'section subsection subsubsection chapter paragraph subparagraph part textbf textit emph underline texttt textsf textrm textsc textnormal label ref eqref pageref autoref cref Cref nameref cite citep citet parencite textcite autocite footcite nocite input include includegraphics includeonly bibliography addbibresource subfile href url footnote caption documentclass usepackage title author date maketitle tableofcontents listoffigures listoftables appendix item begin end newcommand renewcommand providecommand newenvironment renewenvironment operatorname mathbf mathit mathrm mathcal mathbb mathfrak mathsf mathtt vec hat bar overline underline dot ddot tilde widehat widetilde overbrace underbrace left right big Big bigg Bigg frac dfrac tfrac sqrt binom sum prod int iint iiint oint lim limsup liminf sup inf max min log ln exp sin cos tan cot sec csc arcsin arccos arctan sinh cosh tanh det dim gcd hom ker arg deg Pr mod pmod bmod text mbox hbox vbox hspace vspace hfill vfill newpage clearpage cleardoublepage pagebreak linebreak noindent indent centering raggedright raggedleft fontsize selectfont large Large LARGE huge Huge small footnotesize scriptsize tiny normalsize normalfont color textcolor colorbox fbox framebox rule parbox minipage raisebox phantom vphantom hphantom phantomsection hyperref citeauthor citeyear printbibliography bibliographystyle bibitem addcontentsline setcounter stepcounter value arabic roman Roman alph Alph today thanks abstract keywords includeonlygraphics graphicsgraphicspath graphicspath linewidth textwidth textheight columnwidth columnsep baselineskip quad qquad enspace thinspace negthinspace'.split(' ')
const symbols = ['alpha', 'beta', 'gamma', 'delta', 'epsilon', 'theta', 'lambda', 'mu', 'pi', 'sigma', 'phi', 'omega', 'Gamma', 'Delta', 'Theta', 'Lambda', 'Pi', 'Sigma', 'Phi', 'Omega', 'infty', 'sum', 'prod', 'int', 'times', 'cdot', 'leq', 'geq', 'neq']
const noArgs = new Set('maketitle tableofcontents listoffigures listoftables appendix item centering raggedright raggedleft noindent indent newpage clearpage cleardoublepage pagebreak linebreak hfill vfill today quad qquad enspace thinspace negthinspace large Large LARGE huge Huge small footnotesize scriptsize tiny normalsize normalfont selectfont phantomsection printbibliography linewidth textwidth textheight columnwidth columnsep baselineskip left right big Big bigg Bigg sum prod int iint iiint oint lim limsup liminf sup inf max min log ln exp sin cos tan cot sec csc arcsin arccos arctan sinh cosh tanh det dim gcd hom ker arg deg Pr bmod'.split(' '))
const twoArgs = new Set('frac dfrac tfrac binom href textcolor colorbox setcounter addtocounter parbox fontsize newcommand renewcommand newenvironment'.split(' '))
const excluded = new Set('includeonlygraphics graphicsgraphicspath keywords abstract minipage'.split(' '))
function commandDetail(name) {
  if (/^(part|chapter|section|subsection|subsubsection|paragraph|subparagraph)$/.test(name)) return 'sección'
  if (/ref$|^label$/.test(name)) return 'referencia'
  if (/cite|bibliograph|bibitem/.test(name)) return 'cita y bibliografía'
  if (/^(input|include|includegraphics|includeonly|subfile|addbibresource|graphicspath)$/.test(name)) return 'archivo'
  if (/space|skip|fill|indent|quad/.test(name)) return 'espaciado'
  if (/^(large|Large|LARGE|huge|Huge|small|footnotesize|scriptsize|tiny|normalsize|fontsize)$/.test(name)) return 'tamaño'
  if (/^(text|emph|underline|color|font)/.test(name)) return 'formato'
  return 'matemáticas y estructura'
}
const options = [
  ...[...new Set([...commands, ...twoArgs])].filter((name) => !excluded.has(name)).map((name) => {
    const label = `\\${name}`
    const detail = commandDetail(name)
    const count = noArgs.has(name) ? 0 : name === 'addcontentsline' ? 3 : twoArgs.has(name) ? 2 : 1
    const fields = Array.from({ length: count }, (_, i) => `{\${argument${i + 1}}}`).join('')
    return count ? snippetCompletion(label + fields, { label, detail }) : { label, detail }
  }),
  ...symbols.map((name) => ({ label: `\\${name}`, detail: 'símbolo' })),
]
const environments = 'document abstract equation equation* align align* aligned gather gather* multline multline* split cases matrix pmatrix bmatrix vmatrix array table table* tabular tabularx figure figure* minipage itemize enumerate description quote quotation verse center flushleft flushright verbatim lstlisting theorem lemma proof definition corollary example remark tikzpicture frame block columns column'.split(' ')

export function environmentCompletion(context, index = {}) {
  const line = context.state.doc.lineAt(context.pos)
  const before = line.text.slice(0, context.pos - line.from)
  if (/(^|[^\\])(?:\\\\)*%/.test(before)) return null
  const match = /\\(begin|end)\{([\w*]*)$/.exec(before)
  if (!match) return null
  return { from: context.pos - match[2].length, options: [...new Set([...environments, ...(index.environments || [])])].map((name) => ({
    label: name, detail: 'entorno',
    apply: match[1] === 'end' ? name : (view, completion, from, to) => {
      const next = view.state.doc.sliceString(to, Math.min(view.state.doc.length, to + 200))
      const hasClose = new RegExp('^\\}?\\s*\\n\\s*\\\\end\\{' + name.replace('*', '\\*') + '\\}').test(next)
      const end = to + (next.startsWith('}') ? 1 : 0)
      const insertion = name + '}' + (hasClose ? '' : '\n\t\n\\end{' + name + '}')
      view.dispatch({ changes: { from, to: end, insert: insertion }, selection: { anchor: from + name.length + 1 + (hasClose ? 0 : 2) } })
    }
  })) }
}

/** Completes a command on the current line outside a TeX comment. */
export function latexCompletion(context, index = {}) {
  const line = context.state.doc.lineAt(context.pos)
  const before = line.text.slice(0, context.pos - line.from)
  if (/(^|[^\\])(?:\\\\)*%/.test(before)) return null
  const match = /\\[a-zA-Z]*$/.exec(before)
  if (!match) return null
  const unique = new Map(options.map((option) => [option.label, option]))
  for (const command of index.commands || []) {
    const name = command.name.replace(/^\\/, '')
    const label = `\\${name}`
    if (!name || unique.has(label)) continue
    const fields = Array.from({ length: Math.max(0, Math.min(9, Number(command.args) || 0)) }, (_, i) => `{\${argument${i + 1}}}`).join('')
    unique.set(label, fields ? snippetCompletion(label + fields, { label, detail: 'comando del proyecto' }) : { label, detail: 'comando del proyecto' })
  }
  return { from: context.pos - match[0].length, options: [...unique.values()], validFor: /^\\[a-zA-Z]*$/ }
}

export function projectCompletion(context, index = {}, tree = null, path = '', target = '') {
  const line = context.state.doc.lineAt(context.pos)
  const before = line.text.slice(0, context.pos - line.from)
  if (/(^|[^\\])(?:\\\\)*%/.test(before)) return null
  const m = /\\(ref|eqref|pageref|autoref|cref|Cref|nameref|cite|citep|citet|parencite|textcite|autocite|footcite|nocite|input|include|includegraphics|includeonly|bibliography|addbibresource|subfile)(?:\[[^\]]*\])*\{([^{}]*)$/.exec(before)
  if (!m) return null
  const [, command, argument] = m
  const prefix = argument.split(',').pop().trimStart()
  const from = context.pos - prefix.length
  if (/ref$/.test(command)) {
    const labels = [...(index.labels || [])]
    const text = context.state.doc.sliceString(0, Math.min(context.state.doc.length, 500000))
    text.split('\n').forEach((line, i) => {
      const uncommented = line.replace(/(^|[^\\])(?:\\\\)*%.*/, (match) => match.slice(0, match.indexOf('%')))
      for (const found of uncommented.matchAll(/\\label\{([^{}]+)\}/g)) labels.push({ name: found[1], file: path, line: i + 1 })
    })
    const seen = new Set()
    return { from, options: labels.filter((x) => !seen.has(x.name) && seen.add(x.name)).map((x) => ({ label: x.name, detail: `${x.file}:${x.line}` })) }
  }
  if (/cite/.test(command)) return { from, options: (index.citations || []).map((x) => ({ label: x.key, detail: x.type, info: x.title })) }
  const files = []
  function visit(node) { if (!node) return; if (node.isDir) (node.children || []).forEach(visit); else files.push(node.path) }
  visit(tree)
  const normalize = (p) => p.replace(/\\/g, '/').split('/').filter(Boolean)
  const base = normalize(target || path); base.pop()
  const relative = (p) => { const parts = normalize(p); let i = 0; while (i < base.length && i < parts.length && base[i] === parts[i]) i++; return [...Array(base.length - i).fill('..'), ...parts.slice(i)].join('/') }
  return { from, options: files.filter((p) => command !== 'includegraphics' || /\.(png|jpe?g|gif|svg|pdf|eps)$/i.test(p)).map((p) => ({ label: /^(input|include)$/.test(command) ? relative(p).replace(/\.tex$/i, '') : relative(p), detail: 'archivo' })) }
}
