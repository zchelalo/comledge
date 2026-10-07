import type { JSONContent } from '@tiptap/react'
import { act, createRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import '@/i18n'
import {
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'

const empty = { type: 'doc', content: [] }
const loaded = {
  type: 'doc',
  content: [{ type: 'paragraph', content: [{ type: 'text', text: 'test' }] }],
}

describe('RichTextEditor hydration', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  it('renders content that arrives after the first render', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={empty} label='content' />)
    })
    await act(async () => {
      root.render(<RichTextEditor content={loaded} label='content' />)
    })
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('test')
  })

  it('parses markdown and replaces the document through the handle', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const parsed = ref.current?.parseMarkdown('# Imported\n\nBody text')
    expect(parsed?.status).toBe('ok')
    if (parsed?.status !== 'ok') throw new Error('expected a parsed document')
    expect(parsed.document.content?.[0]).toMatchObject({
      type: 'heading',
      attrs: { level: 1 },
    })

    let applied: { json: JSONContent; text: string } | undefined
    await act(async () => {
      applied = ref.current?.setDocument({
        type: 'doc',
        content: [
          { type: 'paragraph', content: [{ type: 'text', text: 'Body text' }] },
        ],
      })
    })
    expect(applied?.text).toContain('Body text')
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('Body text')
    expect(tiptap?.textContent).not.toContain('Imported')
  })

  it('reports images, including reference syntax, without confusing code', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const parse = (markdown: string) => ref.current?.parseMarkdown(markdown)

    expect(parse('Text\n\n![alt](image.png)')).toEqual({ status: 'images' })
    expect(parse('Text\n\n![diagram][ref]\n\n[ref]: ./a.png')).toEqual({
      status: 'images',
    })
    expect(parse('![diagrama]\n\n[diagrama]: ./arquitectura.png')).toEqual({
      status: 'images',
    })
    expect(parse('<img src="a.png" />')).toEqual({ status: 'images' })
    expect(parse('```\n![alt](image.png)\n```')).toMatchObject({
      status: 'ok',
    })
    expect(parse('`![alt](image.png)`')).toMatchObject({ status: 'ok' })
  })
})
