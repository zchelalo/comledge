import clsx from 'clsx'
import type { TFunction } from 'i18next'
import { ChevronLeft, ChevronRight, Search } from 'lucide-react'
import type { RefObject } from 'react'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import styles from '@/modules/article/presentation/components/catalog-acl-editor/catalog-acl-editor.module.css'
import type { PrincipalKind } from '@/modules/article/presentation/components/catalog-acl-editor/types'

export type Principal = {
  detail: string
  id: string
  inactive: boolean
  name: string
}

type PrincipalQuery = {
  data?: { meta: { nextCursor?: string; prevCursor?: string } }
  isError: boolean
  isFetching: boolean
  isLoading: boolean
  isPlaceholderData: boolean
  refetch: () => unknown
}

export function PrincipalSection({
  disabled = false,
  input,
  layout,
  onCursor,
  onInput,
  onSelect,
  principalKind,
  principals,
  query,
  selected,
  t,
}: {
  disabled?: boolean
  input: string
  layout: { listRef: RefObject<HTMLDivElement | null>; minHeight?: number }
  onCursor: (cursor?: string) => void
  onInput: (value: string) => void
  onSelect: (selection: { id: string; kind: PrincipalKind }) => void
  principalKind: PrincipalKind
  principals: Principal[]
  query: PrincipalQuery
  selected?: { id: string; kind: PrincipalKind }
  t: TFunction
}) {
  // While a new search or page is loading, the rows on screen belong to the
  // previous query. Selecting or paging from them would act on stale data.
  const loading = query.isLoading || query.isPlaceholderData
  const unavailable = loading || query.isError
  return (
    <section className={styles.principalSection}>
      <div className={styles.heading}>
        <Title variant='h3' typographySize='large'>
          {t(`catalogAcl.${principalKind}.title`)}
        </Title>
        <Text>{t(`catalogAcl.${principalKind}.description`)}</Text>
      </div>
      <InputText
        iconStart={<Search />}
        type='search'
        value={input}
        onChange={(event) => onInput(event.target.value)}
        placeholder={t(`catalogAcl.${principalKind}.search`)}
        aria-label={t(`catalogAcl.${principalKind}.search`)}
      />
      <div
        ref={layout.listRef}
        className={clsx(
          styles.principals,
          query.isFetching && styles.isFetching,
        )}
        style={{ minHeight: layout.minHeight }}
      >
        {loading ? (
          <Text className={styles.empty} typographySize='small'>
            {t('catalogAcl.loading')}
          </Text>
        ) : null}
        {!loading && query.isError ? (
          <div className={styles.principal} role='alert'>
            <Text typographySize='small'>
              {t('articles.feedback.loadFailed')}
            </Text>
            <Button appearance='outlined' onClick={() => void query.refetch()}>
              {t('articles.actions.retry')}
            </Button>
          </div>
        ) : null}
        {!loading && !query.isError && principals.length === 0 ? (
          <Text className={styles.empty} typographySize='small'>
            {t(`catalogAcl.${principalKind}.empty`)}
          </Text>
        ) : null}
        {principals.map((principal) => (
          <button
            key={principal.id}
            type='button'
            className={styles.principal}
            disabled={disabled || unavailable}
            aria-current={
              selected?.kind === principalKind && selected.id === principal.id
                ? 'true'
                : undefined
            }
            onClick={() => onSelect({ id: principal.id, kind: principalKind })}
          >
            <span>
              <Text variant='span' typographyWeight='medium'>
                {principal.name}
              </Text>
              <Text
                variant='span'
                typographySize='small'
                className={styles.muted}
              >
                {principal.detail}
              </Text>
            </span>
            {principal.inactive ? (
              <Text variant='span' typographySize='small'>
                {t('catalogAcl.inactive')}
              </Text>
            ) : null}
          </button>
        ))}
      </div>
      <nav
        className={styles.pagination}
        aria-label={t('catalogAcl.pagination')}
      >
        <Button
          appearance='outlined'
          aria-label={t('catalogAcl.previous')}
          disabled={unavailable || !query.data?.meta.prevCursor}
          onClick={() => onCursor(query.data?.meta.prevCursor)}
        >
          <ChevronLeft />
        </Button>
        <Button
          appearance='outlined'
          aria-label={t('catalogAcl.next')}
          disabled={unavailable || !query.data?.meta.nextCursor}
          onClick={() => onCursor(query.data?.meta.nextCursor)}
        >
          <ChevronRight />
        </Button>
      </nav>
    </section>
  )
}
