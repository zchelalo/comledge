import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import '@/i18n'
import { Dialog } from '@/components/molecules/dialog'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'

const options: SelectOption[] = [
  { label: 'Alpha', value: 'a' },
  { label: 'Beta', value: 'b' },
  { label: 'Gamma', value: 'c' },
]

async function flush() {
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 0))
  })
}

// Initial focus is deferred one macrotask so the panel is visible first.
async function nextFrame() {
  await flush()
}

async function click(element: Element) {
  await act(async () => {
    element.dispatchEvent(new MouseEvent('click', { bubbles: true }))
  })
}

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    'value',
  )?.set
  return act(async () => {
    setter?.call(input, value)
    input.dispatchEvent(new Event('input', { bubbles: true }))
  })
}

function optionButtons() {
  return Array.from(document.querySelectorAll('[role="option"]'))
}

describe('Select', () => {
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
    for (const layer of document.querySelectorAll('[data-select-layer]')) {
      layer.remove()
    }
  })

  async function render(element: ReactElement) {
    await act(async () => {
      root.render(element)
    })
    await flush()
  }

  function trigger() {
    return container.querySelector('button') as HTMLButtonElement
  }

  it('shows the provided options without filtering remote results locally', async () => {
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue='zzz'
        onSearchChange={() => {}}
      />,
    )
    await click(trigger())
    expect(optionButtons().map((button) => button.textContent)).toEqual([
      'Alpha',
      'Beta',
      'Gamma',
    ])
  })

  it('focuses the search field and forwards search input', async () => {
    const onSearchChange = vi.fn()
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue=''
        onSearchChange={onSearchChange}
      />,
    )
    await click(trigger())
    await nextFrame()
    const input = document.querySelector('input') as HTMLInputElement
    expect(document.activeElement).toBe(input)
    await setInputValue(input, 'be')
    expect(onSearchChange).toHaveBeenLastCalledWith('be')
  })

  it('selects an option and clears the remote search', async () => {
    const onChange = vi.fn()
    const onSearchChange = vi.fn()
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue='be'
        onChange={onChange}
        onSearchChange={onSearchChange}
      />,
    )
    await click(trigger())
    const beta = optionButtons().find((button) =>
      button.textContent?.includes('Beta'),
    )
    await click(beta as Element)
    expect(onChange).toHaveBeenCalledWith('b')
    expect(onSearchChange).toHaveBeenCalledWith('')
    expect(optionButtons()).toHaveLength(0)
  })

  it('closes on Escape and returns focus to the trigger', async () => {
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue=''
        onSearchChange={() => {}}
      />,
    )
    await click(trigger())
    expect(optionButtons().length).toBeGreaterThan(0)
    await act(async () => {
      document.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Escape' }),
      )
    })
    expect(optionButtons()).toHaveLength(0)
    expect(document.activeElement).toBe(trigger())
  })

  it('closes only the select on Escape when nested in a dialog', async () => {
    const onClose = vi.fn()
    await render(
      <Dialog open onClose={onClose} title='Owner'>
        <Select
          aria-label='Remote'
          options={options}
          searchable
          searchValue=''
          onSearchChange={() => {}}
        />
      </Dialog>,
    )
    const selectTrigger = container.querySelector(
      'button[aria-label="Remote"]',
    ) as HTMLButtonElement
    await click(selectTrigger)
    const input = document.querySelector(
      'input[type="search"]',
    ) as HTMLInputElement
    expect(optionButtons().length).toBeGreaterThan(0)
    await act(async () => {
      input.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Escape' }),
      )
    })
    expect(optionButtons()).toHaveLength(0)
    expect(onClose).not.toHaveBeenCalled()
  })

  it('shows the empty state when only local options remain', async () => {
    await render(
      <Select
        aria-label='remote'
        options={[{ label: 'Sin sección', value: '', local: true }]}
        searchable
        searchValue=''
        emptyLabel='Nothing here'
        onSearchChange={() => {}}
      />,
    )
    await click(trigger())
    expect(document.body.textContent).toContain('Nothing here')
    expect(optionButtons().map((button) => button.textContent)).toEqual([
      'Sin sección',
    ])
  })

  it('clears the remote search when the trigger closes the list', async () => {
    const onSearchChange = vi.fn()
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue='be'
        onSearchChange={onSearchChange}
      />,
    )
    await click(trigger())
    await click(trigger())
    expect(onSearchChange).toHaveBeenCalledWith('')
  })

  it('keeps the selected label when the option is not in the current page', async () => {
    await render(
      <Select
        aria-label='remote'
        options={[]}
        selectedLabel='Remembered owner'
        value='missing'
      />,
    )
    expect(trigger().textContent).toContain('Remembered owner')
  })

  it('requests the next page when the list cannot scroll', async () => {
    const onLoadMore = vi.fn()
    await render(
      <Select
        aria-label='remote'
        options={options.slice(0, 1)}
        searchable
        searchValue=''
        hasMore
        onSearchChange={() => {}}
        onLoadMore={onLoadMore}
      />,
    )
    await click(trigger())
    await flush()
    expect(onLoadMore).toHaveBeenCalled()
  })

  it('does not request more pages while the next page failed', async () => {
    const onLoadMore = vi.fn()
    await render(
      <Select
        aria-label='remote'
        options={options.slice(0, 1)}
        searchable
        searchValue=''
        hasMore
        isError
        errorLabel='Options failed'
        onSearchChange={() => {}}
        onLoadMore={onLoadMore}
      />,
    )
    await click(trigger())
    await flush()
    expect(onLoadMore).not.toHaveBeenCalled()
  })

  it('moves tab focus from the dialog into the open select layer', async () => {
    await render(
      <Dialog open onClose={() => {}} title='Owner'>
        <button type='button'>Before</button>
        <Select
          aria-label='Remote'
          options={options}
          searchable
          searchValue=''
          onSearchChange={() => {}}
        />
      </Dialog>,
    )
    const selectTrigger = container.querySelector(
      'button[aria-label="Remote"]',
    ) as HTMLButtonElement
    await click(selectTrigger)
    // Wait for the deferred initial focus before handing focus back to the
    // dialog, so the assertion cannot be satisfied by that timer instead.
    await nextFrame()
    const dialogButtons = Array.from(container.querySelectorAll('button'))
    const lastDialog = dialogButtons[dialogButtons.length - 1] as HTMLElement
    expect(lastDialog).toBe(selectTrigger)
    lastDialog.focus()
    await act(async () => {
      document.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Tab' }),
      )
    })
    const layerInput = document.querySelector(
      '[data-select-layer] input',
    ) as HTMLInputElement
    expect(document.activeElement).toBe(layerInput)
  })

  it('moves shift+tab focus from the select layer back into the dialog', async () => {
    await render(
      <Dialog open onClose={() => {}} title='Owner'>
        <button type='button'>Before</button>
        <Select
          aria-label='Remote'
          options={options}
          searchable
          searchValue=''
          onSearchChange={() => {}}
        />
      </Dialog>,
    )
    const selectTrigger = container.querySelector(
      'button[aria-label="Remote"]',
    ) as HTMLButtonElement
    await click(selectTrigger)
    // Wait for the deferred initial focus before moving it, or that timer can
    // steal the focus back from the trigger during the assertion.
    await nextFrame()
    const layerInput = document.querySelector(
      '[data-select-layer] input',
    ) as HTMLInputElement
    layerInput.focus()
    await act(async () => {
      document.dispatchEvent(
        new KeyboardEvent('keydown', {
          bubbles: true,
          key: 'Tab',
          shiftKey: true,
        }),
      )
    })
    expect(document.activeElement).toBe(selectTrigger)
  })

  it('renders loading, empty, and error states', async () => {
    const onRetry = vi.fn()
    await render(
      <Select
        key='loading'
        aria-label='remote'
        options={[]}
        searchable
        searchValue=''
        loadingLabel='Loading options'
        onSearchChange={() => {}}
        isLoading
      />,
    )
    await click(trigger())
    expect(document.body.textContent).toContain('Loading options')

    await render(
      <Select
        key='empty'
        aria-label='remote'
        options={[]}
        searchable
        searchValue=''
        emptyLabel='Nothing here'
        onSearchChange={() => {}}
      />,
    )
    await click(trigger())
    expect(document.body.textContent).toContain('Nothing here')

    await render(
      <Select
        key='error'
        aria-label='remote'
        options={[]}
        searchable
        searchValue=''
        errorLabel='Options failed'
        retryLabel='Retry'
        onRetry={onRetry}
        onSearchChange={() => {}}
        isError
      />,
    )
    await click(trigger())
    const retry = Array.from(document.querySelectorAll('button')).find(
      (button) => button.textContent === 'Retry',
    )
    await click(retry as Element)
    expect(onRetry).toHaveBeenCalled()
  })
})

describe('Select keyboard navigation', () => {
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
    for (const layer of document.querySelectorAll('[data-select-layer]')) {
      layer.remove()
    }
  })

  async function render(element: ReactElement) {
    await act(async () => {
      root.render(element)
    })
    await flush()
  }

  function trigger() {
    return container.querySelector('button') as HTMLButtonElement
  }

  function panel() {
    return document.querySelector('[data-select-layer]') as HTMLElement | null
  }

  it('keeps an open panel visible when ArrowUp is pressed on the trigger', async () => {
    await render(<Select aria-label='plain' options={options} />)
    await click(trigger())
    // Let the deferred initial focus run before ArrowUp moves it.
    await nextFrame()
    expect(panel()).not.toBeNull()

    trigger().focus()
    await act(async () => {
      trigger().dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'ArrowUp' }),
      )
    })

    expect(trigger().getAttribute('aria-expanded')).toBe('true')
    expect(panel()?.style.visibility).not.toBe('hidden')
    expect(document.activeElement?.textContent).toContain('Gamma')
  })

  it('leaves Home and End to the search field but moves down into the list', async () => {
    await render(
      <Select
        aria-label='remote'
        options={options}
        searchable
        searchValue=''
        onSearchChange={() => {}}
      />,
    )
    await click(trigger())
    await nextFrame()
    const input = document.querySelector('input') as HTMLInputElement
    expect(document.activeElement).toBe(input)

    await act(async () => {
      input.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'Home' }),
      )
    })
    expect(document.activeElement).toBe(input)

    await act(async () => {
      input.dispatchEvent(
        new KeyboardEvent('keydown', { bubbles: true, key: 'ArrowDown' }),
      )
    })
    expect(document.activeElement?.textContent).toContain('Alpha')
  })
})
