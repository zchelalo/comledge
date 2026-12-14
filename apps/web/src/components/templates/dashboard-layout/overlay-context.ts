import { createContext, useContext } from 'react'

export type ShellDrawer = 'app' | 'sections'

type ShellOverlayValue = {
  active: ShellDrawer | null
  close: () => void
  closeForNavigation: () => void
  open: (drawer: ShellDrawer) => void
}

// A no-op default keeps isolated component tests working; the dashboard shell
// always supplies the real provider and its shared drawer state.
const ShellOverlayContext = createContext<ShellOverlayValue>({
  active: null,
  close: () => {},
  closeForNavigation: () => {},
  open: () => {},
})

export function useShellOverlay() {
  return useContext(ShellOverlayContext)
}

export { ShellOverlayContext }
