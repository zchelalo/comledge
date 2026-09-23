import { describe, expect, it } from 'vitest'
import { ApiError } from '@/shared/http/api-error'
import { roleErrorMessageKey } from './role-errors'

describe('roleErrorMessageKey', () => {
  it('maps role conflicts', () => {
    expect(
      roleErrorMessageKey(
        new ApiError({
          status: 409,
          code: 'persistence_conflict',
          message: 'conflict',
        }),
      ),
    ).toBe('roles.feedback.conflict')
  })

  it('falls back for unknown errors', () => {
    expect(roleErrorMessageKey(new Error('failed'))).toBe(
      'roles.feedback.requestFailed',
    )
  })
})
