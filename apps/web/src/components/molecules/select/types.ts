import type { ReactNode } from 'react'

export type SelectOption = {
  /**
   * Options defined by the caller (for example "Sin sección") rather than by the
   * remote page. They stay visible even when a remote search returns no results,
   * so the empty state only reflects the remote options.
   */
  local?: boolean
  label: ReactNode
  value: string
}

export type SelectProps = {
  'aria-describedby'?: string
  'aria-label'?: string
  className?: string
  disabled?: boolean
  error?: boolean
  emptyLabel?: string
  errorLabel?: string
  hasMore?: boolean
  id?: string
  isError?: boolean
  isLoading?: boolean
  isLoadingMore?: boolean
  loadingLabel?: string
  onChange?: (value: string) => void
  onLoadMore?: () => void
  onRetry?: () => void
  onSearchChange?: (value: string) => void
  options: SelectOption[]
  placeholder?: string
  retryLabel?: string
  searchPlaceholder?: string
  searchValue?: string
  searchable?: boolean
  selectedLabel?: string
  value?: string
}
