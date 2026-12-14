import clsx from 'clsx'
import { Check } from 'lucide-react'
import type {
  CSSProperties,
  KeyboardEventHandler,
  RefObject,
  UIEventHandler,
} from 'react'
import { InputText } from '@/components/atoms/input-text'
import styles from '@/components/molecules/select/select.module.css'
import type { SelectOption } from '@/components/molecules/select/types'

export function SelectPanel({
  ariaLabel,
  emptyLabel,
  errorLabel,
  hasRemoteResults,
  isError,
  isLoading,
  isLoadingMore,
  listRef,
  loadingLabel,
  onKeyDown,
  onRetry,
  onScroll,
  onSearchChange,
  onSelect,
  options,
  panelRef,
  retryLabel,
  searchPlaceholder,
  searchRef,
  searchValue,
  searchable,
  style,
  value,
}: {
  ariaLabel?: string
  emptyLabel?: string
  errorLabel?: string
  hasRemoteResults: boolean
  isError: boolean
  isLoading: boolean
  isLoadingMore: boolean
  listRef: RefObject<HTMLDivElement | null>
  loadingLabel?: string
  onKeyDown: KeyboardEventHandler<HTMLDivElement>
  onRetry?: () => void
  onScroll: UIEventHandler<HTMLDivElement>
  onSearchChange?: (value: string) => void
  onSelect: (option: SelectOption) => void
  options: SelectOption[]
  panelRef: RefObject<HTMLDivElement | null>
  retryLabel?: string
  searchPlaceholder?: string
  searchRef: RefObject<HTMLDivElement | null>
  searchValue?: string
  searchable: boolean
  style: CSSProperties
  value?: string
}) {
  return (
    <div
      ref={panelRef}
      className={styles.panel}
      data-select-layer='true'
      style={style}
    >
      {searchable ? (
        <div ref={searchRef} className={styles.search}>
          <InputText
            aria-label={searchPlaceholder ?? ariaLabel}
            placeholder={searchPlaceholder}
            type='search'
            value={searchValue ?? ''}
            onChange={(event) => onSearchChange?.(event.target.value)}
            onKeyDown={onKeyDown}
          />
        </div>
      ) : null}
      <div
        ref={listRef}
        className={styles.options}
        role='listbox'
        aria-label={ariaLabel}
        onKeyDown={onKeyDown}
        onScroll={onScroll}
      >
        {isLoading ? <div className={styles.status}>{loadingLabel}</div> : null}
        {!isLoading && isError ? (
          <div className={styles.status} role='alert'>
            <span>{errorLabel}</span>
            {onRetry ? (
              <button type='button' className={styles.retry} onClick={onRetry}>
                {retryLabel}
              </button>
            ) : null}
          </div>
        ) : null}
        {!isLoading && !isError && !hasRemoteResults ? (
          <div className={styles.status}>{emptyLabel}</div>
        ) : null}
        {options.map((option) => (
          <button
            key={option.value}
            type='button'
            role='option'
            aria-selected={option.value === value}
            className={clsx(
              styles.option,
              option.value === value && styles.optionSelected,
            )}
            onClick={() => onSelect(option)}
          >
            <span>{option.label}</span>
            {option.value === value ? <Check aria-hidden='true' /> : null}
          </button>
        ))}
        {isLoadingMore ? (
          <div className={styles.status}>{loadingLabel}</div>
        ) : null}
      </div>
    </div>
  )
}
