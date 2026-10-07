import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import type { SelectOption } from '@/components/molecules/select/types'
import { ArticleForm } from '@/modules/article/presentation/components/article-form'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

const queryState = vi.hoisted(() => ({
  levels: null as unknown as SelectOptionsController,
  sections: null as unknown as SelectOptionsController,
  types: null as unknown as SelectOptionsController,
}))

vi.mock('@/modules/article/application/articles', () => ({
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

  function buttonByText(label: string) {
    return Array.from(container.querySelectorAll('button')).find((button) =>
      button.textContent?.includes(label),
    )
  }

  async function renderForm(onSubmit = vi.fn()) {
    await act(async () => {
      root.render(
        <ArticleForm
          availabilityConfirmed
          onSubmit={onSubmit}
          pending={false}
        />,
      )
    })
    await flush()
    return onSubmit
  }

  async function importFile(name: string, content: string) {
    const input = container.querySelector(
      'input[type="file"]',
    ) as HTMLInputElement
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [new File([content], name, { type: 'text/markdown' })],
    })
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }))
    })
    await flush()
    await flush()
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
    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('asks before replacing an existing draft', async () => {
    await renderForm()
    const title = container.querySelector('#article-title') as HTMLInputElement
    await setInputValue(title, 'Existing draft')

    await importFile('guide.md', '# Imported title\n\nBody text')

    expect(container.querySelector('[role="dialog"]')).not.toBeNull()
    expect(title.value).toBe('Existing draft')

    await click(buttonByText('Importar y reemplazar') as Element)

    expect(
      (container.querySelector('#article-title') as HTMLInputElement).value,
    ).toBe('Imported title')
  })

  it('rejects markdown with images and keeps the draft', async () => {
    await renderForm()
    await importFile('guide.md', '![alt](image.png)')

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
    expect(container.querySelector('[role="dialog"]')).toBeNull()
    expect(title.value).toBe('Existing draft')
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
})
