import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { Dialog } from '@/components/molecules/dialog'
import { i18n } from '@/i18n'

describe('Dialog', () => {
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
  })

  async function renderDialog(
    props: Partial<Parameters<typeof Dialog>[0]> = {},
  ) {
    await act(async () => {
      root.render(
        <Dialog open onClose={() => {}} title='Archivar artículo' {...props}>
          <button type='button'>Confirmar</button>
        </Dialog>,
      )
    })
  }

  it('labels the close control instead of reusing the dialog title', async () => {
    await renderDialog()

    const close =
      container.querySelector<HTMLButtonElement>('button[aria-label]')
    expect(close?.getAttribute('aria-label')).toBe('Cerrar')

    act(() => root.unmount())
  })

  it('keeps the backdrop out of the tab order', async () => {
    const onClose = vi.fn()
    await renderDialog({ onClose })

    const backdrop = container.querySelector('[data-dialog-backdrop]')
    expect(backdrop?.tagName).not.toBe('BUTTON')
    expect(backdrop?.getAttribute('aria-hidden')).toBe('true')

    act(() => root.unmount())
  })

  it('does not offer dismissal while the caller reports a pending action', async () => {
    await renderDialog({ dismissible: false })

    expect(container.querySelector('button[aria-label]')).toBeNull()

    act(() => root.unmount())
  })
})
