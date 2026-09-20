import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  Navigate,
  Outlet,
} from '@tanstack/react-router'
import { requireGuest, requireSession } from '@/app/router-guards'
import { DashboardLayout } from '@/components/templates/dashboard-layout'
import { SignInPage } from '@/modules/auth/presentation/pages/sign-in-page'
import { HomePage } from '@/modules/user/presentation/pages/home-page'
import { queryClient } from '@/shared/query/client'

type RouterContext = { queryClient: typeof queryClient }

const rootRoute = createRootRouteWithContext<RouterContext>()({
  component: Outlet,
  notFoundComponent: () => <Navigate to='/' />,
})

const signInRoute = createRoute({
  beforeLoad: ({ search }) =>
    requireGuest((search as { redirect?: string }).redirect),
  component: SignInPage,
  getParentRoute: () => rootRoute,
  path: '/sign-in',
  validateSearch: (search) => ({
    redirect: typeof search.redirect === 'string' ? search.redirect : undefined,
  }),
})

const authenticatedRoute = createRoute({
  beforeLoad: ({ location }) => requireSession(location.pathname),
  component: DashboardLayout,
  getParentRoute: () => rootRoute,
  id: 'authenticated',
})

const homeRoute = createRoute({
  component: HomePage,
  getParentRoute: () => authenticatedRoute,
  path: '/',
})
const routeTree = rootRoute.addChildren([
  signInRoute,
  authenticatedRoute.addChildren([homeRoute]),
])

export const router = createRouter({ context: { queryClient }, routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
