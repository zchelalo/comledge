import { MoreHorizontal } from 'lucide-react'
import {
  type CSSProperties,
  type ReactNode,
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
    const key = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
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
              onKeyDown={(event) => {
                if (event.key === 'Enter' || event.key === ' ') setOpen(false)
              }}
            >
              {children}
            </div>,
            document.body,
          )
        : null}
    </div>
  )
}
