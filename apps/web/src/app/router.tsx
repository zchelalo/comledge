import { createRouter } from '@tanstack/react-router'
import { routeTree } from '@/app/routes'
import { queryClient } from '@/shared/query/client'

export const router = createRouter({ context: { queryClient }, routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
  interface StaticDataRouteOption {
    sectionsDrawer?: boolean
  }
}
