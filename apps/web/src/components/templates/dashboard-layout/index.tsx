import { useQueryClient } from '@tanstack/react-query'
import { Outlet, useRouterState } from '@tanstack/react-router'
import { House } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useTheme } from '@/app/providers/theme-provider'
import { Sidebar } from '@/components/organisms/sidebar'
import styles from '@/components/templates/dashboard-layout/dashboard-layout.module.css'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
import { setAppLanguage } from '@/i18n'
import { Namespace } from '@/i18n/namespace'

export function DashboardLayout() {
  const [collapsed, setCollapsed] = useState(false)
  const queryClient = useQueryClient()
  const { theme, toggleTheme } = useTheme()
  const { t } = useTranslation(Namespace.Common)
  const prefersReducedMotion = usePrefersReducedMotion()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  return (
    <div className={styles.shell}>
      <Sidebar
        collapsed={collapsed}
        navigationItems={[{ icon: House, label: t('home'), to: '/' }]}
        onToggle={() => setCollapsed((current) => !current)}
        onToggleTheme={toggleTheme}
        theme={theme}
        onToggleLanguage={async () => {
          await setAppLanguage(
            document.documentElement.lang.startsWith('es') ? 'en' : 'es',
          )
          await queryClient.invalidateQueries()
        }}
      />
      <div className={styles.content}>
        <div
          key={prefersReducedMotion ? 'route-content' : pathname}
          className={prefersReducedMotion ? undefined : styles.routeContent}
        >
          <Outlet />
        </div>
      </div>
    </div>
  )
}
