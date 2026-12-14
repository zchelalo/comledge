import { useCallback, useRef } from 'react'
import { focusRouteHeading } from '@/components/templates/dashboard-layout/overlay-focus'

// A single drawer-close navigation. It is created when the drawer closes, then
// matched against the router's before/rendered events so focus only moves after
// the destination route is actually on screen.
export type NavigationFocusOp = {
  fallback: number | null
  id: number
  sourceHref: string
  started: boolean
  targetHref: string
}

export function useNavigationFocus() {
  const navigationOpRef = useRef<NavigationFocusOp | null>(null)
  const navigationOpCounterRef = useRef(0)
  const navigationFrameRef = useRef(0)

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

  return {
    clearNavigationOp,
    finishNavigationOp,
    navigationOpRef,
    scheduleNavigationFocus,
    startNavigationOp,
  }
}
