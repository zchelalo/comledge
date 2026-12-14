import { Search } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { InputText } from '@/components/atoms/input-text'
import { CheckboxField } from '@/components/molecules/checkbox-field'
import { Select } from '@/components/molecules/select'
import type { SelectOption } from '@/components/molecules/select/types'
import { Namespace } from '@/i18n/namespace'
import styles from '@/modules/article/presentation/components/article-workspace/article-workspace.module.css'
import type { WorkspaceFiltersController } from '@/modules/article/presentation/components/article-workspace/use-workspace-filters'
import type { SelectOptionsController } from '@/shared/ui/use-select-options'

export function WorkspaceFilters({
  filters,
}: {
  filters: WorkspaceFiltersController
}) {
  const { t } = useTranslation(Namespace.Article)
  return (
    <div className={styles.searchBlock}>
      <InputText
        iconStart={<Search />}
        type='search'
        value={filters.search}
        onChange={(event) => filters.setSearch(event.target.value)}
        placeholder={t(
          filters.inContent
            ? 'articles.workspace.searchContent'
            : 'articles.list.search',
        )}
        aria-label={t('articles.list.search')}
      />
      <CheckboxField
        checked={filters.inContent}
        label={t('articles.filters.inContent')}
        onChange={(event) => filters.setInContent(event.target.checked)}
      />
      <FilterSelect
        id='article-filter-type'
        label={t('articles.filters.type')}
        allLabel={t('articles.filters.allTypes')}
        placeholder={t('articles.filters.allTypes')}
        searchPlaceholder={t('articles.select.searchType')}
        value={filters.typeFilter}
        onChange={filters.changeType}
        state={filters.typeOptions}
      />
      <FilterSelect
        id='article-filter-level'
        label={t('articles.filters.level')}
        allLabel={t('articles.filters.allLevels')}
        placeholder={t('articles.filters.allLevels')}
        searchPlaceholder={t('articles.select.searchLevel')}
        value={filters.levelFilter}
        onChange={filters.changeLevel}
        state={filters.levelOptions}
      />
    </div>
  )
}

function FilterSelect({
  id,
  label,
  allLabel,
  placeholder,
  searchPlaceholder,
  value,
  onChange,
  state,
}: {
  id: string
  label: string
  allLabel: string
  placeholder: string
  searchPlaceholder: string
  value: string
  onChange: (value: string) => void
  state: SelectOptionsController
}) {
  const { t } = useTranslation(Namespace.Article)
  const options: SelectOption[] = [
    { label: allLabel, value: '', local: true },
    ...state.options,
  ]
  return (
    <Select
      id={id}
      aria-label={label}
      placeholder={placeholder}
      value={value}
      onChange={onChange}
      options={options}
      selectedLabel={value ? state.labelFor(value) : allLabel}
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
