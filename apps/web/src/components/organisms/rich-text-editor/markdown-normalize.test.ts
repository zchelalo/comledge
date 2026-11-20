import { describe, expect, it } from 'vitest'
import { normalizeImportedDocument } from '@/components/organisms/rich-text-editor/markdown-normalize'

function paragraph(text: string) {
  return { type: 'paragraph', content: [{ type: 'text', text }] }
}

function emptyParagraph() {
  return { type: 'paragraph', content: [] }
}

describe('normalizeImportedDocument', () => {
  it('collapses soft line breaks into a single space', () => {
    const document = normalizeImportedDocument({
      type: 'doc',
      content: [paragraph('line one\nline two\r\nline three')],
    })
    expect(document.content?.[0]?.content?.[0]?.text).toBe(
      'line one line two line three',
    )
  })

  it('keeps hard breaks and their surrounding text', () => {
    const document = normalizeImportedDocument({
      type: 'doc',
      content: [
        {
          type: 'paragraph',
          content: [
            { type: 'text', text: 'before' },
            { type: 'hardBreak' },
            { type: 'text', text: 'after' },
          ],
        },
      ],
    })
    expect(document.content?.[0]?.content).toEqual([
      { type: 'text', text: 'before' },
      { type: 'hardBreak' },
      { type: 'text', text: 'after' },
    ])
  })

  it('keeps line breaks inside code blocks', () => {
    const document = normalizeImportedDocument({
      type: 'doc',
      content: [
        {
          type: 'codeBlock',
          attrs: { language: 'sh' },
          content: [{ type: 'text', text: 'line one\nline two' }],
        },
      ],
    })
    expect(document.content?.[0]?.content?.[0]?.text).toBe('line one\nline two')
  })

  it('drops empty paragraphs at the edges and keeps interior separators', () => {
    const document = normalizeImportedDocument({
      type: 'doc',
      content: [
        emptyParagraph(),
        paragraph('first'),
        emptyParagraph(),
        paragraph('second'),
        emptyParagraph(),
        emptyParagraph(),
      ],
    })
    expect(document.content?.map((node) => node.type)).toEqual([
      'paragraph',
      'paragraph',
      'paragraph',
    ])
    expect(document.content?.[1]).toEqual(emptyParagraph())
  })

  it('handles a document without content', () => {
    expect(normalizeImportedDocument({ type: 'doc' })).toEqual({
      type: 'doc',
      content: [],
    })
  })
})
