import { ApiError } from '@/shared/http/api-error'

export function passwordErrorMessageKey(error: unknown) {
  if (!(error instanceof ApiError)) return 'profilePage.errors.requestFailed'

  switch (error.code) {
    case 'invalid_current_password':
      return 'profilePage.errors.invalidCurrentPassword'
    case 'invalid_new_password':
      return 'profilePage.errors.invalidNewPassword'
    case 'password_unchanged':
      return 'profilePage.errors.passwordUnchanged'
    default:
      return 'profilePage.errors.requestFailed'
  }
}
