import { useEffect, useState } from 'react'

function supportsMatchMedia() {
  return (
    typeof window !== 'undefined' && typeof window.matchMedia === 'function'
  )
}

export function useMediaQuery(query: string) {
  const [matches, setMatches] = useState(() =>
    supportsMatchMedia() ? window.matchMedia(query).matches : false,
  )
  useEffect(() => {
    if (!supportsMatchMedia()) return
    const media = window.matchMedia(query)
    const update = () => setMatches(media.matches)
    update()
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [query])
  return matches
}
