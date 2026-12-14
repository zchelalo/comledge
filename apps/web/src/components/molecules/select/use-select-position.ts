import type { CSSProperties, RefObject } from 'react'
import { useLayoutEffect } from 'react'

const viewportPadding = 8
const menuGap = 4
const minPreferredHeight = 160
const maxMenuHeight = 240

export function useSelectPosition({
  open,
  panel,
  resetSearch,
  root,
  setOpen,
  setStyle,
  trigger,
}: {
  open: boolean
  panel: RefObject<HTMLDivElement | null>
  resetSearch: () => void
  root: RefObject<HTMLDivElement | null>
  setOpen: (open: boolean) => void
  setStyle: (style: CSSProperties) => void
  trigger: RefObject<HTMLButtonElement | null>
}) {
  useLayoutEffect(() => {
    if (!open) return

    const updatePosition = () => {
      const triggerRect = trigger.current?.getBoundingClientRect()
      const panelRect = panel.current?.getBoundingClientRect()
      if (!triggerRect || !panelRect) return

      const below =
        window.innerHeight - triggerRect.bottom - menuGap - viewportPadding
      const above = triggerRect.top - menuGap - viewportPadding
      const positionBelow = below >= minPreferredHeight || below >= above
      const availableHeight = Math.max(
        0,
        Math.min(maxMenuHeight, positionBelow ? below : above),
      )

      setStyle({
        bottom: positionBelow
          ? undefined
          : window.innerHeight - triggerRect.top + menuGap,
        left: triggerRect.left,
        maxHeight: availableHeight,
        top: positionBelow ? triggerRect.bottom + menuGap : undefined,
        visibility: 'visible',
        width: triggerRect.width,
      })
    }

    const closeOutside = (event: Event) => {
      const target = event.target as Node
      if (!root.current?.contains(target) && !panel.current?.contains(target)) {
        resetSearch()
        setOpen(false)
      }
    }
    const closeOnEscape = (event: globalThis.KeyboardEvent) => {
      if (event.key !== 'Escape') return
      // Runs in the capture phase so an open overlay (dialog, menu) does not
      // dismiss itself before this select handles the key.
      event.stopPropagation()
      resetSearch()
      setOpen(false)
      trigger.current?.focus()
    }

    updatePosition()
    window.addEventListener('resize', updatePosition)
    document.addEventListener('scroll', updatePosition, true)
    document.addEventListener('pointerdown', closeOutside)
    document.addEventListener('keydown', closeOnEscape, true)
    return () => {
      window.removeEventListener('resize', updatePosition)
      document.removeEventListener('scroll', updatePosition, true)
      document.removeEventListener('pointerdown', closeOutside)
      document.removeEventListener('keydown', closeOnEscape, true)
    }
  }, [open, resetSearch, panel, root, setOpen, setStyle, trigger])
}
