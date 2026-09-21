import { describe, expect, it } from 'vitest'
import {
  filterNavigation,
  isNavigationItemActive,
  navigationGroups,
} from '@/app/navigation'
import { Capability } from '@/modules/user/domain/capabilities'

describe('filterNavigation', () => {
  it('keeps only public authenticated navigation without capabilities', () => {
    const result = filterNavigation(navigationGroups, undefined)

    expect(result).toHaveLength(1)
    expect(result[0]?.items.map((item) => item.to)).toEqual(['/', '/articles'])
  })

  it('includes only administration items allowed by capabilities', () => {
    const result = filterNavigation(navigationGroups, [
      Capability.UserManage,
      Capability.SectionManage,
    ])

    expect(result[1]?.items.map((item) => item.to)).toEqual([
      '/users',
      '/sections',
    ])
  })
})

describe('isNavigationItemActive', () => {
  it('matches home exactly and nested module routes by prefix', () => {
    expect(isNavigationItemActive('/articles/example', '/articles')).toBe(true)
    expect(isNavigationItemActive('/articles', '/')).toBe(false)
    expect(isNavigationItemActive('/', '/')).toBe(true)
  })
})
