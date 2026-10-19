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
import { ArticleWorkspace } from '@/modules/article/presentation/components/article-workspace'
import { ArticleCreatePage } from '@/modules/article/presentation/pages/article-create-page'
import { ArticleDetailPage } from '@/modules/article/presentation/pages/article-detail-page'
import { ArticleLevelCreatePage } from '@/modules/article/presentation/pages/article-level-create-page'
import { ArticleLevelEditPage } from '@/modules/article/presentation/pages/article-level-edit-page'
import { ArticleLevelsPage } from '@/modules/article/presentation/pages/article-levels-page'
import { ArticleListPage } from '@/modules/article/presentation/pages/article-list-page'
import { ArticleTypeCreatePage } from '@/modules/article/presentation/pages/article-type-create-page'
import { ArticleTypeEditPage } from '@/modules/article/presentation/pages/article-type-edit-page'
import { ArticleTypesPage } from '@/modules/article/presentation/pages/article-types-page'
import { SectionCreatePage } from '@/modules/article/presentation/pages/section-create-page'
import { SectionEditPage } from '@/modules/article/presentation/pages/section-edit-page'
import { SectionsPage } from '@/modules/article/presentation/pages/sections-page'
import { SignInPage } from '@/modules/auth/presentation/pages/sign-in-page'
import { Capability } from '@/modules/user/domain/capabilities'
import { HomePage } from '@/modules/user/presentation/pages/home-page'
import { ProfilePage } from '@/modules/user/presentation/pages/profile-page'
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
    notice:
      search.notice === 'password-changed'
        ? ('password-changed' as const)
        : undefined,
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
const profileRoute = createRoute({
  component: ProfilePage,
  getParentRoute: () => authenticatedRoute,
  path: '/profile',
})
const articlesWorkspaceRoute = createRoute({
  component: ArticleWorkspace,
  getParentRoute: () => authenticatedRoute,
  path: '/articles',
})
const articlesRoute = createRoute({
  component: ArticleListPage,
  getParentRoute: () => articlesWorkspaceRoute,
  path: '/',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    const uuid = (value: unknown) =>
      typeof value === 'string' &&
      /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
        value,
      )
        ? value
        : undefined
    return {
      articleLevelId: uuid(search.articleLevelId),
      articleTypeId: uuid(search.articleTypeId),
      collection:
        search.collection === 'owned' ||
        search.collection === 'continue' ||
        search.collection === 'contributed'
          ? search.collection
          : undefined,
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      inContent: search.inContent === true || search.inContent === 'true',
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 10,
      q: typeof search.q === 'string' ? search.q : undefined,
      sectionId: search.sectionId === 'none' ? 'none' : uuid(search.sectionId),
    }
  },
})
const articleCreateRoute = createRoute({
  component: ArticleCreatePage,
  getParentRoute: () => articlesWorkspaceRoute,
  path: 'new',
})
const articleDetailRoute = createRoute({
  component: ArticleDetailPage,
  getParentRoute: () => articlesWorkspaceRoute,
  path: '$articleSlug',
})
const usersRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.UserManage, location.pathname),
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
  beforeLoad: ({ location }) =>
    requireCapability(Capability.UserManage, location.pathname),
  component: UserCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/users/new',
})
const userEditRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.UserManage, location.pathname),
  component: UserEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/users/$userId',
})
const rolesRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.RoleManage, location.pathname),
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
  beforeLoad: ({ location }) =>
    requireCapability(Capability.RoleManage, location.pathname),
  component: RoleCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles/new',
})
const roleEditRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.RoleManage, location.pathname),
  component: RoleEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/roles/$roleKey',
})
const sectionsRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.SectionManage, location.pathname),
  component: SectionsPage,
  getParentRoute: () => authenticatedRoute,
  path: '/sections',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    return {
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 20,
      q: typeof search.q === 'string' ? search.q : undefined,
    }
  },
})
const sectionCreateRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.SectionManage, location.pathname),
  component: SectionCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/sections/new',
  validateSearch: (search) => ({
    parent:
      typeof search.parent === 'string' &&
      /^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
        search.parent,
      )
        ? search.parent
        : undefined,
  }),
})
const sectionEditRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.SectionManage, location.pathname),
  component: SectionEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/sections/$sectionSlug',
})
const articleTypesRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleTypeManage, location.pathname),
  component: ArticleTypesPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-types',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    return {
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 20,
      q: typeof search.q === 'string' ? search.q : undefined,
    }
  },
})
const articleTypeCreateRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleTypeManage, location.pathname),
  component: ArticleTypeCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-types/new',
})
const articleTypeEditRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleTypeManage, location.pathname),
  component: ArticleTypeEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-types/$typeKey',
})
const articleLevelsRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleLevelManage, location.pathname),
  component: ArticleLevelsPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-levels',
  validateSearch: (search) => {
    const limit = Number(search.limit)
    return {
      cursor: typeof search.cursor === 'string' ? search.cursor : undefined,
      limit: Number.isInteger(limit) && limit >= 1 && limit <= 100 ? limit : 20,
      q: typeof search.q === 'string' ? search.q : undefined,
    }
  },
})
const articleLevelCreateRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleLevelManage, location.pathname),
  component: ArticleLevelCreatePage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-levels/new',
})
const articleLevelEditRoute = createRoute({
  beforeLoad: ({ location }) =>
    requireCapability(Capability.ArticleLevelManage, location.pathname),
  component: ArticleLevelEditPage,
  getParentRoute: () => authenticatedRoute,
  path: '/article-levels/$levelKey',
})
const routeTree = rootRoute.addChildren([
  signInRoute,
  authenticatedRoute.addChildren([
    homeRoute,
    profileRoute,
    articlesWorkspaceRoute.addChildren([
      articlesRoute,
      articleCreateRoute,
      articleDetailRoute,
    ]),
    usersRoute,
    userCreateRoute,
    userEditRoute,
    rolesRoute,
    roleCreateRoute,
    roleEditRoute,
    sectionsRoute,
    sectionCreateRoute,
    sectionEditRoute,
    articleTypesRoute,
    articleTypeCreateRoute,
    articleTypeEditRoute,
    articleLevelsRoute,
    articleLevelCreateRoute,
    articleLevelEditRoute,
  ]),
])

export const router = createRouter({ context: { queryClient }, routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
