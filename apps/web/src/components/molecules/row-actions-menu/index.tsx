import { MoreHorizontal } from 'lucide-react'
import { type ReactNode, useEffect, useRef, useState } from 'react'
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

  useEffect(() => {
    if (!open) return
    const close = (event: Event) => {
      if (!root.current?.contains(event.target as Node)) setOpen(false)
    }
    const key = (event: KeyboardEvent) => {
      if (event.key === 'Escape') setOpen(false)
    }
    document.addEventListener('pointerdown', close)
    document.addEventListener('keydown', key)
    return () => {
      document.removeEventListener('pointerdown', close)
      document.removeEventListener('keydown', key)
    }
  }, [open])

  return (
    <div ref={root} className={styles.root}>
      <button
        type='button'
        className={styles.trigger}
        onClick={() => setOpen((value) => !value)}
        aria-label={label}
        aria-expanded={open}
        aria-haspopup='menu'
      >
        <MoreHorizontal />
      </button>
      {open ? (
        <div
          className={styles.menu}
          role='menu'
          onClick={() => setOpen(false)}
          onKeyDown={(event) => {
            if (event.key === 'Enter' || event.key === ' ') setOpen(false)
          }}
        >
          {children}
        </div>
      ) : null}
    </div>
  )
}
