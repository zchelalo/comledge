import type { MutableRefObject } from 'react'
import { useEffect, useRef } from 'react'
import type { ShellDrawer } from '@/components/templates/dashboard-layout/overlay-context'
import {
  focusRouteHeading,
  focusRouteRegion,
  isUsableOpener,
  visibleTrigger,
} from '@/components/templates/dashboard-layout/overlay-focus'

export function useDrawerFocusRestore({
  active,
  closeReasonRef,
  lastDrawerRef,
  openerRef,
}: {
  active: ShellDrawer | null
  closeReasonRef: MutableRefObject<'dismiss' | 'navigation' | null>
  lastDrawerRef: MutableRefObject<ShellDrawer | null>
  openerRef: MutableRefObject<HTMLElement | null>
}) {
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
  }, [active, closeReasonRef, lastDrawerRef, openerRef])
}
