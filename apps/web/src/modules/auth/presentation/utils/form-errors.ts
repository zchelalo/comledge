import type { FieldErrors, FieldValues } from 'react-hook-form'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'

function collect(value: unknown): string[] {
  if (!value || typeof value !== 'object') return []
  if ('message' in value && typeof value.message === 'string')
    return [value.message]
  return Object.values(value).flatMap(collect)
}

export function getErrorMessages(error: unknown, fallback: string) {
  return [
    error instanceof ApiError && error.message.trim()
      ? error.message
      : fallback,
  ]
}

export function getAuthenticationErrorMessages(
  _error: unknown,
  fallback: string,
) {
  return [fallback]
}

export function getFormErrorMessages<T extends FieldValues>(
  errors: FieldErrors<T>,
) {
  return [...new Set(collect(errors).filter(Boolean))]
}

export function showAuthErrors(messages: string[]) {
  if (messages.length > 0) toast.error(messages)
}
