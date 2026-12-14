import type { Editor, JSONContent } from '@tiptap/react'
import { normalizeImportedDocument } from '@/components/organisms/rich-text-editor/markdown-normalize'

export const emptyDocument: JSONContent = { type: 'doc', content: [] }

export type MarkdownParseResult =
  | { status: 'ok'; document: JSONContent }
  | { status: 'images' }
  | { status: 'failed' }

export type EditorDocument = { json: JSONContent; text: string }

function isEmptyDocument(json: JSONContent): boolean {
  const content = Array.isArray(json.content) ? json.content : []
  return content.every(
    (block) =>
      block.type === 'paragraph' &&
      (!block.content || block.content.length === 0),
  )
}

function containsUnsupportedImage(value: unknown): boolean {
  if (Array.isArray(value)) return value.some(containsUnsupportedImage)
  if (!value || typeof value !== 'object') return false
  const token = value as Record<string, unknown>
  if (token.type === 'image') return true
  if (token.type === 'html') {
    const raw = typeof token.raw === 'string' ? token.raw : ''
    const text = typeof token.text === 'string' ? token.text : ''
    if (/<img[\s>/]/i.test(`${raw}${text}`)) return true
  }
  return Object.values(token).some(containsUnsupportedImage)
}

// Embedded images and HTML cannot be represented as editor blocks, so the
// import is rejected before the draft changes instead of dropping content.
export function parseMarkdownDocument(
  editor: Editor | null,
  markdown: string,
): MarkdownParseResult {
  const manager = editor?.markdown
  if (!manager) return { status: 'failed' }
  try {
    const lexer = new manager.instance.Lexer(manager.instance.defaults)
    if (containsUnsupportedImage(lexer.lex(markdown))) {
      return { status: 'images' }
    }
    return {
      status: 'ok',
      document: normalizeImportedDocument(manager.parse(markdown)),
    }
  } catch {
    return { status: 'failed' }
  }
}

// Imported blocks join the current draft separated by exactly one empty
// paragraph, and never emit an editor update: the caller persists the result.
export function appendDocumentToEditor(
  editor: Editor | null,
  next: JSONContent,
  onChanged?: (markdown: string) => void,
): EditorDocument {
  if (!editor) return { json: next, text: '' }
  const incoming = Array.isArray(next.content) ? next.content : []
  const current = editor.getJSON()
  const blocks = Array.isArray(current.content) ? current.content : []
  if (incoming.length === 0) {
    return { json: current, text: editor.getText() }
  }
  let combined: JSONContent[]
  if (isEmptyDocument(current)) {
    combined = incoming
  } else {
    const last = blocks[blocks.length - 1]
    const hasSeparator =
      last?.type === 'paragraph' && (last.content?.length ?? 0) === 0
    combined = hasSeparator
      ? [...blocks, ...incoming]
      : [...blocks, { type: 'paragraph' }, ...incoming]
  }
  editor.commands.setContent(
    { ...current, content: combined },
    { emitUpdate: false },
  )
  onChanged?.(editor.getMarkdown())
  return { json: editor.getJSON(), text: editor.getText() }
}
