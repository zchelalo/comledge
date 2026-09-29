import { describe, expect, it } from 'vitest'
import { articleActionVisibility } from '@/modules/article/presentation/components/article-actions'

describe('articleActionVisibility', () => {
  it('hides every export format without article.export', () => {
    expect(articleActionVisibility(['article.view'], false)).toEqual({
      archive: false,
      delete: false,
      export: false,
      publish: false,
      reassign: false,
    })
  })

  it('shows all export formats with article.export', () => {
    expect(
      articleActionVisibility(['article.view', 'article.export'], false),
    ).toMatchObject({
      export: true,
    })
  })

  it('exposes no action when the actor cannot operate on the article', () => {
    const can = articleActionVisibility(['article.view'], false)
    expect(Object.values(can).some(Boolean)).toBe(false)
  })

  it('keeps publish tied to the publish capability and a draft', () => {
    expect(articleActionVisibility(['article.publish'], false).publish).toBe(
      false,
    )
    expect(articleActionVisibility(['article.publish'], true).publish).toBe(
      true,
    )
  })
})
