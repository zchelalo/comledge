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
    )
      return
    setMeasurement({
      height: listRef.current.getBoundingClientRect().height,
      search,
    })
  }, [isDesktop, isPlaceholderData, pageItemCount, search])

  const minHeight =
    isDesktop &&
    measurement &&
    (measurement.search === search || reserveMissingRows)
      ? measurement.height
      : undefined

  return { listRef, minHeight }
}
