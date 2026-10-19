import { describe, expect, it } from 'vitest'
import { computeDockClamp } from '@/modules/article/presentation/pages/article-detail-page/dock-offset'

describe('computeDockClamp', () => {
  it('stays native while the editor continues below the dock', () => {
    const result = computeDockClamp({
      appliedOffset: 0,
      dockBottom: 800,
      editorBottom: 2400,
    })
    expect(result).toEqual({ clamped: false, offset: 0 })
  })

  it('ignores the visual viewport changing while the dock stays native', () => {
    // The dock follows the browser edge on its own, so the clamp never engages
    // only because the visible height changed.
    const result = computeDockClamp({
      appliedOffset: 0,
      dockBottom: 800,
      editorBottom: 820,
    })
    expect(result.clamped).toBe(false)
  })

  it('clamps to the editor end once it crosses the dock', () => {
    const result = computeDockClamp({
      appliedOffset: 0,
      dockBottom: 800,
      editorBottom: 600,
    })
    expect(result).toEqual({ clamped: true, offset: -200 })
  })

  it('keeps the clamp stable across frames', () => {
    // Measured bottom already carries the applied transform, so the recovered
    // native bottom is unchanged and the offset does not drift.
    const result = computeDockClamp({
      appliedOffset: -200,
      dockBottom: 600,
      editorBottom: 600,
    })
    expect(result).toEqual({ clamped: true, offset: -200 })
  })

  it('releases the clamp when the editor returns below the dock', () => {
    const result = computeDockClamp({
      appliedOffset: -200,
      dockBottom: 600,
      editorBottom: 900,
    })
    expect(result.clamped).toBe(false)
  })

  it('does not flicker within one pixel of the boundary', () => {
    const result = computeDockClamp({
      appliedOffset: 0,
      dockBottom: 800,
      editorBottom: 799.5,
    })
    expect(result.clamped).toBe(false)
  })
})
