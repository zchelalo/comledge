import { ApiError } from '@/shared/http/api-error'

// These rejections are safe to recover from: the create transaction rolls back
// the reservation, so no article was committed and a new key cannot duplicate
// one. `article_type_not_found`, `article_not_found`, and `forbidden` are
// deliberately excluded because a replay can also produce them.
const resettableCreateErrors = new Set([
  'invalid_slug',
  'invalid_title',
  'invalid_idempotency_key',
  'section_not_found',
  'article_level_not_found',
  // A taken slug — current or historical — is a definite write rejection: the
  // create transaction rolls back the reservation, so the person can correct the
  // slug and start a new attempt instead of retrying the same key.
  'slug_conflict',
])

export function isArticleFileNotReady(error: unknown) {
  return error instanceof ApiError && error.code === 'article_file_not_ready'
}

export function isArticleFileNotFound(error: unknown) {
  return error instanceof ApiError && error.code === 'article_file_not_found'
}

export function isIdempotencyConflict(error: unknown) {
  return error instanceof ApiError && error.code === 'idempotency_conflict'
}

export function isIdempotencyResultUnavailable(error: unknown) {
  return (
    error instanceof ApiError && error.code === 'idempotency_result_unavailable'
  )
}

export function canStartNewAttempt(error: unknown) {
  return error instanceof ApiError && resettableCreateErrors.has(error.code)
}

// A final rejection that leaves the outcome unresolved: permissions, visibility,
// or an unexpected conflict. Keep the attempt and offer a manual check.
export function isUnresolvedRejection(error: unknown) {
  return error instanceof ApiError && error.status >= 400 && error.status < 500
}
