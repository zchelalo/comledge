import { CircleAlert, CircleCheck, Info, TriangleAlert, X } from 'lucide-react'
import { useCallback, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import styles from '@/app/providers/toast-provider.module.css'
import { Namespace } from '@/i18n/namespace'
import {
  APP_TOAST_EVENT,
  type ToastEventDetail,
  type ToastMessage,
  type ToastType,
} from '@/shared/utils/toast'

type ToastItem = ToastEventDetail & { id: number }

function icon(type: ToastType) {
  if (type === 'success') return <CircleCheck />
  if (type === 'warning') return <TriangleAlert />
  if (type === 'info') return <Info />
  return <CircleAlert />
}

function Message({ message }: { message: ToastMessage }) {
  return Array.isArray(message) ? (
    <ul>
      {message.map((item) => (
        <li key={item}>{item}</li>
      ))}
    </ul>
  ) : (
    message
  )
}

export function ToastProvider() {
  const { t } = useTranslation(Namespace.Common)
  const [toasts, setToasts] = useState<ToastItem[]>([])
  const id = useRef(0)
  const timers = useRef(new Map<number, number>())

  const dismiss = useCallback((toastId: number) => {
    const timer = timers.current.get(toastId)
    if (timer !== undefined) {
      window.clearTimeout(timer)
      timers.current.delete(toastId)
    }
    setToasts((current) => current.filter((toast) => toast.id !== toastId))
  }, [])

  useEffect(() => {
    const listener = (event: Event) => {
      const detail = (event as CustomEvent<ToastEventDetail>).detail
      const nextId = id.current++
      setToasts((current) => [...current, { ...detail, id: nextId }])
      const timer = window.setTimeout(
        () => dismiss(nextId),
        detail.duration ?? 5000,
      )
      timers.current.set(nextId, timer)
    }
    window.addEventListener(APP_TOAST_EVENT, listener)
    return () => {
      window.removeEventListener(APP_TOAST_EVENT, listener)
      for (const timer of timers.current.values()) {
        window.clearTimeout(timer)
      }
      timers.current.clear()
    }
  }, [dismiss])

  return (
    <div className={styles.root} aria-live='polite'>
      {toasts.map((toast) => (
        <div
          key={toast.id}
          className={`${styles.toast} ${styles[toast.type]}`}
          role={toast.type === 'error' ? 'alert' : 'status'}
        >
          {icon(toast.type)}
          <div className={styles.message}>
            <Message message={toast.message} />
          </div>
          <button
            type='button'
            className={styles.closeButton}
            onClick={() => dismiss(toast.id)}
            aria-label={t('close')}
          >
            <X />
          </button>
        </div>
      ))}
    </div>
  )
}
