import { X } from 'lucide-react'
import { type ReactNode, useEffect, useId, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/components/molecules/dialog/dialog.module.css'
import { Namespace } from '@/i18n/namespace'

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
  const { t } = useTranslation(Namespace.Common)
  const closeRef = useRef<HTMLButtonElement>(null)
  const dialogRef = useRef<HTMLElement>(null)
  // Keep the latest callbacks without making the focus trap depend on them.
  // Otherwise every keystroke that re-creates onClose would re-run the effect
  // and steal focus back to the close button.
  const onCloseRef = useRef(onClose)
  const dismissibleRef = useRef(dismissible)
  useEffect(() => {
    onCloseRef.current = onClose
    dismissibleRef.current = dismissible
  }, [dismissible, onClose])

  useEffect(() => {
    if (!open) return
    const previous = document.activeElement as HTMLElement | null
    ;(closeRef.current ?? dialogRef.current)?.focus()
    const onKeyDown = (event: KeyboardEvent) => {
      if (dismissibleRef.current && event.key === 'Escape') onCloseRef.current()
      if (event.key !== 'Tab' || !dialogRef.current) return
      const selector =
        'button:not(:disabled), input:not(:disabled), select:not(:disabled), textarea:not(:disabled), a[href]'
      const layerSelector = [
        '[data-select-layer] button:not(:disabled)',
        '[data-select-layer] input:not(:disabled)',
        '[data-select-layer] select:not(:disabled)',
        '[data-select-layer] textarea:not(:disabled)',
        '[data-select-layer] a[href]',
      ].join(', ')
      const dialogFocusable = Array.from(
        dialogRef.current.querySelectorAll<HTMLElement>(selector),
      )
      const layerFocusable = Array.from(
        document.querySelectorAll<HTMLElement>(layerSelector),
      )
      const focusable = [...dialogFocusable, ...layerFocusable]
      if (focusable.length === 0) {
        event.preventDefault()
        dialogRef.current.focus()
        return
      }
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      const lastDialog = dialogFocusable[dialogFocusable.length - 1]
      const firstLayer = layerFocusable[0]
      const active = document.activeElement
      if (event.shiftKey && active === first) {
        event.preventDefault()
        last?.focus()
      } else if (!event.shiftKey && active === last) {
        event.preventDefault()
        first?.focus()
      } else if (
        !event.shiftKey &&
        lastDialog &&
        firstLayer &&
        active === lastDialog
      ) {
        // The select layer is portaled to the body, so page controls may sit
        // between the dialog and the layer in DOM order. Move focus across the
        // boundary explicitly instead of letting the browser skip outside.
        event.preventDefault()
        firstLayer.focus()
      } else if (
        event.shiftKey &&
        firstLayer &&
        lastDialog &&
        active === firstLayer
      ) {
        event.preventDefault()
        lastDialog.focus()
      }
    }
    document.addEventListener('keydown', onKeyDown)
    return () => {
      document.removeEventListener('keydown', onKeyDown)
      previous?.focus()
    }
  }, [open])

  if (!open) return null

  return (
    <div className={styles.overlay}>
      {dismissible ? (
        // Pointer-only dismissal: it stays out of the tab order so keyboard
        // users reach the labelled close button inside the dialog.
        <div
          className={styles.backdrop}
          onClick={onClose}
          aria-hidden='true'
          data-dialog-backdrop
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
              aria-label={t('close')}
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
