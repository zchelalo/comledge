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
  UserRound,
  X,
} from 'lucide-react'
import { type MouseEvent, type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { isNavigationItemActive } from '@/app/navigation'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import styles from '@/components/organisms/sidebar/sidebar.module.css'
import { useShellOverlay } from '@/components/templates/dashboard-layout/shell-overlay'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
import { useVisualViewport } from '@/hooks/use-visual-viewport'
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
  sectionsTrigger?: ReactNode
  theme: 'light' | 'dark'
}

export function Sidebar({
  collapsed,
  navigationGroups,
  onToggle,
  onToggleLanguage,
  onToggleTheme,
  sectionsTrigger,
  theme,
}: Props) {
  const { t } = useTranslation(Namespace.Common)
  const {
    active,
    close,
    closeForNavigation,
    open: openDrawer,
  } = useShellOverlay()
  const viewport = useVisualViewport()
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

  // A modified or non-primary click opens another tab/window, so the current
  // page must keep its drawer, focus and scroll.
  const handleNavigationClick = (event: MouseEvent<HTMLAnchorElement>) => {
    if (
      event.button !== 0 ||
      event.metaKey ||
      event.altKey ||
      event.ctrlKey ||
      event.shiftKey ||
      event.defaultPrevented
    ) {
      return
    }
    const target = event.currentTarget.getAttribute('target')
    if (target && target !== '_self') return
    closeForNavigation()
  }

  const renderUtilityButtons = () => (
    <div className={styles.utilities}>
      <Link
        to='/profile'
        className={clsx(
          styles.utilityLink,
          pathname === '/profile' && styles.isActive,
        )}
        aria-label={t('profile')}
        onClick={handleNavigationClick}
      >
        <UserRound />
        <Text variant='span'>{t('profile')}</Text>
      </Link>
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
                onClick={handleNavigationClick}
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
        <div className={styles.mobileActions}>
          {sectionsTrigger}
          <button
            type='button'
            data-shell-trigger='app'
            onClick={() => openDrawer('app')}
            aria-label={t('openMenu')}
          >
            <Menu />
          </button>
        </div>
      </header>
      {mobileOpen ? (
        <div
          className={styles.overlay}
          style={{ height: viewport.height, top: viewport.top }}
        >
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
              data-drawer-close='app'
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
