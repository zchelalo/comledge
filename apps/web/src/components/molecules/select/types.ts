import type { ReactNode } from 'react'

export type SelectOption = {
  label: ReactNode
  value: string
}

export type SelectProps = {
  'aria-label'?: string
  className?: string
  disabled?: boolean
  id?: string
  onChange?: (value: string) => void
  options: SelectOption[]
  placeholder?: string
  value?: string
}
