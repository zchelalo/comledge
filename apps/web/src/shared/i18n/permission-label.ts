import type { TFunction } from 'i18next'

export function permissionLabel(t: TFunction, key: string, fallback?: string) {
  const translationKey = `permissions.${key.replaceAll('.', '_')}`
  const translated = t(translationKey, { defaultValue: '' })
  return translated || fallback || key
}
