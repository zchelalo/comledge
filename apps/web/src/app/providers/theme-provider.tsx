import {
  createContext,
  type PropsWithChildren,
  useContext,
  useEffect,
  useMemo,
  useState,
} from 'react'

type Theme = 'light' | 'dark'
type ThemeContextValue = { theme: Theme; toggleTheme: () => void }
const STORAGE_KEY = 'comledge.web.theme'
const SOURCE_KEY = 'comledge.web.theme-source'
const ThemeContext = createContext<ThemeContextValue | null>(null)

function systemTheme(): Theme {
  return typeof window.matchMedia === 'function' &&
    window.matchMedia('(prefers-color-scheme: dark)').matches
    ? 'dark'
    : 'light'
}

export function ThemeProvider({ children }: PropsWithChildren) {
  const [theme, setTheme] = useState<Theme>(() => {
    const stored = window.localStorage.getItem(STORAGE_KEY)
    return stored && window.localStorage.getItem(SOURCE_KEY) === 'user'
      ? (stored as Theme)
      : systemTheme()
  })

  useEffect(() => {
    document.documentElement.dataset.theme = theme
  }, [theme])

  useEffect(() => {
    if (
      typeof window.matchMedia !== 'function' ||
      window.localStorage.getItem(SOURCE_KEY) === 'user'
    ) {
      return
    }
    const media = window.matchMedia('(prefers-color-scheme: dark)')
    const update = () => setTheme(media.matches ? 'dark' : 'light')
    media.addEventListener('change', update)
    return () => media.removeEventListener('change', update)
  }, [])

  const value = useMemo(
    () => ({
      theme,
      toggleTheme: () =>
        setTheme((current) => {
          const next = current === 'light' ? 'dark' : 'light'
          window.localStorage.setItem(STORAGE_KEY, next)
          window.localStorage.setItem(SOURCE_KEY, 'user')
          return next
        }),
    }),
    [theme],
  )

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
}

export function useTheme() {
  const context = useContext(ThemeContext)
  if (!context) {
    throw new Error('useTheme must be used within ThemeProvider')
  }
  return context
}
