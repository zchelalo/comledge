import { useQueryClient } from '@tanstack/react-query'
import { Outlet, useRouterState } from '@tanstack/react-router'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { filterNavigation, navigationGroups } from '@/app/navigation'
import { useTheme } from '@/app/providers/theme-provider'
import { Sidebar } from '@/components/organisms/sidebar'
import styles from '@/components/templates/dashboard-layout/dashboard-layout.module.css'
import { SectionsTrigger } from '@/components/templates/dashboard-layout/sections-trigger'
import { ShellOverlayProvider } from '@/components/templates/dashboard-layout/shell-overlay'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
import { setAppLanguage } from '@/i18n'
import { Namespace } from '@/i18n/namespace'
import { useCapabilitiesQuery } from '@/modules/user/application/capabilities'

export function DashboardLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const queryClient = useQueryClient()
  const { theme, toggleTheme } = useTheme()
  const { t } = useTranslation(Namespace.Common)
  const { data: capabilities } = useCapabilitiesQuery()
  const prefersReducedMotion = usePrefersReducedMotion()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const visibleNavigation = filterNavigation(
    navigationGroups,
    capabilities,
  ).map((group) => ({
    label: t(group.labelKey),
    items: group.items.map((item) => ({
      icon: item.icon,
      label: t(item.labelKey),
      to: item.to,
    })),
  }))
  return (
    <ShellOverlayProvider>
      <div className={styles.shell}>
        <Sidebar
          collapsed={collapsed}
          navigationGroups={visibleNavigation}
          onToggle={() => setCollapsed((current) => !current)}
          onToggleTheme={toggleTheme}
          sectionsTrigger={<SectionsTrigger />}
          theme={theme}
          onToggleLanguage={async () => {
            await setAppLanguage(
              document.documentElement.lang.startsWith('es') ? 'en' : 'es',
            )
            await queryClient.invalidateQueries()
          }}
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
    </ShellOverlayProvider>
  )
}
