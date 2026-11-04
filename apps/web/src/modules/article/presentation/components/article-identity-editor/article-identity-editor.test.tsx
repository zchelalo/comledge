import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { ArticleIdentityEditor } from '@/modules/article/presentation/components/article-identity-editor'

const mutation = vi.hoisted(() => ({
  mutateAsync: vi.fn(),
}))

vi.mock('@/modules/article/application/articles', () => ({
  useRenameArticleMutation: () => ({
    isPending: false,
    mutateAsync: mutation.mutateAsync,
  }),
}))

function setValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  setter?.call(input, value)
  input.dispatchEvent(new Event('input', { bubbles: true }))
}

describe('ArticleIdentityEditor', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(async () => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    mutation.mutateAsync.mockReset()
    await i18n.changeLanguage('es')
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
  })

  afterEach(() => {
    act(() => root.unmount())
    document.body.innerHTML = ''
  })

  it('saves the title, slug and base revisions', async () => {
    mutation.mutateAsync.mockResolvedValue({
      article: { slug: 'new-slug' },
      version: { id: 'draft', revision: 2, title: 'New title' },
    })
    const onSaved = vi.fn()

    await act(async () => {
      root.render(
        <ArticleIdentityEditor
          articleId='article'
          baseMetadataRevision={3}
          baseRevision={4}
          baseVersionId='draft'
          contentDirty={false}
          currentSlug='old-slug'
          currentTitle='Old title'
          open
          onClose={vi.fn()}
          onSaved={onSaved}
        />,
      )
    })

    const title = document.querySelector(
      '#article-identity-title',
    ) as HTMLInputElement
    const slug = document.querySelector(
      '#article-identity-slug',
    ) as HTMLInputElement
    await act(async () => {
      setValue(title, 'New title')
      setValue(slug, 'new-slug')
    })

    const save = Array.from(document.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Guardar identidad'),
    )
    await act(async () => save?.click())

    expect(mutation.mutateAsync).toHaveBeenCalledWith({
      base_metadata_revision: 3,
      base_revision: 4,
      base_version_id: 'draft',
      slug: 'new-slug',
      title: 'New title',
    })
    expect(onSaved).toHaveBeenCalledWith(
      expect.objectContaining({
        article: expect.objectContaining({ slug: 'new-slug' }),
      }),
    )
  })

  it('blocks saving while content has unsaved changes', async () => {
    await act(async () => {
      root.render(
        <ArticleIdentityEditor
          articleId='article'
          baseMetadataRevision={0}
          baseRevision={1}
          baseVersionId='draft'
          contentDirty
          currentSlug='old-slug'
          currentTitle='Old title'
          open
          onClose={vi.fn()}
          onSaved={vi.fn()}
        />,
      )
    })

    expect(document.body.textContent).toContain(
      'Guarda los cambios del contenido antes de editar el título y el slug.',
    )
    const save = Array.from(document.querySelectorAll('button')).find(
      (button) => button.textContent?.includes('Guardar identidad'),
    ) as HTMLButtonElement | undefined
    expect(save?.disabled).toBe(true)
  })
})
