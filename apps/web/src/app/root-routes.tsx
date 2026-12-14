import {
  createRootRouteWithContext,
  createRoute,
  Navigate,
  Outlet,
} from '@tanstack/react-router'
import { requireGuest } from '@/app/router-guards'
import { SignInPage } from '@/modules/auth/presentation/pages/sign-in-page'
import type { queryClient } from '@/shared/query/client'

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
    notice:
      search.notice === 'password-changed'
        ? ('password-changed' as const)
        : undefined,
    redirect: typeof search.redirect === 'string' ? search.redirect : undefined,
  }),
})

export { rootRoute, signInRoute }
