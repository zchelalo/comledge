import { X } from 'lucide-react'
import { type ReactNode, useEffect, useId, useRef } from 'react'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/components/molecules/dialog/dialog.module.css'

export function Dialog({
  children,
  description,
  dismissible = true,
  onClose,
  open,
  title,
}: {
  children: ReactNode
  description?: string
  dismissible?: boolean
  onClose: () => void
  open: boolean
  title: string
}) {
  const titleId = useId()
  const descriptionId = useId()
  const closeRef = useRef<HTMLButtonElement>(null)
  const dialogRef = useRef<HTMLElement>(null)

  useEffect(() => {
    if (!open) return
    const previous = document.activeElement as HTMLElement | null
    ;(closeRef.current ?? dialogRef.current)?.focus()
    const onKeyDown = (event: KeyboardEvent) => {
      if (dismissible && event.key === 'Escape') onClose()
      if (event.key !== 'Tab' || !dialogRef.current) return
      const focusable = Array.from(
        dialogRef.current.querySelectorAll<HTMLElement>(
          'button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href]',
        ),
      )
      if (focusable.length === 0) {
        event.preventDefault()
        dialogRef.current.focus()
        return
      }
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault()
        last?.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first?.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      previous?.focus()
    }
  }, [dismissible, onClose, open])

  if (!open) return null

  return (
    <div className={styles.overlay}>
      {dismissible ? (
        <button
          type='button'
          className={styles.backdrop}
          onClick={onClose}
          aria-label={title}
        />
      ) : (
        <div className={styles.backdrop} aria-hidden='true' />
      )}
      <section
        ref={dialogRef}
        tabIndex={-1}
        className={styles.dialog}
        role='dialog'
        aria-modal='true'
        aria-labelledby={titleId}
        aria-describedby={description ? descriptionId : undefined}
      >
        <header className={styles.header}>
          <div>
            <Title id={titleId} variant='h2' typographySize='extraLarge'>
              {title}
            </Title>
            {description ? (
              <Text id={descriptionId} className={styles.description}>
                {description}
              </Text>
            ) : null}
          </div>
          {dismissible ? (
            <button
              ref={closeRef}
              type='button'
              className={styles.close}
              onClick={onClose}
              aria-label={title}
            >
              <X />
            </button>
          ) : null}
        </header>
        {children}
      </section>
    </div>
  )
}
