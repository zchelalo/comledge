import { useEffect, useLayoutEffect, useRef, useState } from 'react'

export const catalogLimit = 5

export function useCatalogMinHeight(
  search: string,
  pageItemCount: number,
  isPlaceholderData: boolean,
  reserveMissingRows = false,
) {
  const listRef = useRef<HTMLDivElement>(null)
  const [isDesktop, setIsDesktop] = useState(() =>
    typeof window === 'undefined'
      ? true
      : window.matchMedia('(min-width: 640px)').matches,
  )
  const [measurement, setMeasurement] = useState<{
    height: number
    search: string
  }>()

  useEffect(() => {
    const media = window.matchMedia('(min-width: 640px)')
    const update = () => setIsDesktop(media.matches)
    update()
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [])

  useEffect(() => {
    if (!isDesktop) setMeasurement(undefined)
  }, [isDesktop])

  useLayoutEffect(() => {
    if (
      !isDesktop ||
      isPlaceholderData ||
      pageItemCount < catalogLimit ||
      !listRef.current
    ) {
      return
    }
    const rows = Array.from(listRef.current.children)
    const renderedHeight = rows.reduce(
      (height, row) => height + row.getBoundingClientRect().height,
      listRef.current.clientTop,
    )
    const rootFontSize = Number.parseFloat(
      window.getComputedStyle(document.documentElement).fontSize,
    )
    const defaultRowHeight = (rootFontSize || 16) * 4
    const height = reserveMissingRows
      ? renderedHeight +
        Math.max(0, catalogLimit - rows.length) * defaultRowHeight
      : renderedHeight
    setMeasurement((current) => ({
      height:
        current?.search === search ? Math.max(current.height, height) : height,
      search,
    }))
  }, [isDesktop, isPlaceholderData, pageItemCount, reserveMissingRows, search])

  return {
    listRef,
    minHeight:
      isDesktop && measurement?.search === search
        ? measurement.height
        : undefined,
  }
}
