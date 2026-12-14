import type { TFunction } from 'i18next'
import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import styles from '@/modules/user/presentation/pages/users-page/users-page.module.css'

export function UserPagination({
  limit,
  nextCursor,
  onApplyPageLimit,
  onNext,
  onPageLimitChange,
  onPrevious,
  pageLimit,
  previousCursor,
  t,
}: {
  limit: number
  nextCursor?: string
  onApplyPageLimit: () => void
  onNext: () => void
  onPageLimitChange: (value: string) => void
  onPrevious: () => void
  pageLimit: string
  previousCursor?: string
  t: TFunction
}) {
  return (
    <footer className={styles.pagination}>
      <div className={styles.pageSizeControl}>
        <label htmlFor='users-page-limit'>{t('list.pageSizeLabel')}</label>
        <InputText
          id='users-page-limit'
          type='number'
          min={1}
          max={100}
          value={pageLimit}
          onChange={(event) => onPageLimitChange(event.target.value)}
          onBlur={onApplyPageLimit}
          onKeyDown={(event) => {
            if (event.key === 'Enter') event.currentTarget.blur()
          }}
          aria-label={t('list.pageSizeLabel')}
        />
      </div>
      <div>
        <Button
          className={styles.paginationButton}
          appearance='outlined'
          disabled={!previousCursor || limit <= 0}
          aria-label={t('actions.previous')}
          onClick={onPrevious}
        >
          <ChevronLeft />
        </Button>
        <Button
          className={styles.paginationButton}
          appearance='outlined'
          disabled={!nextCursor}
          aria-label={t('actions.next')}
          onClick={onNext}
        >
          <ChevronRight />
        </Button>
      </div>
    </footer>
  )
}
