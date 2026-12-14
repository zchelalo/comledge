import { ChevronLeft, ChevronRight } from 'lucide-react'
import { Button } from '@/components/atoms/button'
import styles from '@/modules/user/presentation/components/access-editor/access-editor.module.css'

export function CatalogPagination({
  ariaLabel,
  nextCursor,
  nextLabel,
  onNext,
  onPrevious,
  previousCursor,
  previousLabel,
}: {
  ariaLabel: string
  nextCursor?: string
  nextLabel: string
  onNext: () => void
  onPrevious: () => void
  previousCursor?: string
  previousLabel: string
}) {
  if (!previousCursor && !nextCursor) return null

  return (
    <nav className={styles.pagination} aria-label={ariaLabel}>
      <Button
        appearance='outlined'
        aria-label={previousLabel}
        disabled={!previousCursor}
        onClick={onPrevious}
      >
        <ChevronLeft />
      </Button>
      <Button
        appearance='outlined'
        aria-label={nextLabel}
        disabled={!nextCursor}
        onClick={onNext}
      >
        <ChevronRight />
      </Button>
    </nav>
  )
}
