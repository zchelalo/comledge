const MIN_PASSWORD_CHARACTERS = 12
const MAX_PASSWORD_BYTES = 72

export type PasswordLengthError = 'tooShort' | 'tooLong'

// Mirrors the API rule: at least 12 code points and at most 72 UTF-8 bytes,
// which is the bcrypt input limit. Counting UTF-16 units or characters alone
// would accept values the API rejects.
export function passwordLengthError(value: string): PasswordLengthError | null {
  if (Array.from(value).length < MIN_PASSWORD_CHARACTERS) return 'tooShort'
  if (new TextEncoder().encode(value).length > MAX_PASSWORD_BYTES)
    return 'tooLong'
  return null
}
