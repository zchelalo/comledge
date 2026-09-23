import {
  createRootRouteWithContext,
  createRoute,
  createRouter,
  Navigate,
  Outlet,
} from '@tanstack/react-router'
import {
  requireCapability,
  requireGuest,
  requireSession,
} from '@/app/router-guards'
import { DashboardLayout } from '@/components/templates/dashboard-layout'
import { ArticleLevelsPage } from '@/modules/article/presentation/pages/article-levels-page'
import { ArticleListPage } from '@/modules/article/presentation/pages/article-list-page'
import { ArticleTypesPage } from '@/modules/article/presentation/pages/article-types-page'
import { SectionsPage } from '@/modules/article/presentation/pages/sections-page'
import { SignInPage } from '@/modules/auth/presentation/pages/sign-in-page'
import { Capability } from '@/modules/user/domain/capabilities'
import { HomePage } from '@/modules/user/presentation/pages/home-page'
import { RoleCreatePage } from '@/modules/user/presentation/pages/role-create-page'
import { RoleEditPage } from '@/modules/user/presentation/pages/role-edit-page'
import { RolesPage } from '@/modules/user/presentation/pages/roles-page'
import { UserCreatePage } from '@/modules/user/presentation/pages/user-create-page'
import { UserEditPage } from '@/modules/user/presentation/pages/user-edit-page'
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
  beforeLoad: () => requireCapability(Capability.UserManage),
  component: UsersPage,
  getParentRoute: () => authenticatedRoute,
  path: '/users',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    return {
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 20,
      q: typeof search.q === 'string' ? search.q : undefined,
      status:
        search.status === 'inactive'
          ? ('inactive' as const)
          : ('active' as const),
    }
  },
})
const userCreateRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.UserManage),
  component: UserCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/users/new',
})
const userEditRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.UserManage),
  component: UserEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/users/$userId',
})
const rolesRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.RoleManage),
  component: RolesPage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    return {
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 20,
      q: typeof search.q === 'string' ? search.q : undefined,
    }
  },
})
const roleCreateRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.RoleManage),
  component: RoleCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles/new',
})
const roleEditRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.RoleManage),
  component: RoleEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles/$roleKey',
})
const sectionsRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.SectionManage),
  component: SectionsPage,
  getParentRoute: () => authenticatedRoute,
  path: '/sections',
})
const articleTypesRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.ArticleTypeManage),
  component: ArticleTypesPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-types',
})
const articleLevelsRoute = createRoute({
  beforeLoad: () => requireCapability(Capability.ArticleLevelManage),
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
    userCreateRoute,
    userEditRoute,
    rolesRoute,
    roleCreateRoute,
    roleEditRoute,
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
