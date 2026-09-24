import clsx from 'clsx'
import { forwardRef, type InputHTMLAttributes } from 'react'
import styles from './checkbox.module.css'

export interface CheckboxProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
  error?: boolean
}

export const Checkbox = forwardRef<HTMLInputElement, CheckboxProps>(
  ({ className, error = false, disabled = false, ...props }, ref) => (
    <span
      className={clsx(
        styles.root,
        error && styles.isError,
        disabled && styles.isDisabled,
        className,
      )}
    >
      <input
        ref={ref}
        type='checkbox'
        className={styles.input}
        disabled={disabled}
        {...props}
      />
      <span className={styles.control} aria-hidden='true' />
    </span>
  ),
)
