import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/http/api-error'
import { catalogErrorMessageKey } from './catalog-errors'

describe('catalogErrorMessageKey', () => {
  it('maps conflicts for each catalog', () => {
    const error = new ApiError({
      code: 'persistence_conflict',
      message: 'conflict',
      status: 409,
    })
    expect(catalogErrorMessageKey(error, 'articleTypes')).toBe(
      'articleTypes.feedback.conflict',
    )
    expect(catalogErrorMessageKey(error, 'articleLevels')).toBe(
      'articleLevels.feedback.conflict',
    )
  })

  it('maps invalid catalog values', () => {
    const error = new ApiError({
      code: 'invalid_article_type_key',
      message: 'invalid',
      status: 400,
    })
    expect(catalogErrorMessageKey(error, 'articleTypes')).toBe(
      'articleTypes.feedback.invalid',
    )
  })
})
