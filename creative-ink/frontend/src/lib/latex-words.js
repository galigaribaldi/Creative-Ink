export function countLatexWords(text) {
  text = text.replace(/(^|[^\\])((?:\\\\)*)%[^\n]*/gm, '$1$2')
  text = text.replace(/\\begin\{(equation|align|gather|multline|eqnarray|math|displaymath)\*?\}[\s\S]*?\\end\{\1\*?\}/g, ' ')
  text = text.replace(/\$\$[\s\S]*?\$\$|\$[^$]*\$|\\\([\s\S]*?\\\)|\\\[[\s\S]*?\\\]/g, ' ')
  text = text.replace(/\\(?:label|[A-Za-z]*ref|[A-Za-z]*cite[A-Za-z]*|input|include|subfile|includegraphics|usepackage|documentclass|begin|end|bibliography[A-Za-z]*|addbibresource)\*?(?:\s*\[[^\]]*\])*\s*\{[^{}]*\}/gi, ' ')
  text = text.replace(/\\[A-Za-z]+\*?|\\[^A-Za-z]/g, ' ')
  return (text.match(/[\p{L}\p{N}]+(?:[-'][\p{L}\p{N}]+)*/gu) || []).length
}
