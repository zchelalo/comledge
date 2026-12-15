import { describe, expect, it } from 'vitest'
import {
  articleIdentitySchema,
  articleSlugSchema,
  isValidArticleSlug,
} from '@/modules/article/domain/article-identity'

describe('article identity validation', () => {
  it('rejects UUID slugs for creation and renaming', () => {
    const uuid = '01995ac1-bbe4-7ef2-a3c1-f718f3682a01'

    expect(articleSlugSchema.safeParse(uuid).success).toBe(false)
    expect(
      articleIdentitySchema.safeParse({ slug: uuid, title: 'Guide' }).success,
    ).toBe(false)
  })

  it('rejects reserved names, path characters and invalid lengths', () => {
    expect(articleSlugSchema.safeParse('new').success).toBe(false)
    expect(articleSlugSchema.safeParse('guide/v2').success).toBe(false)
    expect(articleSlugSchema.safeParse('').success).toBe(false)
    expect(articleSlugSchema.safeParse('a'.repeat(101)).success).toBe(false)
  })

  it('accepts the same browser-safe slug shape used by creation', () => {
    expect(articleSlugSchema.safeParse('guide-v2').success).toBe(true)
    expect(isValidArticleSlug('guide-v2')).toBe(true)
    expect(isValidArticleSlug('guide?')).toBe(false)
  })
})
