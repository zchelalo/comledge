import type { ShellDrawer } from '@/components/templates/dashboard-layout/overlay-context'

export function isVisible(element: HTMLElement | null) {
  if (!element?.isConnected) return false
  const rect = element.getBoundingClientRect()
  return rect.width > 0 || rect.height > 0
}

export function isUsableOpener(element: HTMLElement | null) {
  if (
    !element ||
    element === document.body ||
    element === document.documentElement
  ) {
    return false
  }
  return isVisible(element)
}

export function visibleTrigger(drawer: ShellDrawer) {
  const triggers = Array.from(
    document.querySelectorAll<HTMLElement>(`[data-shell-trigger="${drawer}"]`),
  )
  return triggers.find(isVisible) ?? null
}

export function focusRouteRegion() {
  document
    .querySelector<HTMLElement>('[data-route-focus]')
    ?.focus({ preventScroll: true })
}

export function focusRouteHeading(): HTMLElement | null {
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
