export const APP_TOAST_EVENT = 'app-toast'
export type ToastType = 'success' | 'error' | 'warning' | 'info'
export type ToastMessage = string | string[]
export interface ToastEventDetail {
  duration?: number
  message: ToastMessage
  type: ToastType
}

function dispatchToast(
  message: ToastMessage,
  type: ToastType,
  duration = 5000,
) {
  if (typeof window === 'undefined') return
  const normalized = Array.isArray(message)
    ? message.map((item) => item.trim()).filter(Boolean)
    : message.trim()
  if (normalized.length === 0) return
  window.dispatchEvent(
    new CustomEvent<ToastEventDetail>(APP_TOAST_EVENT, {
      detail: { duration, message: normalized, type },
    }),
  )
}

export const toast = {
  success: (message: ToastMessage, duration?: number) =>
    dispatchToast(message, 'success', duration),
  error: (message: ToastMessage, duration?: number) =>
    dispatchToast(message, 'error', duration),
  warning: (message: ToastMessage, duration?: number) =>
    dispatchToast(message, 'warning', duration),
  info: (message: ToastMessage, duration?: number) =>
    dispatchToast(message, 'info', duration),
}
