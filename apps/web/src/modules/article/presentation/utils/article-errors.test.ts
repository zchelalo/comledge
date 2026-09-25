import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/http/api-error'
import { articleErrorMessageKey } from './article-errors'

describe('articleErrorMessageKey', () => {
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
  })

  it('falls back for unknown errors', () => {
    expect(articleErrorMessageKey(new Error('failed'))).toBe(
      'articles.feedback.requestFailed',
    )
  })
})
