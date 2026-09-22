import clsx from 'clsx'
import { Check, ChevronsUpDown } from 'lucide-react'
import {
  type CSSProperties,
  type KeyboardEvent,
  useLayoutEffect,
  useRef,
  useState,
} from 'react'
import { createPortal } from 'react-dom'
import styles from '@/components/molecules/select/select.module.css'
import type {
  SelectOption,
  SelectProps,
} from '@/components/molecules/select/types'

const viewportPadding = 8
const menuGap = 4
const minPreferredHeight = 160
const maxMenuHeight = 240

export function Select({
  'aria-label': ariaLabel,
  className,
  disabled = false,
  id,
  onChange,
  options,
  placeholder,
  value,
}: SelectProps) {
  const [open, setOpen] = useState(false)
  const [style, setStyle] = useState<CSSProperties>({
    visibility: 'hidden',
  })
  const root = useRef<HTMLDivElement>(null)
  const panel = useRef<HTMLDivElement>(null)
  const trigger = useRef<HTMLButtonElement>(null)
  const selected = options.find((option) => option.value === value)

  useLayoutEffect(() => {
    if (!open) return

    const updatePosition = () => {
      const triggerRect = trigger.current?.getBoundingClientRect()
      const panelRect = panel.current?.getBoundingClientRect()
      if (!triggerRect || !panelRect) return

      const below =
        window.innerHeight - triggerRect.bottom - menuGap - viewportPadding
      const above = triggerRect.top - menuGap - viewportPadding
      const positionBelow = below >= minPreferredHeight || below >= above
      const availableHeight = Math.max(
        0,
        Math.min(maxMenuHeight, positionBelow ? below : above),
      )

      setStyle({
        bottom: positionBelow
          ? undefined
          : window.innerHeight - triggerRect.top + menuGap,
        left: triggerRect.left,
        maxHeight: availableHeight,
        top: positionBelow ? triggerRect.bottom + menuGap : undefined,
        visibility: 'visible',
        width: triggerRect.width,
      })
    }

    const closeOutside = (event: Event) => {
      const target = event.target as Node
      if (!root.current?.contains(target) && !panel.current?.contains(target)) {
        setOpen(false)
      }
    }
    const closeOnEscape = (event: globalThis.KeyboardEvent) => {
      if (event.key === 'Escape') {
        setOpen(false)
        trigger.current?.focus()
      }
    }

    updatePosition()
    window.addEventListener('resize', updatePosition)
    document.addEventListener('scroll', updatePosition, true)
    document.addEventListener('pointerdown', closeOutside)
    document.addEventListener('keydown', closeOnEscape)
    return () => {
      window.removeEventListener('resize', updatePosition)
      document.removeEventListener('scroll', updatePosition, true)
      document.removeEventListener('pointerdown', closeOutside)
      document.removeEventListener('keydown', closeOnEscape)
    }
  }, [open])

  const selectOption = (option: SelectOption) => {
    onChange?.(option.value)
    setOpen(false)
    trigger.current?.focus()
  }

  const handleTriggerKeyDown = (event: KeyboardEvent<HTMLButtonElement>) => {
    if (
      event.key === 'ArrowDown' ||
      event.key === 'Enter' ||
      event.key === ' '
    ) {
      event.preventDefault()
      setStyle({ visibility: 'hidden' })
      setOpen(true)
    }
  }

  const panelContent = open ? (
    <div
      ref={panel}
      className={styles.panel}
      role='listbox'
      style={style}
      aria-label={ariaLabel}
    >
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
          onClick={() => selectOption(option)}
        >
          <span>{option.label}</span>
          {option.value === value ? <Check aria-hidden='true' /> : null}
        </button>
      ))}
    </div>
  ) : null

  return (
    <div ref={root} className={clsx(styles.root, className)}>
      <button
        ref={trigger}
        id={id}
        type='button'
        className={styles.trigger}
        aria-label={ariaLabel}
        aria-haspopup='listbox'
        aria-expanded={open}
        disabled={disabled}
        onClick={() => {
          if (!open) setStyle({ visibility: 'hidden' })
          setOpen((current) => !current)
        }}
        onKeyDown={handleTriggerKeyDown}
      >
        <span className={clsx(!selected && styles.placeholder)}>
          {selected?.label ?? placeholder}
        </span>
        <ChevronsUpDown className={styles.icon} aria-hidden='true' />
      </button>
      {panelContent ? createPortal(panelContent, document.body) : null}
    </div>
  )
}
