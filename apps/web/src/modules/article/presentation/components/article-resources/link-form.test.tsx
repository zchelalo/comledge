import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { i18n } from '@/i18n'
import { ArticleLinkForm } from '@/modules/article/presentation/components/article-resources/link-form'

function setValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  return act(async () => {
    setter?.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

describe('ArticleLinkForm', () => {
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

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
  })

  async function render(onCreate = vi.fn(async () => {})) {
    await act(async () => {
      root.render(
        <ArticleLinkForm
          headingId='resources'
          onClose={() => {}}
          onCreate={onCreate}
          open
          pending={false}
        />,
      )
    })
    return onCreate
  }

  function input(id: string) {
    return document.getElementById(id) as HTMLInputElement
  }

  async function submit() {
    const form = document.querySelector('form') as HTMLFormElement
    await act(async () => {
      form.dispatchEvent(
        new Event('submit', { bubbles: true, cancelable: true }),
      )
    })
  }

  it('shows the localized error instead of submitting a malformed URL', async () => {
    const onCreate = await render()
    await setValue(input('resources-link-label'), 'Drive')
    await setValue(input('resources-link-url'), 'drive.google.com/abc')

    await submit()

    expect(onCreate).not.toHaveBeenCalled()
    expect(document.querySelector('[role="alert"]')?.textContent).toContain(
      'La URL debe comenzar con https://.',
    )
  })

  it('submits an https URL with trimmed values', async () => {
    const onCreate = await render()
    await setValue(input('resources-link-label'), '  Drive  ')
    await setValue(
      input('resources-link-url'),
      '  https://drive.example.com/x  ',
    )

    await submit()

    expect(onCreate).toHaveBeenCalledWith({
      label: 'Drive',
      url: 'https://drive.example.com/x',
    })
  })
})
