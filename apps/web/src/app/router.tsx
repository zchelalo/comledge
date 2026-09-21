import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  Navigate,
  Outlet,
} from '@tanstack/react-router'
import { requireGuest, requireSession } from '@/app/router-guards'
import { DashboardLayout } from '@/components/templates/dashboard-layout'
import { ArticleLevelsPage } from '@/modules/article/presentation/pages/article-levels-page'
import { ArticleListPage } from '@/modules/article/presentation/pages/article-list-page'
import { ArticleTypesPage } from '@/modules/article/presentation/pages/article-types-page'
import { SectionsPage } from '@/modules/article/presentation/pages/sections-page'
import { SignInPage } from '@/modules/auth/presentation/pages/sign-in-page'
import { HomePage } from '@/modules/user/presentation/pages/home-page'
import { RolesPage } from '@/modules/user/presentation/pages/roles-page'
import { UsersPage } from '@/modules/user/presentation/pages/users-page'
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
const articlesRoute = createRoute({
  component: ArticleListPage,
  getParentRoute: () => authenticatedRoute,
  path: '/articles',
})
const usersRoute = createRoute({
  component: UsersPage,
  getParentRoute: () => authenticatedRoute,
  path: '/users',
})
const rolesRoute = createRoute({
  component: RolesPage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles',
})
const sectionsRoute = createRoute({
  component: SectionsPage,
  getParentRoute: () => authenticatedRoute,
  path: '/sections',
})
const articleTypesRoute = createRoute({
  component: ArticleTypesPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-types',
})
const articleLevelsRoute = createRoute({
  component: ArticleLevelsPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-levels',
})
const routeTree = rootRoute.addChildren([
  signInRoute,
  authenticatedRoute.addChildren([
    homeRoute,
    articlesRoute,
    usersRoute,
    rolesRoute,
    sectionsRoute,
    articleTypesRoute,
    articleLevelsRoute,
  ]),
])

export const router = createRouter({ context: { queryClient }, routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
