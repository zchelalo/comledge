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
import { useShellOverlay } from '@/components/templates/dashboard-layout/shell-overlay'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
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
  const { active, close, open: openDrawer } = useShellOverlay()
  const mobileOpen = active === 'app'
  const [isAnimating, setIsAnimating] = useState(false)
  const prefersReducedMotion = usePrefersReducedMotion()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const navigate = useNavigate()
  const signOut = useSignOutMutation()
  const handleSignOut = async () => {
    await signOut.mutateAsync()
    await navigate({ to: '/sign-in' })
  }

  const renderUtilityButtons = () => (
    <div className={styles.utilities}>
      <Button
        variant='ghost'
        onClick={onToggleLanguage}
        aria-label={t('language')}
      >
        <Languages />
        <Text variant='span'>{t('language')}</Text>
      </Button>
      <Button variant='ghost' onClick={onToggleTheme} aria-label={t('theme')}>
        {theme === 'light' ? <Moon /> : <Sun />}
        <Text variant='span'>{t('theme')}</Text>
      </Button>
      <Button
        variant='ghost'
        disabled={signOut.isPending}
        onClick={() => void handleSignOut()}
        aria-label={t('signOut')}
      >
        <LogOut />
        <Text variant='span'>{t('signOut')}</Text>
      </Button>
    </div>
  )

  const renderGroups = () =>
    navigationGroups.map((group) => (
      <div key={group.label} className={styles.navigationGroup}>
        <Text
          className={styles.groupLabel}
          typographySize='small'
          typographyWeight='medium'
        >
          {group.label}
        </Text>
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
                aria-label={item.label}
                onClick={close}
              >
                <Icon />
                <Text variant='span'>{item.label}</Text>
              </Link>
            )
          })}
        </div>
      </div>
    ))

  return (
    <>
      <aside
        className={clsx(
          styles.desktop,
          collapsed && styles.isCollapsed,
          isAnimating && styles.isAnimating,
        )}
        onTransitionEnd={(event) => {
          if (
            event.target === event.currentTarget &&
            event.propertyName === 'width'
          ) {
            setIsAnimating(false)
          }
        }}
      >
        <div className={styles.header}>
          <span className={styles.brandDot} aria-hidden='true' />
          <strong className={styles.brandName}>{t('appName')}</strong>
        </div>
        <nav className={styles.navigation}>{renderGroups()}</nav>
        {renderUtilityButtons()}
        <button
          type='button'
          className={styles.collapseButton}
          onClick={() => {
            if (!prefersReducedMotion) setIsAnimating(true)
            onToggle()
          }}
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
          onClick={() => openDrawer('app')}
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
            onClick={close}
            aria-label={t('closeMenu')}
          />
          <aside data-shell-drawer='app' className={styles.mobile}>
            <button
              type='button'
              className={styles.mobileClose}
              onClick={close}
              aria-label={t('closeMenu')}
            >
              <X />
            </button>
            <nav className={styles.navigation}>{renderGroups()}</nav>
            <div className={styles.mobileUtilities}>
              {renderUtilityButtons()}
            </div>
          </aside>
        </div>
      ) : null}
    </>
  )
}
