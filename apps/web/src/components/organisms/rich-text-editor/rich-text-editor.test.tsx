import type { JSONContent } from '@tiptap/react'
import { act, createRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import {
  afterEach,
  beforeAll,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from 'vitest'
import '@/i18n'
import {
  RichTextEditor,
  type RichTextEditorHandle,
} from '@/components/organisms/rich-text-editor'

// jsdom has no layout engine, so ProseMirror's scroll-to-selection throws when a
// command focuses the editor. These rect APIs are all it needs to stay quiet.
beforeAll(() => {
  const emptyRect = () =>
    ({
      bottom: 0,
      height: 0,
      left: 0,
      right: 0,
      toJSON: () => ({}),
      top: 0,
      width: 0,
      x: 0,
      y: 0,
    }) as DOMRect
  const emptyRects = () => [] as unknown as DOMRectList
  if (!Element.prototype.getClientRects) {
    Element.prototype.getClientRects = emptyRects
  }
  if (!Element.prototype.getBoundingClientRect) {
    Element.prototype.getBoundingClientRect = emptyRect
  }
  if (!Range.prototype.getClientRects) {
    Range.prototype.getClientRects = emptyRects
  }
  if (!Range.prototype.getBoundingClientRect) {
    Range.prototype.getBoundingClientRect = emptyRect
  }
})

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
const csharpCode = {
  type: 'doc',
  content: [
    {
      type: 'codeBlock',
      attrs: { language: 'cs' },
      content: [
        {
          type: 'text',
          text: 'public Venta ProcesarVenta(Venta venta) { return venta; }',
        },
      ],
    },
  ],
}
const tableBlock = {
  type: 'table',
  content: [
    {
      type: 'tableRow',
      content: [
        {
          type: 'tableHeader',
          content: [
            {
              type: 'paragraph',
              content: [{ type: 'text', text: 'Celda' }],
            },
          ],
        },
      ],
    },
  ],
}
const mergedHeaderTable = {
  type: 'doc',
  content: [
    {
      type: 'table',
      content: [
        {
          type: 'tableRow',
          content: [
            {
              type: 'tableHeader',
              attrs: { colspan: 2, rowspan: 1 },
              content: [
                {
                  type: 'paragraph',
                  content: [{ type: 'text', text: 'Título' }],
                },
              ],
            },
          ],
        },
        {
          type: 'tableRow',
          content: [
            {
              type: 'tableCell',
              content: [
                { type: 'paragraph', content: [{ type: 'text', text: 'A' }] },
              ],
            },
            {
              type: 'tableCell',
              content: [
                { type: 'paragraph', content: [{ type: 'text', text: 'B' }] },
              ],
            },
          ],
        },
      ],
    },
  ],
}
const singleRowSpanTable = {
  type: 'doc',
  content: [
    {
      type: 'table',
      content: [
        {
          type: 'tableRow',
          content: [
            {
              type: 'tableHeader',
              attrs: { colspan: 2, rowspan: 1 },
              content: [
                {
                  type: 'paragraph',
                  content: [{ type: 'text', text: 'Título' }],
                },
              ],
            },
          ],
        },
      ],
    },
  ],
}
const linkedDoc = {
  type: 'doc',
  content: [
    {
      type: 'paragraph',
      content: [
        {
          type: 'text',
          marks: [{ type: 'link', attrs: { href: 'https://example.com' } }],
          text: 'Enlace',
        },
        { type: 'text', text: ' texto normal' },
      ],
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

  it('normalizes soft line breaks and edge blank lines when parsing', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const parse = (markdown: string) => ref.current?.parseMarkdown(markdown)

    const wrapped = parse('line one\nline two\r\nline three')
    expect(wrapped).toMatchObject({ status: 'ok' })
    if (wrapped?.status !== 'ok') throw new Error('expected a parsed document')
    expect(wrapped.document.content).toHaveLength(1)
    expect(wrapped.document.content?.[0]?.content?.[0]?.text).toBe(
      'line one line two line three',
    )

    const padded = parse('\n\n# Title\n\nBody\n\n\n')
    expect(padded).toMatchObject({ status: 'ok' })
    if (padded?.status !== 'ok') throw new Error('expected a parsed document')
    expect(padded.document.content?.map((node) => node.type)).toEqual([
      'heading',
      'paragraph',
    ])

    const fenced = parse('```sh\nline one\nline two\n```')
    expect(fenced).toMatchObject({ status: 'ok' })
    if (fenced?.status !== 'ok') throw new Error('expected a parsed document')
    expect(fenced.document.content?.[0]?.content?.[0]?.text).toBe(
      'line one\nline two',
    )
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

  it('highlights C# code and labels the cs language as C#', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={csharpCode} label='content' />)
    })
    const code = container.querySelector('.tiptap pre code')
    expect(code?.className).toContain('language-cs')
    const keywords = Array.from(
      code?.querySelectorAll('.hljs-keyword') ?? [],
    ).map((token) => token.textContent)
    expect(keywords).toContain('public')
    expect(keywords).toContain('return')
    expect(
      container.querySelector('[aria-label="Lenguaje del código"]')
        ?.textContent,
    ).toContain('C#')
  })

  it('shows a readable C# label in reader mode', async () => {
    await act(async () => {
      root.render(
        <RichTextEditor
          content={csharpCode}
          label='content'
          editable={false}
        />,
      )
    })
    expect(container.querySelector('.tiptap pre code')?.className).toContain(
      'language-cs',
    )
    expect(container.textContent).toContain('C#')
    expect(
      container.querySelector('[aria-label="Lenguaje del código"]'),
    ).toBeNull()
  })

  it('renders link marks as anchors and leaves plain text unlinked', async () => {
    await act(async () => {
      root.render(<RichTextEditor content={linkedDoc} label='content' />)
    })
    const anchors = container.querySelectorAll('.tiptap a')
    expect(anchors).toHaveLength(1)
    expect(anchors[0]?.getAttribute('href')).toBe('https://example.com')
    expect(anchors[0]?.textContent).toBe('Enlace')
    const paragraph = container.querySelector('.tiptap p')
    expect(paragraph?.textContent).toContain('texto normal')
    expect(
      Array.from(paragraph?.childNodes ?? []).some(
        (node) =>
          node.nodeType === Node.TEXT_NODE &&
          (node.textContent ?? '').includes('texto normal'),
      ),
    ).toBe(true)
  })

  it('copies the code block text and confirms it', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await act(async () => {
      root.render(<RichTextEditor content={jsCode} label='content' />)
    })
    const copy = container.querySelector('button[aria-label="Copiar código"]')
    expect(copy).not.toBeNull()
    await click(copy as Element)
    await act(async () => {})
    expect(writeText).toHaveBeenCalledWith(
      expect.stringContaining('const variable = 10;'),
    )
    expect(
      container.querySelector('button[aria-label="Copiado"]'),
    ).not.toBeNull()
  })

  it('keeps the copy button and shows the language when not editable', async () => {
    await act(async () => {
      root.render(
        <RichTextEditor content={jsCode} label='content' editable={false} />,
      )
    })
    expect(
      container.querySelector('button[aria-label="Copiar código"]'),
    ).not.toBeNull()
    expect(
      container.querySelector('[aria-label="Lenguaje del código"]'),
    ).toBeNull()
    expect(container.textContent).toContain('js')
  })

  it('reports a copy failure instead of claiming success', async () => {
    const writeText = vi.fn().mockRejectedValue(new Error('denied'))
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await act(async () => {
      root.render(<RichTextEditor content={jsCode} label='content' />)
    })
    await click(
      container.querySelector('button[aria-label="Copiar código"]') as Element,
    )
    await act(async () => {})
    expect(container.querySelector('button[aria-label="Copiado"]')).toBeNull()
  })

  it('clears the copied state when a later copy fails', async () => {
    const writeText = vi
      .fn()
      .mockResolvedValueOnce(undefined)
      .mockRejectedValueOnce(new Error('denied'))
    Object.defineProperty(navigator, 'clipboard', {
      configurable: true,
      value: { writeText },
    })
    await act(async () => {
      root.render(<RichTextEditor content={jsCode} label='content' />)
    })
    const copy = container.querySelector('button[aria-label="Copiar código"]')
    await click(copy as Element)
    await act(async () => {})
    expect(
      container.querySelector('button[aria-label="Copiado"]'),
    ).not.toBeNull()

    await click(
      container.querySelector('button[aria-label="Copiado"]') as Element,
    )
    await act(async () => {})
    expect(container.querySelector('button[aria-label="Copiado"]')).toBeNull()
    expect(
      container.querySelector('button[aria-label="Copiar código"]'),
    ).not.toBeNull()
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

  it('shows grouped block and inline code actions', async () => {
    await act(async () => {
      root.render(<RichTextEditor label='content' />)
    })
    const toolbar = container.querySelector('[role="toolbar"]')
    const buttons = Array.from(toolbar?.querySelectorAll('button') ?? [])
    const block = buttons.findIndex(
      (button) => button.getAttribute('aria-label') === 'Bloque de código',
    )
    const inline = buttons.findIndex(
      (button) => button.getAttribute('aria-label') === 'Código en línea',
    )
    expect(block).toBeGreaterThanOrEqual(0)
    expect(inline).toBe(block + 1)
  })

  it('enables table deletion only inside a table and removes it', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const toolbar = container.querySelector('[role="toolbar"]')
    const buttonByLabel = (label: string) =>
      Array.from(toolbar?.querySelectorAll('button') ?? []).find(
        (button) => button.getAttribute('aria-label') === label,
      ) as HTMLButtonElement | undefined

    expect(buttonByLabel('Eliminar tabla')?.disabled).toBe(true)

    await click(buttonByLabel('Tabla') as Element)
    await act(async () => {})
    expect(JSON.stringify(ref.current?.getDocument().json)).toContain('"table"')

    const remove = buttonByLabel('Eliminar tabla')
    expect(remove?.disabled).toBe(false)
    await click(remove as Element)
    await act(async () => {})
    expect(JSON.stringify(ref.current?.getDocument().json)).not.toContain(
      '"table"',
    )
    expect(buttonByLabel('Eliminar tabla')?.disabled).toBe(true)
  })

  it('adds and removes table rows and columns from a cell', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(<RichTextEditor ref={ref} label='content' />)
    })
    const buttonByLabel = (label: string) =>
      Array.from(container.querySelectorAll('button')).find(
        (button) => button.getAttribute('aria-label') === label,
      ) as HTMLButtonElement | undefined
    const table = () =>
      (ref.current?.getDocument().json.content ?? []).find(
        (node) => node.type === 'table',
      )
    const firstRow = () => table()?.content?.[0]

    expect(buttonByLabel('Fila arriba')).toBeUndefined()

    await click(buttonByLabel('Tabla') as Element)
    await act(async () => {})
    expect(buttonByLabel('Fila arriba')).not.toBeUndefined()
    expect(table()?.content).toHaveLength(3)
    expect(firstRow()?.content).toHaveLength(3)

    await click(buttonByLabel('Fila abajo') as Element)
    await act(async () => {})
    expect(table()?.content).toHaveLength(4)

    await click(buttonByLabel('Columna después') as Element)
    await act(async () => {})
    expect(firstRow()?.content).toHaveLength(4)

    await click(buttonByLabel('Eliminar columna') as Element)
    await act(async () => {})
    expect(firstRow()?.content).toHaveLength(3)

    await click(buttonByLabel('Eliminar fila') as Element)
    await act(async () => {})
    await click(buttonByLabel('Eliminar fila') as Element)
    await act(async () => {})
    await click(buttonByLabel('Eliminar fila') as Element)
    await act(async () => {})
    expect(table()?.content).toHaveLength(1)
    expect(buttonByLabel('Fila arriba')).not.toBeUndefined()
    expect(buttonByLabel('Eliminar fila')?.disabled).toBe(true)

    await click(buttonByLabel('Eliminar columna') as Element)
    await act(async () => {})
    await click(buttonByLabel('Eliminar columna') as Element)
    await act(async () => {})
    expect(firstRow()?.content).toHaveLength(1)
    expect(buttonByLabel('Eliminar columna')?.disabled).toBe(true)
  })

  it('hides table editing controls in reader mode', async () => {
    await act(async () => {
      root.render(
        <RichTextEditor
          content={{ type: 'doc', content: [tableBlock] }}
          label='content'
          editable={false}
        />,
      )
    })
    expect(container.querySelector('.tiptap table')).not.toBeNull()
    expect(container.querySelector('[aria-label="Fila arriba"]')).toBeNull()
    expect(
      container.querySelector('[aria-label="Eliminar columna"]'),
    ).toBeNull()
  })

  it('disables column deletion when the selection spans every column', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(
        <RichTextEditor
          ref={ref}
          label='content'
          content={singleRowSpanTable}
        />,
      )
    })
    const buttonByLabel = (label: string) =>
      Array.from(container.querySelectorAll('button')).find(
        (button) => button.getAttribute('aria-label') === label,
      ) as HTMLButtonElement | undefined
    expect(container.querySelector('.tiptap table')).not.toBeNull()
    // The cursor is in the only cell and it covers both columns, so removing a
    // column would drop the whole table: the button must be off and clicking it
    // must not change the document.
    const before = JSON.stringify(ref.current?.getDocument().json)
    const removeColumn = buttonByLabel('Eliminar columna')
    expect(removeColumn?.disabled).toBe(true)
    await click(removeColumn as Element)
    await act(async () => {})
    expect(JSON.stringify(ref.current?.getDocument().json)).toBe(before)
  })

  it('removes one column beside a merged header and keeps the table', async () => {
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(
        <RichTextEditor
          ref={ref}
          label='content'
          content={mergedHeaderTable}
        />,
      )
    })
    const table = () =>
      (ref.current?.getDocument().json.content ?? []).find(
        (node) => node.type === 'table',
      )
    const bodyRow = () => table()?.content?.[1]
    const removeColumn = Array.from(container.querySelectorAll('button')).find(
      (button) => button.getAttribute('aria-label') === 'Eliminar columna',
    ) as HTMLButtonElement | undefined
    expect(bodyRow()?.content).toHaveLength(2)
    expect(removeColumn?.disabled).toBe(false)
    await click(removeColumn as Element)
    await act(async () => {})
    expect(table()).not.toBeUndefined()
    expect(bodyRow()?.content).toHaveLength(1)
  })

  it('inserts an image node through the image callback', async () => {
    const onImageFile = vi.fn().mockResolvedValue({
      alt: 'photo',
      decorative: false,
      tempId: 'temp-1',
    })
    const ref = createRef<RichTextEditorHandle>()
    await act(async () => {
      root.render(
        <RichTextEditor ref={ref} label='content' onImageFile={onImageFile} />,
      )
    })
    const input = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File(['x'], 'photo.png', { type: 'image/png' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
    const dialog = document.querySelector('[role="dialog"]')
    if (!dialog) throw new Error('image dialog did not open')
    const altInput = dialog.querySelector(
      'input:not([type="checkbox"])',
    ) as HTMLInputElement
    const setter = Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set
    await act(async () => {
      setter?.call(altInput, 'photo')
      altInput.dispatchEvent(new Event('input', { bubbles: true }))
    })
    const insertButton = Array.from(
      document.querySelectorAll('[role="dialog"] button'),
    ).find((button) => button.textContent === 'Insertar imagen')
    await act(async () => {
      insertButton?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })
    expect(onImageFile).toHaveBeenCalledWith(
      expect.any(File),
      expect.objectContaining({ alt: 'photo', decorative: false }),
    )
    const doc = ref.current?.getDocument()
    expect(doc?.json.content?.[0]).toMatchObject({
      type: 'image',
      attrs: { alt: 'photo', temp_id: 'temp-1' },
    })
  })

  it('requires alternative text or a decorative image', async () => {
    const onImageFile = vi.fn()
    await act(async () => {
      root.render(<RichTextEditor label='content' onImageFile={onImageFile} />)
    })
    const input = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File(['x'], 'photo.png', { type: 'image/png' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
    const insertButton = Array.from(
      document.querySelectorAll('[role="dialog"] button'),
    ).find((button) => button.textContent === 'Insertar imagen')
    await act(async () => {
      insertButton?.dispatchEvent(new MouseEvent('click', { bubbles: true }))
    })
    expect(onImageFile).not.toHaveBeenCalled()
    expect(document.querySelector('[role="alert"]')?.textContent).toContain(
      'Describe la imagen',
    )
  })

  it('keeps a confirmed image after its local preview is released', async () => {
    const resolve = vi.fn().mockResolvedValue('https://example.test/remote.png')
    const onFilePreviewLoaded = vi.fn()
    const content = {
      type: 'doc',
      content: [
        {
          type: 'image',
          attrs: {
            alt: 'photo',
            decorative: false,
            file_id: 'file-1',
            temp_id: null,
          },
        },
      ],
    }
    const renderEditor = (filePreviews: Record<string, string>) =>
      root.render(
        <RichTextEditor
          label='content'
          content={content}
          imageAdapter={{
            previews: {},
            resolve,
            filePreviews,
            onFilePreviewLoaded,
          }}
        />,
      )
    await act(async () => {
      renderEditor({ 'file-1': 'blob:preview' })
    })
    await act(async () => {})
    expect(resolve).toHaveBeenCalledTimes(1)
    expect(container.querySelector('img')?.getAttribute('src')).toBe(
      'blob:preview',
    )

    await act(async () => {
      renderEditor({})
    })
    await act(async () => {})
    expect(resolve).toHaveBeenCalledTimes(1)
    expect(container.querySelector('img')?.getAttribute('src')).toBe(
      'https://example.test/remote.png',
    )
  })

  it('keeps focus in the alternative text field while typing', async () => {
    const onImageFile = vi.fn()
    await act(async () => {
      root.render(<RichTextEditor label='content' onImageFile={onImageFile} />)
    })
    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    Object.defineProperty(fileInput, 'files', {
      configurable: true,
      value: [new File(['x'], 'photo.png', { type: 'image/png' })],
    })
    await act(async () => {
      fileInput.dispatchEvent(new Event('change', { bubbles: true }))
    })
    const dialog = document.querySelector('[role="dialog"]')
    if (!dialog) throw new Error('image dialog did not open')
    const altInput = dialog.querySelector(
      'input:not([type="checkbox"])',
    ) as HTMLInputElement
    const setter = Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      'value',
    )?.set
    await act(async () => {
      altInput.focus()
    })
    const text = 'Imagen de prueba'
    for (let index = 0; index < text.length; index += 1) {
      await act(async () => {
        setter?.call(altInput, text.slice(0, index + 1))
        altInput.dispatchEvent(new Event('input', { bubbles: true }))
      })
      expect(document.activeElement).toBe(altInput)
    }
    expect(altInput.value).toBe(text)
  })

  it('closes the image dialog with Escape', async () => {
    const onImageFile = vi.fn()
    await act(async () => {
      root.render(<RichTextEditor label='content' onImageFile={onImageFile} />)
    })
    const fileInput = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    Object.defineProperty(fileInput, 'files', {
      configurable: true,
      value: [new File(['x'], 'photo.png', { type: 'image/png' })],
    })
    await act(async () => {
      fileInput.dispatchEvent(new Event('change', { bubbles: true }))
    })
    expect(document.querySelector('[role="dialog"]')).not.toBeNull()
    await act(async () => {
      document.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Escape' }),
      )
    })
    expect(document.querySelector('[role="dialog"]')).toBeNull()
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
