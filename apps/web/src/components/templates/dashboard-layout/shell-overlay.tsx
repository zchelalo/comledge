import { useRouter, useRouterState } from '@tanstack/react-router'
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'

export type ShellDrawer = 'app' | 'sections'

// A single drawer-close navigation. It is created when the drawer closes, then
// matched against the router's before/rendered events so focus only moves after
// the destination route is actually on screen.
type NavigationFocusOp = {
  fallback: number | null
  id: number
  sourceHref: string
  started: boolean
  targetHref: string
}

type ShellOverlayValue = {
  active: ShellDrawer | null
  close: () => void
  closeForNavigation: () => void
  open: (drawer: ShellDrawer) => void
}

// A no-op default keeps isolated component tests working; the dashboard shell
// always supplies the real provider and its shared drawer state.
const ShellOverlayContext = createContext<ShellOverlayValue>({
  active: null,
  close: () => {},
  closeForNavigation: () => {},
  open: () => {},
})

const mobileQuery = '(max-width: 768px)'
const twoColumnQuery = '(min-width: 1100px)'
const openEdgeZone = 28
const swipeThreshold = 70
const horizontalRatio = 1.5

type SwipeIntent = 'app-close' | 'app-open' | 'sections-close' | 'sections-open'

const interactiveSelector =
  'a, button, input, select, textarea, [contenteditable]'
const formSelector = 'input, select, textarea, [contenteditable]'

export function useShellOverlay() {
  return useContext(ShellOverlayContext)
}

function elementOf(target: EventTarget | null) {
  if (target instanceof Element) return target
  if (target instanceof Node) return target.parentElement
  return null
}

function hasHorizontalScroller(element: Element | null) {
  let node: Element | null = element
  while (node) {
    const overflowX = window.getComputedStyle(node).overflowX
    if (
      (overflowX === 'auto' || overflowX === 'scroll') &&
      node.scrollWidth > node.clientWidth + 1
    ) {
      return true
    }
    node = node.parentElement
  }
  return false
}

// Complements the explicit buttons: edge-initiated drags open a drawer, and
// drags that begin inside an open drawer close it. It never calls
// preventDefault, so scrolling, text selection, and the system back gesture
// keep working.
function useEdgeSwipe({
  active,
  close,
  open,
  sectionsEnabled,
}: {
  active: ShellDrawer | null
  close: () => void
  open: (drawer: ShellDrawer) => void
  sectionsEnabled: boolean
}) {
  useEffect(() => {
    const media = window.matchMedia(mobileQuery)
    let startX = 0
    let startY = 0
    let lastX = 0
    let lastY = 0
    let intent: SwipeIntent | null = null
    let tracking = false
    let trackedIdentifier: number | null = null

    const reset = () => {
      tracking = false
      intent = null
      trackedIdentifier = null
    }

    const resolveIntent = (
      target: EventTarget | null,
      clientX: number,
    ): SwipeIntent | null => {
      const element = elementOf(target)
      if (active === 'app') {
        if (
          element?.closest('[data-shell-drawer="app"]') &&
          !element.closest(formSelector) &&
          !hasHorizontalScroller(element)
        ) {
          return 'app-close'
        }
        return null
      }
      if (active === 'sections') {
        if (
          element?.closest('[data-shell-drawer="sections"]') &&
          !element.closest(formSelector) &&
          !hasHorizontalScroller(element)
        ) {
          return 'sections-close'
        }
        return null
      }
      if (element?.closest(interactiveSelector)) return null
      if (hasHorizontalScroller(element)) return null
      if (clientX <= openEdgeZone) return 'app-open'
      if (sectionsEnabled && clientX >= window.innerWidth - openEdgeZone) {
        return 'sections-open'
      }
      return null
    }

    const onStart = (event: TouchEvent) => {
      if (!media.matches) return
      // A second finger cancels the gesture instead of starting or finishing it.
      if (event.touches.length !== 1) {
        reset()
        return
      }
      const touch = event.touches[0]
      startX = touch.clientX
      startY = touch.clientY
      lastX = startX
      lastY = startY
      trackedIdentifier = touch.identifier
      tracking = true
      intent = resolveIntent(event.target, startX)
    }

    // The outcome is decided on release, so a vertical scroll or a second
    // finger cancels instead of flickering a drawer open mid-drag.
    const onMove = (event: TouchEvent) => {
      if (!tracking) return
      if (event.touches.length !== 1) {
        reset()
        return
      }
      const touch = event.touches[0]
      if (touch.identifier !== trackedIdentifier) {
        reset()
        return
      }
      lastX = touch.clientX
      lastY = touch.clientY
    }

    const onEnd = (event: TouchEvent) => {
      if (!tracking || !intent || event.touches.length !== 0) {
        reset()
        return
      }
      const changed = Array.from(event.changedTouches)
      // Only the finger that started the gesture may finish it.
      if (changed.length > 1) {
        reset()
        return
      }
      const touch = changed[0]
      if (touch && touch.identifier !== trackedIdentifier) {
        reset()
        return
      }
      const endX = touch ? touch.clientX : lastX
      const endY = touch ? touch.clientY : lastY
      const deltaX = endX - startX
      const deltaY = endY - startY
      const horizontal = Math.abs(deltaX) >= horizontalRatio * Math.abs(deltaY)
      if (horizontal && Math.abs(deltaX) >= swipeThreshold) {
        if (intent === 'app-open' && deltaX > 0) {
          open('app')
        } else if (intent === 'sections-open' && deltaX < 0) {
          open('sections')
        } else if (intent === 'app-close' && deltaX < 0) {
          close()
        } else if (intent === 'sections-close' && deltaX > 0) {
          close()
        }
      }
      reset()
    }

    document.addEventListener('touchstart', onStart, { passive: true })
    document.addEventListener('touchmove', onMove, { passive: true })
    document.addEventListener('touchend', onEnd, { passive: true })
    document.addEventListener('touchcancel', reset, { passive: true })
    return () => {
      document.removeEventListener('touchstart', onStart)
      document.removeEventListener('touchmove', onMove)
      document.removeEventListener('touchend', onEnd)
      document.removeEventListener('touchcancel', reset)
    }
  }, [active, close, open, sectionsEnabled])
}

function isVisible(element: HTMLElement | null) {
  if (!element?.isConnected) return false
  const rect = element.getBoundingClientRect()
  return rect.width > 0 || rect.height > 0
}

function isUsableOpener(element: HTMLElement | null) {
  if (
    !element ||
    element === document.body ||
    element === document.documentElement
  ) {
    return false
  }
  return isVisible(element)
}

function visibleTrigger(drawer: ShellDrawer) {
  const triggers = Array.from(
    document.querySelectorAll<HTMLElement>(`[data-shell-trigger="${drawer}"]`),
  )
  return triggers.find(isVisible) ?? null
}

function focusRouteRegion() {
  document
    .querySelector<HTMLElement>('[data-route-focus]')
    ?.focus({ preventScroll: true })
}

function focusRouteHeading(): HTMLElement | null {
  const route = document.querySelector<HTMLElement>('[data-route-focus]')
  if (!route) return null
  const heading = Array.from(route.querySelectorAll<HTMLElement>('h1')).find(
    (element) => isVisible(element) && !element.closest('[inert]'),
  )
  const target = heading ?? route
  if (heading && !heading.hasAttribute('tabindex')) {
    heading.setAttribute('tabindex', '-1')
  }
  target.focus({ preventScroll: true })
  return document.activeElement === target ? target : null
}

export function ShellOverlayProvider({ children }: { children: ReactNode }) {
  const [active, setActive] = useState<ShellDrawer | null>(null)
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const sectionsEnabled = pathname.startsWith('/articles')
  const openerRef = useRef<HTMLElement | null>(null)
  const lastDrawerRef = useRef<ShellDrawer | null>(null)
  const router = useRouter()
  const activeRef = useRef<ShellDrawer | null>(active)
  activeRef.current = active
  const closeReasonRef = useRef<'dismiss' | 'navigation' | null>(null)
  const navigationOpRef = useRef<NavigationFocusOp | null>(null)
  const navigationOpCounterRef = useRef(0)
  const navigationFrameRef = useRef(0)
  const pathnameRef = useRef(pathname)
  pathnameRef.current = pathname
  const previousPathnameRef = useRef(pathname)

  const clearNavigationOp = useCallback(() => {
    const op = navigationOpRef.current
    if (!op) return
    if (op.fallback !== null) window.clearTimeout(op.fallback)
    cancelAnimationFrame(navigationFrameRef.current)
    navigationOpRef.current = null
  }, [])

  const startNavigationOp = useCallback(
    (sourceHref: string) => {
      clearNavigationOp()
      const op: NavigationFocusOp = {
        fallback: null,
        id: navigationOpCounterRef.current + 1,
        sourceHref,
        started: false,
        targetHref: '',
      }
      navigationOpCounterRef.current = op.id
      navigationOpRef.current = op
      return op
    },
    [clearNavigationOp],
  )

  const finishNavigationOp = useCallback(() => {
    const op = navigationOpRef.current
    if (!op) return
    if (op.fallback !== null) window.clearTimeout(op.fallback)
    navigationOpRef.current = null
    window.scrollTo(0, 0)
    const content = document.querySelector<HTMLElement>(
      '[data-dashboard-content]',
    )
    if (content) content.scrollTop = 0
    focusRouteHeading()
  }, [])

  const scheduleNavigationFocus = useCallback(() => {
    const op = navigationOpRef.current
    if (!op) return
    cancelAnimationFrame(navigationFrameRef.current)
    navigationFrameRef.current = requestAnimationFrame(() => {
      if (navigationOpRef.current?.id !== op.id) return
      finishNavigationOp()
    })
  }, [finishNavigationOp])

  const open = useCallback(
    (drawer: ShellDrawer) => {
      openerRef.current =
        document.activeElement instanceof HTMLElement
          ? document.activeElement
          : null
      lastDrawerRef.current = drawer
      closeReasonRef.current = null
      clearNavigationOp()
      setActive(drawer)
    },
    [clearNavigationOp],
  )

  const close = useCallback(() => {
    closeReasonRef.current = 'dismiss'
    setActive(null)
  }, [])

  const closeForNavigation = useCallback(() => {
    // Desktop sidebar links call this too; without an open drawer it must be a
    // no-op so normal navigation keeps its own scroll and focus behavior.
    if (!activeRef.current) return
    closeReasonRef.current = 'navigation'
    const op = startNavigationOp(router.state.location.href)
    // If no navigation starts, this was a same-URL link or a cancelled click:
    // release the op without forcing scroll and return focus to the trigger.
    op.fallback = window.setTimeout(() => {
      if (navigationOpRef.current?.id !== op.id || op.started) return
      clearNavigationOp()
      const trigger = lastDrawerRef.current
        ? visibleTrigger(lastDrawerRef.current)
        : null
      trigger?.focus({ preventScroll: true })
    }, 350)
    setActive(null)
  }, [clearNavigationOp, router, startNavigationOp])

  // A route change while a drawer is open is always a navigation close, even if
  // the caller forgot to mark it before navigating.
  useEffect(() => {
    const previousPathname = previousPathnameRef.current
    const changed = previousPathname !== pathname
    previousPathnameRef.current = pathname
    if (!changed || !active) return
    closeReasonRef.current = 'navigation'
    setActive(null)
    if (!navigationOpRef.current) {
      const op = startNavigationOp(previousPathname)
      op.started = true
      op.targetHref = window.location.href
      scheduleNavigationFocus()
    }
  }, [active, pathname, scheduleNavigationFocus, startNavigationOp])

  // Move focus into the drawer, or restore it to a predictable place on close.
  const wasActiveRef = useRef(false)
  useEffect(() => {
    if (active) {
      wasActiveRef.current = true
      const frame = requestAnimationFrame(() => {
        document
          .querySelector<HTMLElement>(`[data-drawer-close="${active}"]`)
          ?.focus({ preventScroll: true })
      })
      return () => cancelAnimationFrame(frame)
    }
    if (!wasActiveRef.current) return
    wasActiveRef.current = false
    const reason = closeReasonRef.current
    const opener = openerRef.current
    const drawer = lastDrawerRef.current
    openerRef.current = null
    closeReasonRef.current = null
    const frame = requestAnimationFrame(() => {
      if (reason === 'navigation') {
        // Keep focus in the visible route while the destination renders; the
        // router event moves it to the new heading once that page is present.
        focusRouteRegion()
        return
      }
      if (isUsableOpener(opener)) {
        opener?.focus({ preventScroll: true })
        return
      }
      const trigger = drawer ? visibleTrigger(drawer) : null
      if (trigger) {
        trigger.focus({ preventScroll: true })
        return
      }
      focusRouteHeading()
    })
    return () => cancelAnimationFrame(frame)
  }, [active])

  // Focus the destination only after the router has rendered the route the
  // drawer navigation opened; the previous page's heading must never be treated
  // as the destination.
  useEffect(() => {
    const unsubscribeBefore = router.subscribe('onBeforeNavigate', (event) => {
      let op = navigationOpRef.current
      if (op?.started && event.toLocation.href !== op.targetHref) {
        // A new navigation replaced the pending one: never let the old route
        // steal focus when it eventually renders.
        clearNavigationOp()
        op = null
      }
      if (!op) {
        if (!activeRef.current) return
        closeReasonRef.current = 'navigation'
        op = startNavigationOp(
          event.fromLocation?.href ?? router.state.location.href,
        )
        setActive(null)
      }
      if (op.started || event.toLocation.href === op.sourceHref) return
      op.started = true
      op.targetHref = event.toLocation.href
      if (op.fallback !== null) {
        window.clearTimeout(op.fallback)
        op.fallback = null
      }
    })
    const unsubscribeRendered = router.subscribe('onRendered', (event) => {
      const op = navigationOpRef.current
      if (!op?.started) return
      if (event.toLocation.href !== op.targetHref) return
      scheduleNavigationFocus()
    })
    return () => {
      unsubscribeBefore()
      unsubscribeRendered()
      clearNavigationOp()
    }
  }, [clearNavigationOp, router, scheduleNavigationFocus, startNavigationOp])

  // Escape closes; Tab stays inside the open drawer, including portaled selects.
  useEffect(() => {
    if (!active) return
    const selector =
      'a[href], button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), [tabindex]:not([tabindex="-1"])'
    const layerSelector = [
      '[data-select-layer] a[href]',
      '[data-select-layer] button:not(:disabled)',
      '[data-select-layer] input:not(:disabled)',
      '[data-select-layer] select:not(:disabled)',
      '[data-select-layer] textarea:not(:disabled)',
    ].join(', ')
    const mobile = window.matchMedia(mobileQuery)
    const twoColumn = window.matchMedia(twoColumnQuery)
    const onBreakpoint = () => {
      if (!mobile.matches || twoColumn.matches) close()
    }
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        event.preventDefault()
        close()
        return
      }
      if (event.key !== 'Tab') return
      const container = document.querySelector<HTMLElement>(
        `[data-shell-drawer="${active}"]`,
      )
      if (!container) return
      const inside = Array.from(
        container.querySelectorAll<HTMLElement>(selector),
      )
      const layer = Array.from(
        document.querySelectorAll<HTMLElement>(layerSelector),
      )
      const focusable = [...inside, ...layer]
      if (focusable.length === 0) {
        event.preventDefault()
        container.focus()
        return
      }
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      const current = document.activeElement as HTMLElement | null
      const insideList = current ? focusable.includes(current) : false
      if (event.shiftKey && (!insideList || current === first)) {
        event.preventDefault()
        last.focus()
      } else if (!event.shiftKey && (!insideList || current === last)) {
        event.preventDefault()
        first.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    mobile.addEventListener('change', onBreakpoint)
    twoColumn.addEventListener('change', onBreakpoint)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      mobile.removeEventListener('change', onBreakpoint)
      twoColumn.removeEventListener('change', onBreakpoint)
    }
  }, [active, close])

  // Freeze the page behind a drawer so the article cannot scroll underneath it.
  useEffect(() => {
    if (!active) return
    const body = document.body
    const content = document.querySelector<HTMLElement>(
      '[data-dashboard-content]',
    )
    const bodyOverflow = body.style.overflow
    const contentOverflow = content?.style.overflow ?? ''
    const scrollY = window.scrollY
    const contentScroll = content?.scrollTop ?? 0
    body.style.overflow = 'hidden'
    if (content) content.style.overflow = 'hidden'
    return () => {
      body.style.overflow = bodyOverflow
      if (content) {
        content.style.overflow = contentOverflow
        content.scrollTop = contentScroll
      }
      // A navigation scrolls to the top only once its destination renders; a
      // cancelled or same-URL close must keep the reader's position.
      if (window.scrollY !== scrollY) window.scrollTo(0, scrollY)
    }
  }, [active])

  useEdgeSwipe({ active, close, open, sectionsEnabled })

  const value = useMemo(
    () => ({ active, close, closeForNavigation, open }),
    [active, close, closeForNavigation, open],
  )
  return (
    <ShellOverlayContext.Provider value={value}>
      {children}
    </ShellOverlayContext.Provider>
  )
}
