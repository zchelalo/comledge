import { useTranslation } from 'react-i18next'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import { Namespace } from '@/i18n/namespace'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

export function ArticleOptionSelect({
  describedBy,
  disabled = false,
  error = false,
  id,
  label,
  onChange,
  options,
  placeholder,
  searchPlaceholder,
  state,
  value,
}: {
  describedBy?: string
  disabled?: boolean
  error?: boolean
  id: string
  label: string
  onChange: (value: string) => void
  options: SelectOption[]
  placeholder: string
  searchPlaceholder: string
  state: SelectOptionsController
  value: string
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <Select
      id={id}
      aria-describedby={describedBy}
      disabled={disabled}
      error={error}
      aria-label={label}
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      options={options}
      selectedLabel={state.labelFor(value)}
      searchable
      searchPlaceholder={searchPlaceholder}
      searchValue={state.searchInput}
      onSearchChange={state.setSearchInput}
      hasMore={state.hasMore}
      isLoading={state.isLoading}
      isLoadingMore={state.isFetchingNextPage}
      isError={state.isError}
      onRetry={() => void state.refetch()}
      onLoadMore={state.loadMore}
      emptyLabel={t('articles.select.empty')}
      loadingLabel={t('articles.select.loading')}
      errorLabel={t('articles.select.error')}
      retryLabel={t('articles.select.retry')}
    />
  )
}
