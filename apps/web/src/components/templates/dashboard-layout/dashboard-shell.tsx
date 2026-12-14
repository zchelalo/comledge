import { useQueryClient } from '@tanstack/react-query'
import { Outlet, useNavigate, useRouterState } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import {
  filterNavigation,
  isNavigationItemActive,
  navigationGroups,
} from '@/app/navigation'
import { useTheme } from '@/app/providers/theme-provider'
import { Sidebar } from '@/components/organisms/sidebar'
import styles from '@/components/templates/dashboard-layout/dashboard-layout.module.css'
import { useShellOverlay } from '@/components/templates/dashboard-layout/overlay-context'
import { SectionsTrigger } from '@/components/templates/dashboard-layout/sections-trigger'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
import { setAppLanguage } from '@/i18n'
import { Namespace } from '@/i18n/namespace'
import { useSignOutMutation } from '@/modules/auth/application/session'
import { useCapabilitiesQuery } from '@/modules/user/application/capabilities'
import { toast } from '@/shared/utils/toast'

// The shell owns cross-module composition: navigation, capabilities, the drawer
// state, and sign out. The Sidebar stays a visual component that receives data
// and callbacks instead of importing a template or a product module.
export function DashboardShell() {
  const [collapsed, setCollapsed] = useState(false)
  const queryClient = useQueryClient()
  const { theme, toggleTheme } = useTheme()
  const { t } = useTranslation(Namespace.Common)
  const { data: capabilities } = useCapabilitiesQuery()
  const prefersReducedMotion = usePrefersReducedMotion()
  const navigate = useNavigate()
  const signOut = useSignOutMutation()
  const { active, close, closeForNavigation, open } = useShellOverlay()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const visibleNavigation = filterNavigation(
    navigationGroups,
    capabilities,
  ).map((group) => ({
    label: t(group.labelKey),
    items: group.items.map((item) => ({
      active: isNavigationItemActive(pathname, item.to),
      icon: item.icon,
      label: t(item.labelKey),
      to: item.to,
    })),
  }))
  const handleSignOut = async () => {
    try {
      await signOut.mutateAsync()
      await navigate({ to: '/sign-in' })
    } catch {
      // A failed sign out must not look like a successful one: keep the session
      // visible and report the failure in place.
      toast.error(t('signOutFailed'))
    }
  }
  return (
    <div className={styles.shell}>
      <Sidebar
        collapsed={collapsed}
        mobileOpen={active === 'app'}
        navigationGroups={visibleNavigation}
        onCloseDrawer={close}
        onNavigate={closeForNavigation}
        onOpenDrawer={() => open('app')}
        onSignOut={handleSignOut}
        onToggle={() => setCollapsed((current) => !current)}
        onToggleLanguage={async () => {
          await setAppLanguage(
            document.documentElement.lang.startsWith('es') ? 'en' : 'es',
          )
          await queryClient.invalidateQueries()
        }}
        onToggleTheme={toggleTheme}
        profileActive={pathname === '/profile'}
        sectionsTrigger={<SectionsTrigger />}
        signOutPending={signOut.isPending}
        theme={theme}
      />
      <div className={styles.content} data-dashboard-content>
        <section
          key={prefersReducedMotion ? 'route-content' : pathname}
          className={styles.routeContent}
          data-route-focus
          aria-label={t('mainContent')}
          tabIndex={-1}
        >
          <Outlet />
        </section>
      </div>
    </div>
  )
}
