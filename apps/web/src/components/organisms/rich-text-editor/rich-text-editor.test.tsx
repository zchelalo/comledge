import type { JSONContent } from '@tiptap/react'
import { act, createRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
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
const jsCode = {
  type: 'doc',
  content: [
    {
      type: 'codeBlock',
      attrs: { language: 'js' },
      content: [{ type: 'text', text: 'const variable = 10;' }],
    },
  ],
}
const plainCode = {
  type: 'doc',
  content: [
    {
      type: 'codeBlock',
      attrs: { language: null },
      content: [{ type: 'text', text: 'const variable = 10;' }],
    },
  ],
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

  async function click(element: Element) {
    await act(async () => {
      element.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })
  }

  function optionByLabel(label: string) {
    return Array.from(document.querySelectorAll('[role="option"]')).find(
      (option) => option.textContent?.includes(label),
    )
  }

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
      applied = ref.current?.appendDocument({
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

  it('appends blocks with one separator after existing content', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} content={loaded} label='content' />)
    })
    let applied: { json: JSONContent; text: string } | undefined
    await act(async () => {
      applied = ref.current?.appendDocument({
        type: 'doc',
        content: [
          {
            type: 'paragraph',
            content: [{ type: 'text', text: 'Appended text' }],
          },
        ],
      })
    })
    const blocks = applied?.json.content ?? []
    expect(blocks).toHaveLength(3)
    expect(blocks[0]).toMatchObject({ type: 'paragraph' })
    expect(blocks[1]).toMatchObject({ type: 'paragraph' })
    expect(blocks[1]?.content ?? []).toHaveLength(0)
    expect(blocks[2]).toMatchObject({ type: 'paragraph' })
    expect(applied?.text).toContain('test')
    expect(applied?.text).toContain('Appended text')
  })

  it('keeps the fenced code language when parsing', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const parsed = ref.current?.parseMarkdown('```js\nconst x = 1\n```')
    expect(parsed).toMatchObject({ status: 'ok' })
    if (parsed?.status !== 'ok') throw new Error('expected a parsed document')
    expect(parsed.document.content?.[0]).toMatchObject({
      type: 'codeBlock',
      attrs: { language: 'js' },
    })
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

  it('highlights code and keeps the language selector inside the block', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={jsCode} label='content' />)
    })
    const code = container.querySelector('.tiptap pre code')
    expect(code?.textContent).toContain('const variable = 10;')
    expect(code?.querySelector('.hljs-keyword')?.textContent).toBe('const')
    const trigger = container.querySelector(
      '[aria-label="Lenguaje del código"]',
    )
    expect(trigger).not.toBeNull()
    expect(container.querySelector('.tiptap')?.contains(trigger)).toBe(true)
  })

  it('updates the language of the edited block', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={jsCode} label='content' />)
    })
    await click(
      container.querySelector('[aria-label="Lenguaje del código"]') as Element,
    )
    await click(optionByLabel('ts') as Element)
    expect(container.querySelector('.tiptap pre code')?.className).toContain(
      'language-ts',
    )
  })

  it('highlights without the selector when not editable', async () => {
    await act(async () => {
      root.render(
        <RichTextEditor content={jsCode} label='content' editable={false} />,
      )
    })
    expect(
      container.querySelector('[aria-label="Lenguaje del código"]'),
    ).toBeNull()
    expect(container.querySelector('.hljs-keyword')?.textContent).toBe('const')
  })

  it('exports the code fence with its language', async () => {
    const onMarkdownChange = vi.fn()
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(
        <RichTextEditor
          ref={ref}
          label='content'
          onMarkdownChange={onMarkdownChange}
        />,
      )
    })
    await act(async () => {
      ref.current?.appendDocument(jsCode)
    })
    expect(onMarkdownChange).toHaveBeenLastCalledWith(
      expect.stringContaining('```js'),
    )
  })

  it('does not auto-detect a language for unlabeled code', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={plainCode} label='content' />)
    })
    const code = container.querySelector('.tiptap pre code')
    expect(code?.textContent).toContain('const variable = 10;')
    expect(code?.querySelectorAll('[class*="hljs-"]')).toHaveLength(0)
    expect(
      container.querySelector('[aria-label="Lenguaje del código"]')
        ?.textContent,
    ).toContain('Texto sin formato')
  })
})
