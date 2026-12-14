import type { RefObject } from 'react'
import { useEffect, useRef } from 'react'
import type { ShellDrawer } from '@/components/templates/dashboard-layout/overlay-context'
import styles from '@/modules/article/presentation/pages/article-detail-page/article-detail-page.module.css'
import { computeDockClamp } from '@/modules/article/presentation/pages/article-detail-page/dock-offset'

// The mobile save dock floats over the article, so it must stop at the editor
// end instead of covering the resources and permissions sections below.
export function useMobileSaveDock({
  activeDrawer,
  articleRef,
  canEdit,
  isMobile,
  saveDockRef,
}: {
  activeDrawer: ShellDrawer | null
  articleRef: RefObject<HTMLElement | null>
  canEdit: boolean
  isMobile: boolean
  saveDockRef: RefObject<HTMLDivElement | null>
}) {
  const appliedDockOffsetRef = useRef(0)
  const clampedClass = styles.saveDockClamped
  useEffect(() => {
    if (!isMobile || !canEdit || activeDrawer) return
    const article = articleRef.current
    const dock = saveDockRef.current
    if (!article || !dock) return
    // The element may have just mounted; make sure no stale clamp remains.
    appliedDockOffsetRef.current = 0
    dock.classList.remove(clampedClass)
    dock.style.removeProperty('--dock-offset')
    let frame = 0
    const update = () => {
      cancelAnimationFrame(frame)
      frame = requestAnimationFrame(() => {
        const dockElement = saveDockRef.current
        const articleElement = articleRef.current
        if (!dockElement || !articleElement) return
        const { clamped, offset } = computeDockClamp({
          appliedOffset: appliedDockOffsetRef.current,
          dockBottom: dockElement.getBoundingClientRect().bottom,
          editorBottom: articleElement.getBoundingClientRect().bottom,
        })
        if (!clamped) {
          if (
            appliedDockOffsetRef.current === 0 &&
            !dockElement.classList.contains(clampedClass)
          ) {
            return
          }
          appliedDockOffsetRef.current = 0
          dockElement.classList.remove(clampedClass)
          dockElement.style.removeProperty('--dock-offset')
          return
        }
        if (Math.abs(offset - appliedDockOffsetRef.current) <= 1) return
        appliedDockOffsetRef.current = offset
        dockElement.classList.add(clampedClass)
        dockElement.style.setProperty('--dock-offset', `${offset}px`)
      })
    }
    update()
    window.addEventListener('scroll', update, { passive: true })
    window.addEventListener('resize', update)
    window.visualViewport?.addEventListener('resize', update)
    window.visualViewport?.addEventListener('scroll', update)
    const observer =
      typeof ResizeObserver === 'undefined' ? null : new ResizeObserver(update)
    observer?.observe(article)
    // Later sections can grow after their queries settle and change where the
    // editor ends, so recompute when the document height changes too.
    if (document.body) observer?.observe(document.body)
    return () => {
      cancelAnimationFrame(frame)
      window.removeEventListener('scroll', update)
      window.removeEventListener('resize', update)
      window.visualViewport?.removeEventListener('resize', update)
      window.visualViewport?.removeEventListener('scroll', update)
      observer?.disconnect()
    }
  }, [activeDrawer, articleRef, canEdit, isMobile, saveDockRef])
}
