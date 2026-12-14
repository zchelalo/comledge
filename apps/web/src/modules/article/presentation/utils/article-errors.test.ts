import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/http/api-error'
import { articleErrorMessageKey } from './article-errors'

describe('articleErrorMessageKey', () => {
  it('maps upload failures raised by the storage layer', () => {
    expect(
      articleErrorMessageKey(
        new ApiError({ status: 0, code: 'upload_failed', message: 'failed' }),
      ),
    ).toBe('articles.resources.files.storageUploadFailed')
    expect(
      articleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'unresolved_images',
          message: 'unresolved',
        }),
      ),
    ).toBe('articles.feedback.unresolvedImages')
  })

  it('maps actionable API errors', () => {
    expect(
      articleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'persistence_conflict',
          message: 'conflict',
        }),
      ),
    ).toBe('articles.feedback.conflict')
    expect(
      articleErrorMessageKey(
        new ApiError({ status: 403, code: 'forbidden', message: 'forbidden' }),
      ),
    ).toBe('articles.feedback.forbidden')
    expect(
      articleErrorMessageKey(
        new ApiError({ status: 400, code: 'invalid_slug', message: 'invalid' }),
      ),
    ).toBe('articles.feedback.invalid')
    expect(
      articleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'version_not_publishable',
          message: 'empty',
        }),
      ),
    ).toBe('articles.feedback.emptyPublish')
    expect(
      articleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'publish_not_confirmed',
          message: 'mismatch',
        }),
      ),
    ).toBe('articles.feedback.notConfirmed')
    expect(
      articleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'version_conflict',
          message: 'stale',
        }),
      ),
    ).toBe('articles.feedback.versionConflict')
  })

  it('falls back for unknown errors', () => {
    expect(articleErrorMessageKey(new Error('failed'))).toBe(
      'articles.feedback.requestFailed',
    )
  })
})
