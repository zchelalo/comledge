import { describe, expect, it } from 'vitest'
import {
  computeDockOffset,
  dockDesiredBottom,
} from '@/modules/article/presentation/pages/article-detail-page/dock-offset'

describe('dockDesiredBottom', () => {
  it('follows the visible viewport while editing', () => {
    expect(dockDesiredBottom({ editorBottom: 900, viewportBottom: 800 })).toBe(
      800,
    )
  })

  it('follows the editor once it ends inside the viewport', () => {
    expect(dockDesiredBottom({ editorBottom: 620, viewportBottom: 800 })).toBe(
      620,
    )
  })
})

describe('computeDockOffset', () => {
  it('does not move a dock the browser already anchored to the visible edge', () => {
    const offset = computeDockOffset({
      appliedOffset: 0,
      desiredBottom: 800,
      dockBottom: 800,
    })
    expect(offset).toBe(0)
  })

  it('corrects only the distance hidden behind the browser bar', () => {
    const offset = computeDockOffset({
      appliedOffset: 0,
      desiredBottom: 800,
      dockBottom: 844,
    })
    expect(offset).toBe(-44)
  })

  it('converges to zero when the bar comes back into view', () => {
    const first = computeDockOffset({
      appliedOffset: 0,
      desiredBottom: 800,
      dockBottom: 844,
    })
    expect(first).toBe(-44)
    // With the transform applied the dock now measures at the visible edge.
    const second = computeDockOffset({
      appliedOffset: first,
      desiredBottom: 844,
      dockBottom: 800,
    })
    expect(second).toBe(0)
  })

  it('is stable across frames while the bars stay hidden', () => {
    const next = computeDockOffset({
      appliedOffset: -44,
      desiredBottom: 800,
      dockBottom: 800,
    })
    expect(next).toBe(-44)
  })

  it('clamps to the editor end instead of the viewport', () => {
    const desired = dockDesiredBottom({
      editorBottom: 600,
      viewportBottom: 800,
    })
    const offset = computeDockOffset({
      appliedOffset: 0,
      desiredBottom: desired,
      dockBottom: 800,
    })
    expect(offset).toBe(-200)
  })
})
