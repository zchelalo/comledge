import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import styles from '@/components/organisms/rich-text-editor/rich-text-editor.module.css'
import type { ToolbarAction } from '@/components/organisms/rich-text-editor/toolbar-actions'
import { Namespace } from '@/i18n/namespace'

export function EditorToolbar({
  actions,
  label,
  linkHref,
  linkOpen,
  onApplyLink,
  onLinkHrefChange,
  showTableControls,
  tableActions,
}: {
  actions: ToolbarAction[]
  label: string
  linkHref: string
  linkOpen: boolean
  onApplyLink: () => void
  onLinkHrefChange: (value: string) => void
  showTableControls: boolean
  tableActions: ToolbarAction[]
}) {
  const { t } = useTranslation(Namespace.Common)
  return (
    <div className={styles.header}>
      <div className={styles.toolbar} role='toolbar' aria-label={label}>
        {actions.map((action) => (
          <Button
            key={action.label}
            className={action.active ? styles.toolbarButtonActive : undefined}
            appearance='outlined'
            aria-label={action.label}
            aria-pressed={action.active}
            disabled={action.disabled}
            onClick={action.run}
            type='button'
          >
            {action.content}
          </Button>
        ))}
      </div>
      {showTableControls ? (
        <fieldset
          className={styles.tableControls}
          aria-label={t('editorTableControls')}
        >
          {tableActions.map((action) => (
            <Button
              key={action.label}
              appearance='outlined'
              aria-label={action.label}
              disabled={action.disabled}
              onClick={action.run}
              type='button'
            >
              {action.content}
            </Button>
          ))}
        </fieldset>
      ) : null}
      {linkOpen ? (
        <div className={styles.linkPanel}>
          <InputText
            aria-label={t('editorLinkUrl')}
            value={linkHref}
            onChange={(event) => onLinkHrefChange(event.target.value)}
            placeholder='https://'
          />
          <Button onClick={onApplyLink}>{t('editorApplyLink')}</Button>
        </div>
      ) : null}
    </div>
  )
}
