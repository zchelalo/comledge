import { describe, expect, it } from 'vitest'
import { userErrorMessageKey } from '@/modules/user/presentation/utils/user-errors'
import { ApiError } from '@/shared/http/api-error'

describe('userErrorMessageKey', () => {
  it.each([
    ['email_taken', 'feedback.emailTaken'],
    ['email_belongs_to_deactivated_user', 'feedback.emailBelongsToInactive'],
    ['last_superadmin', 'feedback.lastSuperadmin'],
    ['cannot_deactivate_self', 'feedback.cannotDeactivateSelf'],
    ['cannot_rotate_own_password', 'feedback.cannotRotateOwnPassword'],
    [
      'system_admin_requires_superadmin',
      'feedback.systemAdminRequiresSuperadmin',
    ],
  ])('maps %s to %s', (code, expected) => {
    expect(
      userErrorMessageKey(new ApiError({ code, message: code, status: 409 })),
    ).toBe(expected)
  })

  it('falls back for unknown errors', () => {
    expect(userErrorMessageKey(new Error('failed'))).toBe(
      'feedback.requestFailed',
    )
  })
})
