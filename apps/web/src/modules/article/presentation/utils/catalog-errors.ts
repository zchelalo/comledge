import { ApiError } from '@/shared/http/api-error'

export function catalogErrorMessageKey(
  error: unknown,
  prefix: 'articleTypes' | 'articleLevels',
) {
  if (!(error instanceof ApiError)) return `${prefix}.feedback.requestFailed`
  if (error.code === 'persistence_conflict')
    return `${prefix}.feedback.conflict`
  if (
    error.code === 'article_type_not_found' ||
    error.code === 'article_level_not_found'
  ) {
    return `${prefix}.feedback.notFound`
  }
  if (error.code.startsWith('invalid_article_'))
    return `${prefix}.feedback.invalid`
  return `${prefix}.feedback.requestFailed`
}
