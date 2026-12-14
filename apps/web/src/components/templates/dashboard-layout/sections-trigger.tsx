import { useRouterState } from '@tanstack/react-router'
import { PanelRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useShellOverlay } from '@/components/templates/dashboard-layout/overlay-context'
import { Namespace } from '@/i18n/namespace'
import styles from './sections-trigger.module.css'

// Compact companion to the app-menu hamburger, only on article routes. It opens
// the sections drawer without competing with the contextual controls on tablet.
export function SectionsTrigger() {
  const { t } = useTranslation(Namespace.Article)
  const { active, open } = useShellOverlay()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  if (!pathname.startsWith('/articles')) return null
  return (
    <button
      type='button'
      className={styles.root}
      data-shell-trigger='sections'
      aria-label={t('articles.workspace.sections')}
      aria-controls='article-sections'
      aria-expanded={active === 'sections'}
      onClick={() => open('sections')}
    >
      <PanelRight />
    </button>
  )
}
