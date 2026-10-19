import { describe, expect, it } from 'vitest'
import { passwordErrorMessageKey } from '@/modules/user/presentation/utils/profile-errors'
import { ApiError } from '@/shared/http/api-error'

function apiError(code: string) {
  return new ApiError({ code, message: 'error', status: 400 })
}

describe('passwordErrorMessageKey', () => {
  it('maps known password errors to translated keys', () => {
    expect(passwordErrorMessageKey(apiError('invalid_current_password'))).toBe(
      'profilePage.errors.invalidCurrentPassword',
    )
    expect(passwordErrorMessageKey(apiError('invalid_new_password'))).toBe(
      'profilePage.errors.invalidNewPassword',
    )
    expect(passwordErrorMessageKey(apiError('password_unchanged'))).toBe(
      'profilePage.errors.passwordUnchanged',
    )
  })

  it('falls back for unknown errors', () => {
    expect(passwordErrorMessageKey(new Error('boom'))).toBe(
      'profilePage.errors.requestFailed',
    )
    expect(passwordErrorMessageKey(apiError('unknown_error'))).toBe(
      'profilePage.errors.requestFailed',
    )
  })
})
