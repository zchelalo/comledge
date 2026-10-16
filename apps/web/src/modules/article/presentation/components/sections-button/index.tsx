import { PanelRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { useShellOverlay } from '@/components/templates/dashboard-layout/shell-overlay'
import { Namespace } from '@/i18n/namespace'
import styles from './sections-button.module.css'

// Contextual trigger for the sections drawer. The global hamburger stays the
// single control for the app menu; this one carries the right-panel icon so the
// two are never confused.
export function SectionsButton() {
  const { t } = useTranslation(Namespace.Article)
  const { active, open } = useShellOverlay()
  return (
    <Button
      appearance='outlined'
      className={styles.root}
      aria-label={t('articles.workspace.sections')}
      aria-controls='article-sections'
      aria-expanded={active === 'sections'}
      onClick={() => open('sections')}
    >
      <PanelRight />
      <span className={styles.label}>{t('articles.workspace.sections')}</span>
    </Button>
  )
}
