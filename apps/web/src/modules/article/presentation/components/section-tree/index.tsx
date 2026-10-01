import type { ColumnDef } from '@tanstack/react-table'
import { format } from 'date-fns'
import { enUS, es } from 'date-fns/locale'
import type { TFunction } from 'i18next'
import { ChevronDown, ChevronRight, Pencil, Plus, Trash2 } from 'lucide-react'
import type { CSSProperties } from 'react'
import { Button } from '@/components/atoms/button'
import { Skeleton } from '@/components/atoms/skeleton'
import { Text } from '@/components/atoms/text'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import type { Section } from '@/modules/article/domain/types'
import type {
  SectionChildState,
  SectionTreeRow,
} from '@/modules/article/presentation/hooks/use-section-tree'
import styles from './section-tree.module.css'

export function buildSectionColumns({
  childrenByParent,
  expanded,
  language,
  loadMore,
  onCreateChild,
  onDelete,
  onEdit,
  searching,
  t,
  toggle,
}: {
  childrenByParent: Map<string, SectionChildState>
  expanded: Set<string>
  language: string
  loadMore: (parentId: string) => void
  onCreateChild: (section: Section) => void
  onDelete: (section: Section) => void
  onEdit: (section: Section) => void
  searching: boolean
  t: TFunction
  toggle: (id: string) => void
}): Array<ColumnDef<SectionTreeRow, unknown>> {
  return [
    {
      id: 'name',
      cell: ({ row }) => {
        const item = row.original
        if (item.kind === 'more') {
          return (
            <div
              className={styles.treeCell}
              style={
                { '--tree-depth': Math.min(item.depth, 6) } as CSSProperties
              }
            >
              <span className={styles.disclosureSpacer} />
              <Button
                appearance='outlined'
                onClick={() => loadMore(item.parentId)}
              >
                {t('sections.actions.showMore')}
              </Button>
            </div>
          )
        }
        const childState = childrenByParent.get(item.section.id)
        const isExpanded = expanded.has(item.section.id)
        const isKnownEmpty =
          Boolean(childState) &&
          childState?.fetched &&
          !childState?.loading &&
          !childState?.error &&
          childState?.sections.length === 0
        return (
          <div
            className={styles.treeCell}
            style={{ '--tree-depth': Math.min(item.depth, 6) } as CSSProperties}
          >
            {searching || !item.section.has_children || isKnownEmpty ? (
              <span className={styles.disclosureSpacer} />
            ) : (
              <button
                type='button'
                className={styles.disclosure}
                aria-expanded={isExpanded}
                aria-label={t(
                  isExpanded
                    ? 'sections.actions.collapse'
                    : 'sections.actions.expand',
                  { name: item.section.name },
                )}
                aria-busy={childState?.loading || undefined}
                disabled={childState?.loading}
                onClick={() => toggle(item.section.id)}
              >
                {isExpanded ? <ChevronDown /> : <ChevronRight />}
              </button>
            )}
            <div className={styles.identity}>
              <Text typographyWeight='medium'>{item.section.name}</Text>
              {item.section.description ? (
                <Text className={styles.muted} typographySize='small'>
                  {item.section.description}
                </Text>
              ) : null}
              {childState?.loading && isExpanded ? (
                <Skeleton className={styles.childSkeleton} />
              ) : null}
              {childState?.error && isExpanded ? (
                <>
                  <Text className={styles.muted} typographySize='small'>
                    {t('sections.feedback.loadFailed')}
                  </Text>
                  <Button
                    appearance='outlined'
                    onClick={() => void childState.refetch()}
                  >
                    {t('sections.actions.retry')}
                  </Button>
                </>
              ) : null}
            </div>
          </div>
        )
      },
      header: t('sections.table.name'),
    },
    {
      id: 'slug',
      cell: ({ row }) =>
        row.original.kind === 'section' ? (
          <Text className={styles.muted}>{row.original.section.slug}</Text>
        ) : null,
      header: t('sections.table.slug'),
    },
    {
      id: 'sort_order',
      cell: ({ row }) =>
        row.original.kind === 'section' ? (
          <Text className={styles.muted}>
            {row.original.section.sort_order}
          </Text>
        ) : null,
      header: t('sections.table.sortOrder'),
    },
    {
      id: 'created_at',
      cell: ({ row }) =>
        row.original.kind === 'section' ? (
          <Text className={styles.muted}>
            {format(new Date(row.original.section.created_at), 'PP', {
              locale: language.startsWith('es') ? es : enUS,
            })}
          </Text>
        ) : null,
      header: t('sections.table.created'),
    },
    {
      id: 'actions',
      cell: ({ row }) => {
        if (row.original.kind !== 'section') return null
        const section = row.original.section
        return (
          <RowActionsMenu
            label={t('sections.actions.open', { name: section.name })}
          >
            <button
              type='button'
              role='menuitem'
              onClick={() => onEdit(section)}
            >
              <Pencil /> {t('sections.actions.edit')}
            </button>
            <button
              type='button'
              role='menuitem'
              onClick={() => onCreateChild(section)}
            >
              <Plus /> {t('sections.actions.createChild')}
            </button>
            <button
              type='button'
              role='menuitem'
              onClick={() => onDelete(section)}
            >
              <Trash2 /> {t('sections.actions.delete')}
            </button>
          </RowActionsMenu>
        )
      },
      header: '',
    },
  ]
}
