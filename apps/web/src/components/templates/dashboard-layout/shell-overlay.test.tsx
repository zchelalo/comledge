import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useShellOverlay } from '@/components/templates/dashboard-layout/overlay-context'
import { ShellOverlayProvider } from '@/components/templates/dashboard-layout/shell-overlay'

const mocks = vi.hoisted(() => {
  const listeners = new Map<string, Set<(event: unknown) => void>>()
  const router = {
    state: { location: { href: 'http://localhost/articles/start' } },
    subscribe: (event: string, listener: (event: unknown) => void) => {
      const set = listeners.get(event) ?? new Set()
      set.add(listener)
      listeners.set(event, set)
      return () => set.delete(listener)
    },
  }
  return {
    emit: (event: string, payload: unknown) => {
      listeners.get(event)?.forEach((listener) => {
        listener(payload)
      })
    },
    pathname: '/articles/start',
    router,
  }
})

vi.mock('@tanstack/react-router', () => ({
  useRouter: () => mocks.router,
  useRouterState: ({ select }: { select: (state: unknown) => unknown }) =>
    select({ location: { pathname: mocks.pathname } }),
}))

function Harness() {
  const { close, closeForNavigation, open } = useShellOverlay()
  return (
    <>
      <button data-testid='open' onClick={() => open('app')} type='button'>
        open
      </button>
      <button data-testid='navigate' onClick={closeForNavigation} type='button'>
        navigate
      </button>
      <button data-testid='dismiss' onClick={close} type='button'>
        dismiss
      </button>
      <button data-drawer-close='app' type='button'>
        close drawer
      </button>
      <section aria-label='main content' data-route-focus tabIndex={-1}>
        <h1>Old page</h1>
      </section>
    </>
  )
}

function rect(width = 100, height = 20): DOMRect {
  return {
    bottom: height,
    height,
    left: 0,
    right: width,
    top: 0,
    width,
    x: 0,
    y: 0,
    toJSON: () => ({}),
  } as DOMRect
}

describe('ShellOverlayProvider navigation focus', () => {
  let container: HTMLDivElement
  let root: Root

  beforeEach(() => {
    ;(
      globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
    ).IS_REACT_ACT_ENVIRONMENT = true
    vi.useFakeTimers({
      toFake: [
        'setTimeout',
        'clearTimeout',
        'requestAnimationFrame',
        'cancelAnimationFrame',
      ],
    })
    mocks.pathname = '/articles/start'
    window.matchMedia = vi.fn().mockImplementation(() => ({
      addEventListener: () => {},
      matches: false,
      removeEventListener: () => {},
    }))
    container = document.createElement('div')
    document.body.appendChild(container)
    root = createRoot(container)
    renderTree()
  })

  afterEach(() => {
    act(() => root.unmount())
    container.remove()
    vi.useRealTimers()
  })

  function renderTree() {
    act(() => {
      root.render(
        <ShellOverlayProvider>
          <Harness />
        </ShellOverlayProvider>,
      )
    })
  }

  function button(testId: string) {
    return container.querySelector(
      `[data-testid="${testId}"]`,
    ) as HTMLButtonElement
  }

  it('focuses the destination after a navigation longer than eight seconds', () => {
    act(() => button('open').click())
    act(() => vi.advanceTimersByTime(20))
    act(() => button('navigate').click())
    act(() => vi.advanceTimersByTime(20))

    // Provisional focus belongs to the named route region, not the old heading.
    expect(document.activeElement?.tagName).toBe('SECTION')

    act(() => {
      mocks.emit('onBeforeNavigate', {
        fromLocation: { href: 'http://localhost/articles/start' },
        toLocation: { href: 'http://localhost/articles/next' },
      })
      vi.advanceTimersByTime(9000)
    })
    expect(document.activeElement?.tagName).not.toBe('H1')

    const heading = container.querySelector('h1') as HTMLHeadingElement
    heading.textContent = 'New page'
    // jsdom has no layout, so give the heading a non-zero box.
    heading.getBoundingClientRect = () => rect()
    act(() => {
      mocks.emit('onRendered', {
        toLocation: { href: 'http://localhost/articles/next' },
      })
      vi.advanceTimersByTime(20)
    })

    expect(document.activeElement).toBe(heading)
  })

  it('restores focus to the opener when the provider re-renders before the frame', () => {
    const opener = button('open')
    opener.getBoundingClientRect = () => rect()

    act(() => {
      opener.focus()
      opener.click()
    })
    act(() => vi.advanceTimersByTime(20))
    expect(document.activeElement?.getAttribute('data-drawer-close')).toBe(
      'app',
    )

    act(() => button('dismiss').click())
    // A route update re-renders the provider before the scheduled frame runs.
    mocks.pathname = '/articles/other'
    renderTree()
    act(() => vi.advanceTimersByTime(20))

    expect(document.activeElement).toBe(opener)
  })

  it('keeps the provisional route focus when the provider re-renders before the frame', () => {
    act(() => button('open').click())
    act(() => vi.advanceTimersByTime(20))

    act(() => button('navigate').click())
    mocks.pathname = '/articles/next'
    renderTree()
    act(() => vi.advanceTimersByTime(20))

    expect(document.activeElement?.tagName).toBe('SECTION')
  })
})
