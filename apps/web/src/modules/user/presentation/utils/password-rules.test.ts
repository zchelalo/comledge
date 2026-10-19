import { describe, expect, it } from 'vitest'
import { passwordLengthError } from '@/modules/user/presentation/utils/password-rules'

describe('passwordLengthError', () => {
  it('rejects passwords below twelve code points', () => {
    expect(passwordLengthError('short')).toBe('tooShort')
    expect(passwordLengthError('😀'.repeat(8))).toBe('tooShort')
  })

  it('accepts ASCII and accented passwords within both limits', () => {
    expect(passwordLengthError('a'.repeat(12))).toBeNull()
    expect(passwordLengthError('á'.repeat(12))).toBeNull()
  })

  it('rejects passwords above seventy-two UTF-8 bytes', () => {
    expect(passwordLengthError('é'.repeat(40))).toBe('tooLong')
    expect(passwordLengthError('😀'.repeat(19))).toBe('tooLong')
  })

  it('accepts exactly seventy-two bytes', () => {
    expect(passwordLengthError('😀'.repeat(18))).toBeNull()
  })
})
