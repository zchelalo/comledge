import {
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
} from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

function Root() {
  return <Outlet />
}

function Home() {
  const { t } = useTranslation()
  return (
    <main>
      <h1>{t('appName')}</h1>
      <p>{t('scaffold')}</p>
    </main>
  )
}

const rootRoute = createRootRoute({ component: Root })
const homeRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  component: Home,
})
const routeTree = rootRoute.addChildren([homeRoute])

export const router = createRouter({ routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
