import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'

async function nextFrame() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

describe('RowActionsMenu keyboard activation', () => {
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
    document.body.innerHTML = ''
  })

  async function openMenu(onEdit: () => void) {
    await act(async () => {
      root.render(
        <RowActionsMenu label='More actions'>
          <button type='button' onClick={onEdit}>
            Edit
          </button>
        </RowActionsMenu>,
      )
    })
    const trigger = container.querySelector<HTMLButtonElement>('button')
    await act(async () => {
      trigger?.click()
    })
    await nextFrame()
    return trigger
  }

  function menuItem() {
    return document.body.querySelector<HTMLButtonElement>(
      '[role="menu"] button',
    )
  }

  it('does not unmount the menu on keydown so the browser can activate the item', async () => {
    const onEdit = vi.fn()
    await openMenu(onEdit)
    const item = menuItem()
    expect(document.activeElement).toBe(item)

    await act(async () => {
      item?.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Enter' }),
      )
    })
    expect(document.body.querySelector('[role="menu"]')).not.toBeNull()
    await act(async () => {
      item?.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: ' ' }),
      )
    })
    expect(document.body.querySelector('[role="menu"]')).not.toBeNull()

    // The click the browser dispatches after the key release still works.
    await act(async () => {
      item?.click()
    })
    expect(onEdit).toHaveBeenCalledTimes(1)
    expect(document.body.querySelector('[role="menu"]')).toBeNull()
  })

  it('closes on Escape without activating an item', async () => {
    const onEdit = vi.fn()
    const trigger = await openMenu(onEdit)

    await act(async () => {
      document.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Escape' }),
      )
    })

    expect(document.body.querySelector('[role="menu"]')).toBeNull()
    expect(onEdit).not.toHaveBeenCalled()
    expect(document.activeElement).toBe(trigger)
  })
})
