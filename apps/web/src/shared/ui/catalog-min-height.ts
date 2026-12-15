import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { useMediaQuery } from '@/hooks/use-media-query'

export const catalogLimit = 5

export function useCatalogMinHeight(
  search: string,
  pageItemCount: number,
  isPlaceholderData: boolean,
  reserveMissingRows = false,
) {
  const listRef = useRef<HTMLDivElement>(null)
  const isDesktop = useMediaQuery('(min-width: 640px)')
  const [measurement, setMeasurement] = useState<{
    height: number
    search: string
  }>()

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
