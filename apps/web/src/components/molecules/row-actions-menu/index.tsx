import { MoreHorizontal } from 'lucide-react'
import {
  type CSSProperties,
  type KeyboardEvent,
  type ReactNode,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from 'react'
import { createPortal } from 'react-dom'
import styles from '@/components/molecules/row-actions-menu/row-actions-menu.module.css'

export function RowActionsMenu({
  children,
  label,
}: {
  children: ReactNode
  label: string
}) {
  const [open, setOpen] = useState(false)
  const root = useRef<HTMLDivElement>(null)
  const menu = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const [menuStyle, setMenuStyle] = useState<CSSProperties>()

  const menuItems = useCallback(() => {
    const element = menu.current
    if (!element) return []
    return Array.from(
      element.querySelectorAll<HTMLButtonElement>('button:not(:disabled)'),
    )
  }, [])

  const moveFocus = (current: HTMLElement | null, delta: number) => {
    const items = menuItems()
    if (items.length === 0) return
    const index = current ? items.indexOf(current as HTMLButtonElement) : -1
    if (index === -1) {
      items[delta > 0 ? 0 : items.length - 1]?.focus()
      return
    }
    const next = Math.min(items.length - 1, Math.max(0, index + delta))
    items[next]?.focus()
  }

  useLayoutEffect(() => {
    if (!open) return
    const updatePosition = () => {
      const triggerRect = trigger.current?.getBoundingClientRect()
      const menuRect = menu.current?.getBoundingClientRect()
      if (!triggerRect || !menuRect) return

      const gap = 4
      const top =
        triggerRect.bottom + menuRect.height + gap > window.innerHeight
          ? Math.max(8, triggerRect.top - menuRect.height - gap)
          : triggerRect.bottom + gap
      const right = Math.max(8, window.innerWidth - triggerRect.right)
      setMenuStyle({ right, top, visibility: 'visible' })
    }
    const close = (event: Event) => {
      const target = event.target as Node
      if (!root.current?.contains(target) && !menu.current?.contains(target)) {
        setOpen(false)
      }
    }
    const key = (event: globalThis.KeyboardEvent) => {
      if (event.key !== 'Escape') return
      setOpen(false)
      trigger.current?.focus()
    }
    updatePosition()
    window.addEventListener('resize', updatePosition)
    document.addEventListener('scroll', updatePosition, true)
    document.addEventListener('pointerdown', close)
    document.addEventListener('keydown', key)
    return () => {
      window.removeEventListener('resize', updatePosition)
      document.removeEventListener('scroll', updatePosition, true)
      document.removeEventListener('pointerdown', close)
      document.removeEventListener('keydown', key)
    }
  }, [open])

  useEffect(() => {
    if (!open) return
    // The panel starts hidden until its position is measured, and a hidden
    // element cannot take focus. Defer past that commit so the visible style is
    // applied before moving focus.
    const timer = window.setTimeout(() => menuItems()[0]?.focus(), 0)
    return () => window.clearTimeout(timer)
  }, [menuItems, open])

  const handleMenuKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const target = event.target
    const current =
      target instanceof HTMLElement
        ? target.closest<HTMLButtonElement>('button')
        : null
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      moveFocus(current, 1)
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      moveFocus(current, -1)
      return
    }
    if (event.key === 'Home') {
      event.preventDefault()
      moveFocus(null, 1)
      return
    }
    if (event.key === 'End') {
      event.preventDefault()
      moveFocus(null, -1)
    }
  }

  return (
    <div ref={root} className={styles.root}>
      <button
        ref={trigger}
        type='button'
        className={styles.trigger}
        onClick={() => {
          if (!open) setMenuStyle({ visibility: 'hidden' })
          setOpen((value) => !value)
        }}
        onKeyDown={(event) => {
          if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return
          event.preventDefault()
          if (!open) setMenuStyle({ visibility: 'hidden' })
          setOpen(true)
        }}
        aria-label={label}
        aria-expanded={open}
        aria-haspopup='menu'
      >
        <MoreHorizontal />
      </button>
      {open
        ? createPortal(
            <div
              ref={menu}
              className={styles.menu}
              role='menu'
              style={menuStyle}
              onClick={() => setOpen(false)}
              onKeyDown={handleMenuKeyDown}
            >
              {children}
            </div>,
            document.body,
          )
        : null}
    </div>
  )
}
