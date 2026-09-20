import { describe, expect, it } from 'vitest'
import { userSchema } from '@/modules/user/domain/types'

const validUser = {
  id: '01995ac1-bbe4-7ef2-a3c1-f718f3682a01',
  email: 'admin@example.com',
  first_name: 'Admin',
  second_name: '',
  first_last_name: 'User',
  second_last_name: '',
  display_name: 'Admin User',
  created_at: '2026-09-19T10:00:00Z',
  updated_at: '2026-09-19T10:00:00Z',
}

describe('userSchema', () => {
  it('accepts the current-user API response', () => {
    expect(userSchema.parse(validUser)).toEqual(validUser)
  })

  it('rejects malformed email addresses', () => {
    expect(() => userSchema.parse({ ...validUser, email: 'invalid' })).toThrow()
  })
})
