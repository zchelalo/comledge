import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import '@/i18n'
import { InputText } from '@/components/atoms/input-text'

describe('InputText accessibility attributes', () => {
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

  async function render(element: React.ReactElement) {
    await act(async () => {
      root.render(element)
    })
  }

  function input() {
    return container.querySelector('input') as HTMLInputElement
  }

  it('marks an errored field as invalid', async () => {
    await render(<InputText error aria-label='Title' />)
    expect(input().getAttribute('aria-invalid')).toBe('true')
  })

  it('does not add aria-invalid to a valid field', async () => {
    await render(<InputText aria-label='Title' />)
    expect(input().hasAttribute('aria-invalid')).toBe(false)
  })

  it('preserves an explicit aria-invalid from the consumer', async () => {
    await render(<InputText error aria-invalid={false} aria-label='Title' />)
    expect(input().getAttribute('aria-invalid')).toBe('false')
  })
})
