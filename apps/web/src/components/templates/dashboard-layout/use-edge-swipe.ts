import { useEffect } from 'react'
import type { ShellDrawer } from '@/components/templates/dashboard-layout/overlay-context'

const mobileQuery = '(max-width: 768px)'
const openEdgeZone = 28
const swipeThreshold = 70
const horizontalRatio = 1.5

type SwipeIntent = 'app-close' | 'app-open' | 'sections-close' | 'sections-open'

const interactiveSelector =
  'a, button, input, select, textarea, [contenteditable]'
const formSelector = 'input, select, textarea, [contenteditable]'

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

export { useEdgeSwipe }
