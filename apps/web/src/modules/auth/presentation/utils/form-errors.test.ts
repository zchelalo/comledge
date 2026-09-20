import { describe, expect, it } from 'vitest'
import { getAuthenticationErrorMessages } from '@/modules/auth/presentation/utils/form-errors'
import { ApiError } from '@/shared/http/api-error'

describe('getAuthenticationErrorMessages', () => {
  it('does not expose API credential details', () => {
    const error = new ApiError({
      code: 'invalid_credentials',
      message: 'account does not exist',
      status: 400,
    })

    expect(getAuthenticationErrorMessages(error, 'generic failure')).toEqual([
      'generic failure',
    ])
  })
})
