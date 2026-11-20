import type { JSONContent } from '@tiptap/react'

const softBreakPattern = /[ \t]*(?:\r\n|\r|\n)[ \t]*/g

// Markdown soft line breaks render as a single space. TipTap keeps the newline
// inside the text node, so it leaks into the plain text, search, and exports.
// Importing normalizes it to the space the source document represents.
export function normalizeImportedDocument(document: JSONContent): JSONContent {
  return trimEmptyParagraphs(normalizeSoftBreaks(document))
}

function normalizeSoftBreaks(node: JSONContent): JSONContent {
  if (node.type === 'codeBlock') return node
  if (node.type === 'text' && typeof node.text === 'string') {
    const text = node.text.replace(softBreakPattern, ' ')
    return text === node.text ? node : { ...node, text }
  }
  if (!Array.isArray(node.content)) return node
  return { ...node, content: node.content.map(normalizeSoftBreaks) }
}

// Blank lines at the edges of a file become empty paragraphs, and a leading one
// also hides the first block from the title extraction. Neither is content, so
// the import drops them while keeping interior separators.
function trimEmptyParagraphs(document: JSONContent): JSONContent {
  const content = Array.isArray(document.content) ? [...document.content] : []
  while (isEmptyParagraph(content[0])) content.shift()
  while (isEmptyParagraph(content[content.length - 1])) content.pop()
  return { ...document, content }
}

function isEmptyParagraph(node: JSONContent | undefined): boolean {
  return node?.type === 'paragraph' && (node.content?.length ?? 0) === 0
}
