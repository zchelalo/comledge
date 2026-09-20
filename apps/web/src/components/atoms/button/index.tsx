import clsx from 'clsx'
import { type ButtonHTMLAttributes, forwardRef } from 'react'
import styles from '@/components/atoms/button/button.module.css'

type Variant =
  | 'primary'
  | 'secondary'
  | 'default'
  | 'danger'
  | 'success'
  | 'warning'
  | 'ghost'
type Appearance = 'filled' | 'outlined'
interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: Variant
  appearance?: Appearance
  fullWidth?: boolean
}

export const Button = forwardRef<HTMLButtonElement, ButtonProps>(
  (
    {
      variant = 'primary',
      appearance = 'filled',
      fullWidth = false,
      type = 'button',
      className,
      ...props
    },
    ref,
  ) => (
    <button
      ref={ref}
      type={type}
      className={clsx(
        styles.root,
        styles[`variant${capitalize(variant)}`],
        styles[`appearance${capitalize(appearance)}`],
        fullWidth && styles.fullWidth,
        className,
      )}
      {...props}
    />
  ),
)

function capitalize(value: string) {
  return `${value.charAt(0).toUpperCase()}${value.slice(1)}`
}
