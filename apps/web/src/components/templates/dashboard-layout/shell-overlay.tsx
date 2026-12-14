import { useRouter, useRouterState } from '@tanstack/react-router'
import {
  type ReactNode,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import {
  mobileQuery,
  twoColumnQuery,
} from '@/components/templates/dashboard-layout/overlay-constants'
import {
  type ShellDrawer,
  ShellOverlayContext,
} from '@/components/templates/dashboard-layout/overlay-context'
import { visibleTrigger } from '@/components/templates/dashboard-layout/overlay-focus'
import { useDrawerFocusRestore } from '@/components/templates/dashboard-layout/use-drawer-focus-restore'
import { useEdgeSwipe } from '@/components/templates/dashboard-layout/use-edge-swipe'
import { useNavigationFocus } from '@/components/templates/dashboard-layout/use-navigation-focus'

export function ShellOverlayProvider({
  children,
  sectionsEnabled = false,
}: {
  children: ReactNode
  sectionsEnabled?: boolean
}) {
  const [active, setActive] = useState<ShellDrawer | null>(null)
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const openerRef = useRef<HTMLElement | null>(null)
  const lastDrawerRef = useRef<ShellDrawer | null>(null)
  const router = useRouter()
  const activeRef = useRef<ShellDrawer | null>(active)
  activeRef.current = active
  const closeReasonRef = useRef<'dismiss' | 'navigation' | null>(null)
  const pathnameRef = useRef(pathname)
  pathnameRef.current = pathname
  const previousPathnameRef = useRef(pathname)

  const {
    clearNavigationOp,
    navigationOpRef,
    scheduleNavigationFocus,
    startNavigationOp,
  } = useNavigationFocus()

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
  }, [clearNavigationOp, router, startNavigationOp, navigationOpRef])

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
  }, [
    active,
    pathname,
    scheduleNavigationFocus,
    startNavigationOp,
    navigationOpRef,
  ])

  useDrawerFocusRestore({
    active,
    closeReasonRef,
    lastDrawerRef,
    openerRef,
  })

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
  }, [
    clearNavigationOp,
    router,
    scheduleNavigationFocus,
    startNavigationOp,
    navigationOpRef,
  ])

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
