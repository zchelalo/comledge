import { CircleAlert, CircleCheck, Info, TriangleAlert, X } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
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

  useEffect(() => {
    const listener = (event: Event) => {
      const detail = (event as CustomEvent<ToastEventDetail>).detail
      const nextId = id.current++
      setToasts((current) => [...current, { ...detail, id: nextId }])
      window.setTimeout(
        () =>
          setToasts((current) =>
            current.filter((toast) => toast.id !== nextId),
          ),
        detail.duration ?? 5000,
      )
    }
    window.addEventListener(APP_TOAST_EVENT, listener)
    return () => window.removeEventListener(APP_TOAST_EVENT, listener)
  }, [])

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
            onClick={() =>
              setToasts((current) =>
                current.filter((item) => item.id !== toast.id),
              )
            }
            aria-label={t('close')}
          >
            <X />
          </button>
        </div>
      ))}
    </div>
  )
}
