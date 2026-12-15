import clsx from 'clsx'
import { ChevronsUpDown } from 'lucide-react'
import {
  type CSSProperties,
  type KeyboardEvent,
  type UIEvent,
  useCallback,
  useEffect,
  useRef,
  useState,
} from 'react'
import { createPortal } from 'react-dom'
import styles from '@/components/molecules/select/select.module.css'
import { SelectPanel } from '@/components/molecules/select/select-panel'
import type {
  SelectOption,
  SelectProps,
} from '@/components/molecules/select/types'
import { useSelectPosition } from '@/components/molecules/select/use-select-position'

const loadMoreThreshold = 24

export function Select({
  'aria-describedby': ariaDescribedBy,
  'aria-label': ariaLabel,
  className,
  disabled = false,
  error = false,
  emptyLabel,
  errorLabel,
  hasMore = false,
  id,
  isError = false,
  isLoading = false,
  isLoadingMore = false,
  loadingLabel,
  onChange,
  onLoadMore,
  onRetry,
  onSearchChange,
  options,
  placeholder,
  retryLabel,
  searchPlaceholder,
  searchValue,
  searchable = false,
  selectedLabel,
  value,
}: SelectProps) {
  const [open, setOpen] = useState(false)
  const [style, setStyle] = useState<CSSProperties>({
    visibility: 'hidden',
  })
  const root = useRef<HTMLDivElement>(null)
  const panel = useRef<HTMLDivElement>(null)
  const list = useRef<HTMLDivElement>(null)
  const search = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const onSearchChangeRef = useRef(onSearchChange)
  const searchValueRef = useRef(searchValue)
  onSearchChangeRef.current = onSearchChange
  searchValueRef.current = searchValue
  const selected = options.find((option) => option.value === value)
  const label = selected?.label ?? selectedLabel ?? placeholder
  const isPlaceholder = !selected && !selectedLabel
  const hasRemoteResults = options.some((option) => !option.local)

  const resetSearch = useCallback(() => {
    if (searchValueRef.current) onSearchChangeRef.current?.('')
  }, [])

  const optionElements = useCallback(() => {
    const element = list.current
    if (!element) return []
    return Array.from(
      element.querySelectorAll<HTMLButtonElement>(
        '[role="option"]:not(:disabled)',
      ),
    )
  }, [])

  useSelectPosition({
    open,
    panel,
    resetSearch,
    root,
    setOpen,
    setStyle,
    trigger,
  })

  useEffect(() => {
    if (!open) return
    // The panel starts hidden until its position is measured, and a hidden
    // element cannot take focus. Defer past that commit so the visible style is
    // applied before moving focus.
    const timer = window.setTimeout(() => {
      if (searchable) {
        search.current?.querySelector('input')?.focus()
        return
      }
      const options = optionElements()
      const selectedOption = options.find(
        (option) => option.getAttribute('aria-selected') === 'true',
      )
      ;(selectedOption ?? options[0])?.focus()
    }, 0)
    return () => window.clearTimeout(timer)
  }, [open, searchable, optionElements])

  // Roving focus keeps the listbox usable from the keyboard: the focused option
  // is also the one Enter activates, so no extra aria-activedescendant tracking
  // is needed.
  const moveOptionFocus = (current: HTMLElement | null, delta: number) => {
    const options = optionElements()
    if (options.length === 0) return
    const index = current ? options.indexOf(current as HTMLButtonElement) : -1
    if (index === -1) {
      options[delta > 0 ? 0 : options.length - 1]?.focus()
      return
    }
    const next = Math.min(options.length - 1, Math.max(0, index + delta))
    options[next]?.focus()
  }

  const handlePanelKeyDown = (event: KeyboardEvent<HTMLDivElement>) => {
    const target = event.target
    const current =
      target instanceof HTMLElement
        ? target.closest<HTMLButtonElement>('[role="option"]')
        : null
    // Inside the search field, Home/End must move the caret instead of jumping
    // the focus to the first or last option.
    const inSearchInput = target instanceof HTMLInputElement
    if (event.key === 'ArrowDown') {
      event.preventDefault()
      moveOptionFocus(current, 1)
      return
    }
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      moveOptionFocus(current, -1)
      return
    }
    if (inSearchInput) return
    if (event.key === 'Home') {
      event.preventDefault()
      moveOptionFocus(null, 1)
      return
    }
    if (event.key === 'End') {
      event.preventDefault()
      moveOptionFocus(null, -1)
    }
  }

  const handleTriggerKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (event.key === 'ArrowUp') {
      event.preventDefault()
      if (open) {
        // The panel is already laid out; only move the focus so an open select
        // never becomes invisible again.
        moveOptionFocus(null, -1)
        return
      }
      setStyle({ visibility: 'hidden' })
      setOpen(true)
      return
    }
    if (
      event.key === 'ArrowDown' ||
      event.key === 'Enter' ||
      event.key === ' '
    ) {
      event.preventDefault()
      if (open) {
        moveOptionFocus(null, 1)
        return
      }
      setStyle({ visibility: 'hidden' })
      setOpen(true)
    }
  }

  const bounded = typeof style.maxHeight === 'number'
  useEffect(() => {
    if (
      !open ||
      !bounded ||
      !hasMore ||
      isError ||
      isLoading ||
      isLoadingMore
    ) {
      return
    }
    const element = list.current
    if (!element) return
    if (element.scrollHeight <= element.clientHeight + loadMoreThreshold) {
      onLoadMore?.()
    }
  }, [bounded, hasMore, isError, isLoading, isLoadingMore, onLoadMore, open])

  const selectOption = (option: SelectOption) => {
    onChange?.(option.value)
    resetSearch()
    setOpen(false)
    trigger.current?.focus()
  }

  const handleScroll = (event: UIEvent<HTMLDivElement>) => {
    if (!hasMore || isError || isLoadingMore) return
    const element = event.currentTarget
    const remaining =
      element.scrollHeight - element.scrollTop - element.clientHeight
    if (remaining <= loadMoreThreshold) onLoadMore?.()
  }

  const panelContent = open ? (
    <SelectPanel
      ariaLabel={ariaLabel}
      emptyLabel={emptyLabel}
      errorLabel={errorLabel}
      hasRemoteResults={hasRemoteResults}
      isError={isError}
      isLoading={isLoading}
      isLoadingMore={isLoadingMore}
      listRef={list}
      loadingLabel={loadingLabel}
      onKeyDown={handlePanelKeyDown}
      onRetry={onRetry}
      onScroll={handleScroll}
      onSearchChange={onSearchChange}
      onSelect={selectOption}
      options={options}
      panelRef={panel}
      retryLabel={retryLabel}
      searchPlaceholder={searchPlaceholder}
      searchRef={search}
      searchValue={searchValue}
      searchable={searchable}
      style={style}
      value={value}
    />
  ) : null

  return (
    <div ref={root} className={clsx(styles.root, className)}>
      <button
        ref={trigger}
        id={id}
        type='button'
        className={styles.trigger}
        aria-label={ariaLabel}
        aria-describedby={ariaDescribedBy}
        aria-invalid={error || undefined}
        aria-haspopup='listbox'
        aria-expanded={open}
        disabled={disabled}
        onClick={() => {
          if (open) {
            resetSearch()
            setOpen(false)
            return
          }
          setStyle({ visibility: 'hidden' })
          setOpen(true)
        }}
        onKeyDown={handleTriggerKeyDown}
      >
        <span className={clsx(isPlaceholder && styles.placeholder)}>
          {label}
        </span>
        <ChevronsUpDown className={styles.icon} aria-hidden='true' />
      </button>
      {panelContent ? createPortal(panelContent, document.body) : null}
    </div>
  )
}
