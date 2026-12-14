import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { ArticleActions } from '@/modules/article/presentation/components/article-actions'

vi.mock('@/modules/article/presentation/utils/download', () => ({
  downloadArticle: vi.fn(),
  downloadMarkdownArticle: vi.fn(),
}))

const baseProps = {
  articleId: 'article-1',
  capabilities: ['article.archive', 'article.delete', 'article.publish'],
  currentOwnerId: 'user-1',
  hasDraft: true,
  markdown: '',
  onArchive: vi.fn(async () => {}),
  onDelete: vi.fn(async () => {}),
  onOwnerUpdated: vi.fn(async () => {}),
  onPublish: vi.fn(async () => {}),
  slug: 'guide',
  title: 'Guide',
}

function findButton(container: HTMLElement, label: string) {
  return Array.from(container.querySelectorAll('button')).find(
    (button) => button.textContent?.trim() === label,
  )
}

describe('ArticleActions', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    await i18n.changeLanguage('es')
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
    baseProps.onArchive.mockClear()
    baseProps.onDelete.mockClear()
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  async function openArchiveConfirm(pending: boolean) {
    // Opening from a busy menu is blocked on purpose, so the dialog is opened
    // first and the busy state is applied afterwards, like a confirmation that
    // is already in flight.
    await act(async () => {
      root.render(<ArticleActions {...baseProps} pending={false} />)
    })
    const trigger = container.querySelector<HTMLButtonElement>(
      'button[aria-haspopup="menu"]',
    )
    await act(async () => {
      trigger?.click()
    })
    const archive = Array.from(
      document.body.querySelectorAll<HTMLButtonElement>('[role="menu"] button'),
    ).find((button) => button.textContent?.trim() === 'Archivar')
    await act(async () => {
      archive?.click()
    })
    if (pending) {
      await act(async () => {
        root.render(<ArticleActions {...baseProps} pending />)
      })
    }
  }

  it('blocks every dialog control while the action is in flight', async () => {
    await openArchiveConfirm(true)

    const cancel = findButton(document.body, 'Cancelar')
    const confirm = Array.from(
      document.body.querySelectorAll<HTMLButtonElement>('button'),
    ).find((button) => button.textContent?.trim() === 'Archivar')
    expect(cancel?.disabled).toBe(true)
    expect(confirm?.disabled).toBe(true)
    // A pending confirmation is not dismissible, so it has no labelled close.
    expect(
      document.querySelector('[role="dialog"] button[aria-label]'),
    ).toBeNull()
  })

  it('disables mutating menu actions while an operation is in flight', async () => {
    await act(async () => {
      root.render(
        <ArticleActions
          {...baseProps}
          capabilities={[...baseProps.capabilities, 'article.export']}
          pending
        />,
      )
    })
    const trigger = container.querySelector<HTMLButtonElement>(
      'button[aria-haspopup="menu"]',
    )
    await act(async () => {
      trigger?.click()
    })
    const items = Array.from(
      document.body.querySelectorAll<HTMLButtonElement>('[role="menu"] button'),
    )
    const menuButton = (label: string) =>
      items.find((button) => button.textContent?.trim() === label)
    expect(menuButton('Archivar')?.disabled).toBe(true)
    expect(menuButton('Eliminar')?.disabled).toBe(true)
    expect(menuButton('Publicar')?.disabled).toBe(true)
    expect(menuButton('Markdown')?.disabled).toBe(false)
  })

  it('keeps the confirmation open so the person can retry', async () => {
    await openArchiveConfirm(false)

    const confirm = Array.from(
      document.body.querySelectorAll<HTMLButtonElement>('button'),
    ).find((button) => button.textContent?.trim() === 'Archivar')
    await act(async () => {
      confirm?.click()
    })

    expect(baseProps.onArchive).toHaveBeenCalledTimes(1)
    const stillOpen = document.querySelector('[role="dialog"]')
    expect(stillOpen).not.toBeNull()
    const retry = Array.from(
      document.querySelectorAll<HTMLButtonElement>('button'),
    ).find((button) => button.textContent?.trim() === 'Archivar')
    expect(retry?.disabled).toBe(false)
  })
})
