import { Link, useNavigate, useRouterState } from '@tanstack/react-router'
import clsx from 'clsx'
import type { LucideIcon } from 'lucide-react'
import {
  ChevronLeft,
  ChevronRight,
  House,
  Languages,
  LogOut,
  Menu,
  Moon,
  Sun,
  X,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { isNavigationItemActive } from '@/app/navigation'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import styles from '@/components/organisms/sidebar/sidebar.module.css'
import { Namespace } from '@/i18n/namespace'
import { useSignOutMutation } from '@/modules/auth/application/session'

export type SidebarNavItem = { icon?: LucideIcon; label: string; to: string }
export type SidebarNavGroup = {
  items: readonly SidebarNavItem[]
  label: string
}

type Props = {
  collapsed: boolean
  navigationGroups: readonly SidebarNavGroup[]
  onToggle: () => void
  onToggleLanguage: () => void
  onToggleTheme: () => void
  theme: 'light' | 'dark'
}

export function Sidebar({
  collapsed,
  navigationGroups,
  onToggle,
  onToggleLanguage,
  onToggleTheme,
  theme,
}: Props) {
  const { t } = useTranslation(Namespace.Common)
  const [mobileOpen, setMobileOpen] = useState(false)
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const navigate = useNavigate()
  const signOut = useSignOutMutation()
  const handleSignOut = async () => {
    await signOut.mutateAsync()
    await navigate({ to: '/sign-in' })
  }

  const renderUtilityButtons = (showLabels: boolean) => (
    <div className={styles.utilities}>
      <Button
        variant='ghost'
        onClick={onToggleLanguage}
        aria-label={t('language')}
      >
        <Languages />
        {showLabels ? <Text variant='span'>{t('language')}</Text> : null}
      </Button>
      <Button variant='ghost' onClick={onToggleTheme} aria-label={t('theme')}>
        {theme === 'light' ? <Moon /> : <Sun />}
        {showLabels ? <Text variant='span'>{t('theme')}</Text> : null}
      </Button>
      <Button
        variant='ghost'
        disabled={signOut.isPending}
        onClick={() => void handleSignOut()}
        aria-label={t('signOut')}
      >
        <LogOut />
        {showLabels ? <Text variant='span'>{t('signOut')}</Text> : null}
      </Button>
    </div>
  )

  const renderGroups = (showLabels: boolean) =>
    navigationGroups.map((group) => (
      <div key={group.label} className={styles.navigationGroup}>
        {showLabels ? (
          <Text
            className={styles.groupLabel}
            typographySize='small'
            typographyWeight='medium'
          >
            {group.label}
          </Text>
        ) : null}
        <div className={styles.navigationLinks}>
          {group.items.map((item) => {
            const Icon = item.icon ?? House

            return (
              <Link
                key={item.to}
                to={item.to}
                className={clsx(
                  styles.navLink,
                  isNavigationItemActive(pathname, item.to) && styles.isActive,
                )}
                aria-label={showLabels ? undefined : item.label}
                onClick={() => setMobileOpen(false)}
              >
                <Icon />
                {showLabels ? <Text variant='span'>{item.label}</Text> : null}
              </Link>
            )
          })}
        </div>
      </div>
    ))

  return (
    <>
      <aside className={clsx(styles.desktop, collapsed && styles.isCollapsed)}>
        <div className={styles.header}>
          <span className={styles.brandDot} aria-hidden='true' />
          {!collapsed ? (
            <strong className={styles.brandName}>{t('appName')}</strong>
          ) : null}
        </div>
        <nav className={styles.navigation}>{renderGroups(!collapsed)}</nav>
        {renderUtilityButtons(!collapsed)}
        <button
          type='button'
          className={styles.collapseButton}
          onClick={onToggle}
          aria-label={t(collapsed ? 'expandSidebar' : 'collapseSidebar')}
        >
          {collapsed ? <ChevronRight /> : <ChevronLeft />}
        </button>
      </aside>
      <header className={styles.mobileHeader}>
        <div className={styles.mobileBrand}>
          <span className={styles.brandDot} aria-hidden='true' />
          <strong className={styles.brandName}>{t('appName')}</strong>
        </div>
        <button
          type='button'
          onClick={() => setMobileOpen(true)}
          aria-label={t('openMenu')}
        >
          <Menu />
        </button>
      </header>
      {mobileOpen ? (
        <div className={styles.overlay}>
          <button
            type='button'
            className={styles.backdrop}
            onClick={() => setMobileOpen(false)}
            aria-label={t('closeMenu')}
          />
          <aside className={styles.mobile}>
            <button
              type='button'
              className={styles.mobileClose}
              onClick={() => setMobileOpen(false)}
              aria-label={t('closeMenu')}
            >
              <X />
            </button>
            <nav className={styles.navigation}>{renderGroups(true)}</nav>
            <div className={styles.mobileUtilities}>
              {renderUtilityButtons(true)}
            </div>
          </aside>
        </div>
      ) : null}
    </>
  )
}
