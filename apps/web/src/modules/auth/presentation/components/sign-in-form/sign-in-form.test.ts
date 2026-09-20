import { describe, expect, it } from 'vitest'
import { safeRedirect } from '@/modules/auth/presentation/components/sign-in-form'

describe('safeRedirect', () => {
  it('accepts local paths', () => {
    expect(safeRedirect('/articles')).toBe('/articles')
  })

  it('rejects protocol-relative and external destinations', () => {
    expect(safeRedirect('//example.com')).toBe('/')
    expect(safeRedirect('https://example.com')).toBe('/')
  })
})
