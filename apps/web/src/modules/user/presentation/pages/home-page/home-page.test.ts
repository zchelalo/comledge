import { describe, expect, it } from 'vitest'
import { getUserDisplayName } from '@/modules/user/presentation/pages/home-page'

describe('getUserDisplayName', () => {
  it('uses the display name when present', () => {
    expect(
      getUserDisplayName({
        displayName: 'Ada Lovelace',
        email: 'ada@example.com',
      }),
    ).toBe('Ada Lovelace')
  })

  it('falls back to email when the display name is blank', () => {
    expect(
      getUserDisplayName({
        displayName: '   ',
        email: 'admin@example.com',
      }),
    ).toBe('admin@example.com')
  })
})
