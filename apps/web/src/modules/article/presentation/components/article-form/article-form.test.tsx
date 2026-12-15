import { act, createRef } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import type { MarkdownParseResult } from '@/components/organisms/rich-text-editor/editor-document'
import { ArticleForm } from '@/modules/article/presentation/components/article-form'
import {
  type ArticleSubmissionSnapshot,
  collectArticleFileIds,
  resolveArticleSubmission,
} from '@/modules/article/presentation/components/article-form/document'
import type { ArticleFormHandle } from '@/modules/article/presentation/components/article-form/types'
import type { PreparedMarkdownImport } from '@/modules/article/presentation/utils/markdown-import'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

const formRef = createRef<ArticleFormHandle>()

const prepareState = vi.hoisted(() => ({
  impl: null as
    | null
    | ((
        file: File,
        parse: (markdown: string) => MarkdownParseResult,
      ) => Promise<PreparedMarkdownImport>),
}))

vi.mock(
  '@/modules/article/presentation/utils/markdown-import',
  async (importOriginal) => {
    const actual =
      await importOriginal<
        typeof import('@/modules/article/presentation/utils/markdown-import')
      >()
    return {
      ...actual,
      prepareMarkdownImport: (
        file: File,
        parse: (markdown: string) => MarkdownParseResult,
      ) => (prepareState.impl ?? actual.prepareMarkdownImport)(file, parse),
    }
  },
)

const queryState = vi.hoisted(() => ({
  levels: null as unknown as SelectOptionsController,
  sections: null as unknown as SelectOptionsController,
  types: null as unknown as SelectOptionsController,
}))

vi.mock('@/modules/article/application/article-options', () => ({
  useArticleSectionSelectOptions: () => queryState.sections,
  useCreatableArticleLevelSelectOptions: () => queryState.levels,
  useCreatableArticleTypeSelectOptions: () => queryState.types,
}))

function controller(options: SelectOption[]): SelectOptionsController {
  return {
    hasMore: false,
    isError: false,
    isFetchingNextPage: false,
    isLoading: false,
    labelFor: () => undefined,
    loadMore: () => {},
    options,
    refetch: () => undefined,
    searchInput: '',
    setSearchInput: () => {},
  }
}

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

async function click(element: Element) {
  await act(async () => {
    element.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  })
}

async function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  await act(async () => {
    setter?.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

function optionByLabel(label: string) {
  return Array.from(document.querySelectorAll('[role="option"]')).find(
    (option) => option.textContent?.includes(label),
  )
}

describe('ArticleForm create action', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    prepareState.impl = null
    queryState.types = controller([{ label: 'Type 01', value: 'type-1' }])
    queryState.levels = controller([{ label: 'Level 01', value: 'level-1' }])
    queryState.sections = controller([])
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    for (const layer of document.querySelectorAll('[data-select-layer]')) {
      layer.remove()
    }
  })

  async function chooseTypeAndLevel() {
    await click(container.querySelector('button[aria-label="Tipo"]') as Element)
    await click(optionByLabel('Type 01') as Element)
    await click(
      container.querySelector('button[aria-label="Nivel"]') as Element,
    )
    await click(optionByLabel('Level 01') as Element)
  }

  async function dispatchSubmit() {
    await act(async () => {
      container
        .querySelector('form')
        ?.dispatchEvent(
          new Event('submit', { bubbles: true, cancelable: true }),
        )
    })
    await flush()
  }

  function submitButton() {
    return container.querySelector('button[type="submit"]') as HTMLButtonElement
  }

  async function renderForm(onSubmit = vi.fn()) {
    await act(async () => {
      root.render(
        <ArticleForm
          ref={formRef}
          availabilityConfirmed
          onSubmit={onSubmit}
          pending={false}
        />,
      )
    })
    await flush()
    return onSubmit
  }

  async function openImportDialog() {
    await act(async () => {
      formRef.current?.openImport()
    })
    await flush()
  }

  async function selectFile(name: string, content: string) {
    const input = container.querySelector(
      'input[type="file"][accept^=".md"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File([content], name, { type: 'text/markdown' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
  }

  async function importFile(name: string, content: string) {
    await openImportDialog()
    await selectFile(name, content)
    await flush()
    await flush()
  }

  function cancelButton() {
    return Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent === 'Cancelar',
    ) as Element
  }

  function preparedImport(title: string, body: string): PreparedMarkdownImport {
    return {
      title,
      slug: title.toLowerCase().replace(/\s+/g, '-'),
      document: {
        type: 'doc',
        content: [
          {
            type: 'heading',
            attrs: { level: 1 },
            content: [{ type: 'text', text: title }],
          },
          { type: 'paragraph', content: [{ type: 'text', text: body }] },
        ],
      },
      documentWithoutTitle: {
        type: 'doc',
        content: [
          { type: 'paragraph', content: [{ type: 'text', text: body }] },
        ],
      },
    }
  }

  it('imports a markdown file into the draft without a request', async () => {
    const onSubmit = await renderForm()
    await importFile('guide.md', '# Imported title\n\nBody text')

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Imported title')
    expect(
      (container.querySelector('#article-slug') as HTMLInputElement).value,
    ).toBe('guide')
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('Body text')
    expect(tiptap?.textContent).not.toContain('Imported title')
    expect(container.querySelector('[role="dialog"]')).toBeNull()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('imports soft-wrapped text without extra line breaks', async () => {
    await renderForm()
    await importFile(
      'wrapped.md',
      '\n\n# Wrapped title\n\nline one\nline two\r\nline three\n\n\n',
    )

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Wrapped title')
    const paragraphs = Array.from(container.querySelectorAll('.tiptap p'))
    expect(paragraphs).toHaveLength(1)
    expect(paragraphs[0]?.textContent).toBe('line one line two line three')
  })

  it('appends content and keeps an existing title', async () => {
    await renderForm()
    const title = container.querySelector('#article-title') as HTMLInputElement
    await setInputValue(title, 'Existing draft')

    await importFile('guide.md', '# Imported heading\n\nBody text')

    expect(title.value).toBe('Existing draft')
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('Imported heading')
    expect(tiptap?.textContent).toContain('Body text')
  })

  it('appends a second file and keeps the proposed title', async () => {
    await renderForm()
    await importFile('first.md', '# First title\n\nFirst body')
    const title = container.querySelector('#article-title') as HTMLInputElement
    expect(title.value).toBe('First title')

    await importFile('second.md', '# Second title\n\nSecond body')

    expect(title.value).toBe('First title')
    const tiptap = container.querySelector('.tiptap')
    expect(tiptap?.textContent).toContain('First body')
    expect(tiptap?.textContent).toContain('Second body')
    expect(tiptap?.textContent).toContain('Second title')
  })

  it('rejects markdown with images and keeps the draft', async () => {
    await renderForm()
    await importFile('guide.md', '![alt](image.png)')

    expect(container.querySelector('[role="dialog"]')).not.toBeNull()
    expect(container.querySelector('[role="alert"]')).not.toBeNull()
    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('')
  })

  it('rejects shortcut reference images and keeps the draft', async () => {
    await renderForm()
    const title = container.querySelector('#article-title') as HTMLInputElement
    await setInputValue(title, 'Existing draft')

    await importFile(
      'guide.md',
      'Texto\n\n![diagrama]\n\n[diagrama]: ./arquitectura.png',
    )

    expect(container.querySelector('[role="alert"]')).not.toBeNull()
    expect(title.value).toBe('Existing draft')
    expect(container.querySelector('.tiptap')?.textContent ?? '').not.toContain(
      'Texto',
    )
  })

  it('ignores an import that finishes after the dialog is closed', async () => {
    const resolvers: Array<(value: PreparedMarkdownImport) => void> = []
    prepareState.impl = () => new Promise((resolve) => resolvers.push(resolve))

    await renderForm()
    await openImportDialog()
    await selectFile('guide.md', '# Title\n\nBody')
    await click(cancelButton())

    expect(container.querySelector('[role="dialog"]')).toBeNull()

    await act(async () => {
      resolvers[0](preparedImport('Title', 'Body'))
    })
    await flush()

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('')
    expect(container.querySelector('[role="dialog"]')).toBeNull()
    expect(container.querySelector('.tiptap')?.textContent ?? '').not.toContain(
      'Body',
    )
  })

  it('ignores an error that finishes after the dialog is closed', async () => {
    const rejecters: Array<(reason: unknown) => void> = []
    prepareState.impl = () =>
      new Promise((_resolve, reject) => rejecters.push(reject))

    await renderForm()
    await openImportDialog()
    await selectFile('guide.md', '# Title\n\nBody')
    await click(cancelButton())
    await act(async () => {
      rejecters[0](new Error('stale failure'))
    })
    await flush()

    expect(container.querySelector('[role="dialog"]')).toBeNull()
    expect(container.querySelector('[role="alert"]')).toBeNull()
  })

  it('applies only the most recent selection', async () => {
    const resolvers: Array<(value: PreparedMarkdownImport) => void> = []
    prepareState.impl = () => new Promise((resolve) => resolvers.push(resolve))

    await renderForm()
    await openImportDialog()
    await selectFile('a.md', '# A\n\nA body')
    await selectFile('b.md', '# B\n\nB body')

    await act(async () => {
      resolvers[0](preparedImport('A title', 'A body'))
    })
    await flush()
    await act(async () => {
      resolvers[1](preparedImport('B title', 'B body'))
    })
    await flush()

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('B title')
    const text = container.querySelector('.tiptap')?.textContent ?? ''
    expect(text).toContain('B body')
    expect(text).not.toContain('A body')
  })

  it('disables submit when level availability fails after a level was chosen', async () => {
    await act(async () => {
      root.render(
        <ArticleForm
          availabilityConfirmed
          onSubmit={vi.fn()}
          pending={false}
        />,
      )
    })
    await flush()

    await chooseTypeAndLevel()
    expect(submitButton().disabled).toBe(false)

    queryState.levels = {
      ...controller([{ label: 'Level 01', value: 'level-1' }]),
      isError: true,
    }
    await act(async () => {
      root.render(
        <ArticleForm
          availabilityConfirmed
          onSubmit={vi.fn()}
          pending={false}
        />,
      )
    })
    await flush()

    expect(submitButton().disabled).toBe(true)
  })

  it('blocks submission when availability is not confirmed', async () => {
    const onSubmit = vi.fn()
    await act(async () => {
      root.render(
        <ArticleForm
          availabilityConfirmed={false}
          onSubmit={onSubmit}
          pending={false}
        />,
      )
    })
    await flush()

    await chooseTypeAndLevel()
    expect(submitButton().disabled).toBe(true)

    await dispatchSubmit()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('blocks submission when the type availability query failed', async () => {
    const onSubmit = vi.fn()
    queryState.types = {
      ...controller([{ label: 'Type 01', value: 'type-1' }]),
      isError: true,
    }
    await act(async () => {
      root.render(
        <ArticleForm
          availabilityConfirmed={false}
          onSubmit={onSubmit}
          pending={false}
        />,
      )
    })
    await flush()

    await chooseTypeAndLevel()
    expect(submitButton().disabled).toBe(true)

    await dispatchSubmit()
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('links localized field errors to the invalid controls', async () => {
    await renderForm()
    await dispatchSubmit()

    const title = container.querySelector('#article-title') as HTMLInputElement
    expect(title.getAttribute('aria-invalid')).toBe('true')
    expect(title.getAttribute('aria-describedby')).toBe('article-title-error')
    expect(
      container.querySelector('#article-title-error')?.textContent,
    ).toContain('El título es obligatorio')

    const slug = container.querySelector('#article-slug') as HTMLInputElement
    expect(slug.getAttribute('aria-invalid')).toBe('true')
    expect(slug.getAttribute('aria-describedby')).toBe('article-slug-error')
    expect(
      container.querySelector('#article-slug-error')?.textContent,
    ).toContain('El slug es obligatorio')

    const type = container.querySelector(
      'button[aria-label="Tipo"]',
    ) as HTMLButtonElement
    expect(type.getAttribute('aria-describedby')).toBe('article-type-error')
    expect(container.querySelector('#article-type-error')).not.toBeNull()
    const level = container.querySelector(
      'button[aria-label="Nivel"]',
    ) as HTMLButtonElement
    expect(level.getAttribute('aria-describedby')).toBe('article-level-error')
    expect(container.querySelector('#article-level-error')).not.toBeNull()
  })
})

describe('locked article form', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    prepareState.impl = null
    queryState.types = controller([{ label: 'Type 01', value: 'type-1' }])
    queryState.levels = controller([{ label: 'Level 01', value: 'level-1' }])
    queryState.sections = controller([])
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    for (const layer of document.querySelectorAll('[data-select-layer]')) {
      layer.remove()
    }
  })

  it('disables editing while the retry action invokes the operation', async () => {
    const onSubmit = vi.fn()
    const onRetry = vi.fn()
    await act(async () => {
      root.render(
        <ArticleForm
          ref={formRef}
          availabilityConfirmed
          onSubmit={onSubmit}
          pending={false}
        />,
      )
    })
    await flush()
    await click(container.querySelector('button[aria-label="Tipo"]') as Element)
    await click(
      Array.from(document.querySelectorAll('[role="option"]')).find((option) =>
        option.textContent?.includes('Type 01'),
      ) as Element,
    )
    await click(
      container.querySelector('button[aria-label="Nivel"]') as Element,
    )
    await click(
      Array.from(document.querySelectorAll('[role="option"]')).find((option) =>
        option.textContent?.includes('Level 01'),
      ) as Element,
    )

    await act(async () => {
      root.render(
        <ArticleForm
          ref={formRef}
          availabilityConfirmed
          locked
          onSubmit={onSubmit}
          onRetry={onRetry}
          pending={false}
          retrying
        />,
      )
    })
    await flush()

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).disabled,
    ).toBe(true)
    expect(
      (
        container.querySelector(
          'button[aria-label="Tipo"]',
        ) as HTMLButtonElement
      ).disabled,
    ).toBe(true)
    expect(container.querySelector('button[type="submit"]')).toBeNull()

    const retry = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent === 'Reintentar',
    ) as HTMLButtonElement
    expect(retry.disabled).toBe(false)
    await click(retry)
    expect(onRetry).toHaveBeenCalledTimes(1)
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('keeps retry available when creation options are unavailable', async () => {
    const onRetry = vi.fn()
    queryState.types = { ...controller([]), isError: true }
    await act(async () => {
      root.render(
        <ArticleForm
          ref={formRef}
          availabilityConfirmed
          locked
          onSubmit={vi.fn()}
          onRetry={onRetry}
          pending={false}
          retrying
        />,
      )
    })
    await flush()

    const retry = Array.from(container.querySelectorAll('button')).find(
      (button) => button.textContent === 'Reintentar',
    ) as HTMLButtonElement
    expect(retry.disabled).toBe(false)
    await click(retry)
    expect(onRetry).toHaveBeenCalledTimes(1)
  })
})

describe('resolveArticleSubmission', () => {
  const snapshot: ArticleSubmissionSnapshot = {
    document: {
      json: {
        type: 'doc',
        content: [{ type: 'image', attrs: { temp_id: 'temp-1' } }],
      },
      text: '',
    },
    images: [{ file: new File(['x'], 'photo.png'), tempId: 'temp-1' }],
    outgoing: { json: { type: 'doc', content: [] }, text: '' },
  }

  it('refuses to resolve while a temporary image has no file id', () => {
    expect(resolveArticleSubmission(snapshot, {})).toBeNull()
  })

  it('replaces the temporary node with the persisted file id', () => {
    const resolved = resolveArticleSubmission(snapshot, { 'temp-1': 'file-1' })
    expect(resolved?.json.content?.[0]).toMatchObject({
      type: 'image',
      attrs: { file_id: 'file-1', temp_id: null },
    })
  })
})

describe('collectArticleFileIds', () => {
  it('collects confirmed image ids and ignores temporary nodes', () => {
    const ids = collectArticleFileIds({
      type: 'doc',
      content: [
        { type: 'image', attrs: { file_id: 'file-1', temp_id: null } },
        { type: 'image', attrs: { file_id: null, temp_id: 'temp-1' } },
        {
          type: 'paragraph',
          content: [{ type: 'image', attrs: { file_id: 'file-2' } }],
        },
      ],
    })
    expect([...ids].sort()).toEqual(['file-1', 'file-2'])
  })
})
