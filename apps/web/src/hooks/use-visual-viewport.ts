import { useEffect, useState } from 'react'

export type VisualViewportRect = {
  height: number
  top: number
}

function measure(): VisualViewportRect {
  const viewport = window.visualViewport
  if (viewport) {
    return { height: viewport.height, top: viewport.offsetTop }
  }
  return { height: window.innerHeight, top: 0 }
}

// Tracks the part of the page the user can actually see. On Android the visual
// viewport shrinks or shifts while the browser toolbars move, which the layout
// viewport does not reflect.
export function useVisualViewport(): VisualViewportRect {
  const [rect, setRect] = useState<VisualViewportRect>(measure)
  useEffect(() => {
    const viewport = window.visualViewport
    let frame = 0
    const update = () => {
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(() => setRect(measure()))
    }
    window.addEventListener('resize', update)
    viewport?.addEventListener('resize', update)
    viewport?.addEventListener('scroll', update)
    return () => {
      cancelAnimationFrame(frame)
      window.removeEventListener('resize', update)
      viewport?.removeEventListener('resize', update)
      viewport?.removeEventListener('scroll', update)
    }
  }, [])
  return rect
}
