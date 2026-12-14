import { Link } from '@tanstack/react-router'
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
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import styles from '@/components/organisms/sidebar/sidebar.module.css'
import stylesDesktop from '@/components/organisms/sidebar/sidebar-desktop.module.css'
import stylesMobile from '@/components/organisms/sidebar/sidebar-mobile.module.css'
import { usePrefersReducedMotion } from '@/hooks/use-prefers-reduced-motion'
import { useVisualViewport } from '@/hooks/use-visual-viewport'
import { Namespace } from '@/i18n/namespace'

export type SidebarNavItem = {
  active?: boolean
  icon?: LucideIcon
  label: string
  to: string
}
export type SidebarNavGroup = {
  items: readonly SidebarNavItem[]
  label: string
}

type Props = {
  collapsed: boolean
  mobileOpen: boolean
  navigationGroups: readonly SidebarNavGroup[]
  onCloseDrawer: () => void
  onNavigate: () => void
  onOpenDrawer: () => void
  onSignOut: () => void
  onToggle: () => void
  onToggleLanguage: () => void
  onToggleTheme: () => void
  profileActive: boolean
  sectionsTrigger?: ReactNode
  signOutPending: boolean
  theme: 'light' | 'dark'
}

export function Sidebar({
  collapsed,
  mobileOpen,
  navigationGroups,
  onCloseDrawer,
  onNavigate,
  onOpenDrawer,
  onSignOut,
  onToggle,
  onToggleLanguage,
  onToggleTheme,
  profileActive,
  sectionsTrigger,
  signOutPending,
  theme,
}: Props) {
  const { t } = useTranslation(Namespace.Common)
  const viewport = useVisualViewport()
  const [isAnimating, setIsAnimating] = useState(false)
  const prefersReducedMotion = usePrefersReducedMotion()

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
    onNavigate()
  }

  const renderUtilityButtons = () => (
    <div className={styles.utilities}>
      <Link
        to='/profile'
        className={clsx(styles.utilityLink, profileActive && styles.isActive)}
        aria-current={profileActive ? 'page' : undefined}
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
        disabled={signOutPending}
        onClick={onSignOut}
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
                className={clsx(styles.navLink, item.active && styles.isActive)}
                aria-current={item.active ? 'page' : undefined}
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
          stylesDesktop.desktop,
          isAnimating && styles.isAnimating,
        )}
        data-sidebar-collapsed={collapsed ? '' : undefined}
        onTransitionEnd={(event) => {
          if (
            event.target === event.currentTarget &&
            event.propertyName === 'width'
          ) {
            setIsAnimating(false)
          }
        }}
      >
        <div className={stylesDesktop.header}>
          <span className={styles.brandDot} aria-hidden='true' />
          <strong className={styles.brandName}>{t('appName')}</strong>
        </div>
        <nav className={styles.navigation}>{renderGroups()}</nav>
        {renderUtilityButtons()}
        <button
          type='button'
          className={stylesDesktop.collapseButton}
          onClick={() => {
            if (!prefersReducedMotion) setIsAnimating(true)
            onToggle()
          }}
          aria-label={t(collapsed ? 'expandSidebar' : 'collapseSidebar')}
        >
          {collapsed ? <ChevronRight /> : <ChevronLeft />}
        </button>
      </aside>
      <header className={stylesMobile.mobileHeader}>
        <div className={stylesMobile.mobileBrand}>
          <span className={styles.brandDot} aria-hidden='true' />
          <strong className={styles.brandName}>{t('appName')}</strong>
        </div>
        <div className={stylesMobile.mobileActions}>
          {sectionsTrigger}
          <button
            type='button'
            data-shell-trigger='app'
            onClick={onOpenDrawer}
            aria-label={t('openMenu')}
          >
            <Menu />
          </button>
        </div>
      </header>
      {mobileOpen ? (
        <div
          className={stylesMobile.overlay}
          style={{ height: viewport.height, top: viewport.top }}
        >
          <button
            type='button'
            className={stylesMobile.backdrop}
            onClick={onCloseDrawer}
            aria-label={t('closeMenu')}
          />
          <aside data-shell-drawer='app' className={stylesMobile.mobile}>
            <button
              type='button'
              className={stylesMobile.mobileClose}
              data-drawer-close='app'
              onClick={onCloseDrawer}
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
