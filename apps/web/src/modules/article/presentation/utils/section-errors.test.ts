import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/http/api-error'
import { sectionErrorMessageKey } from './section-errors'

describe('sectionErrorMessageKey', () => {
  it('maps hierarchy errors', () => {
    expect(
      sectionErrorMessageKey(
        new ApiError({
          status: 400,
          code: 'section_cycle',
          message: 'cycle',
        }),
      ),
    ).toBe('sections.feedback.cycle')
  })

  it('falls back for unknown errors', () => {
    expect(sectionErrorMessageKey(new Error('failed'))).toBe(
      'sections.feedback.requestFailed',
    )
  })
})
