import clsx from 'clsx'
import { Eye, EyeOff } from 'lucide-react'
import { type InputHTMLAttributes, type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import styles from '@/components/atoms/input-text/input-text.module.css'
import { Namespace } from '@/i18n/namespace'

interface InputTextProps extends InputHTMLAttributes<HTMLInputElement> {
  error?: boolean
  iconEnd?: ReactNode
  iconStart?: ReactNode
  isPasswordField?: boolean
}

export function InputText({
  error,
  iconEnd,
  iconStart,
  isPasswordField = false,
  disabled = false,
  className,
  id,
  type,
  ...props
}: InputTextProps) {
  const [showPassword, setShowPassword] = useState(false)
  const { t } = useTranslation(Namespace.Common)
  const inputType = isPasswordField
    ? showPassword
      ? 'text'
      : 'password'
    : (type ?? 'text')

  return (
    <div className={clsx(styles.root, disabled && styles.isDisabled)}>
      <input
        id={id ?? props.name}
        type={inputType}
        className={clsx(
          styles.input,
          iconStart && styles.inputWithStartIcon,
          iconEnd && !isPasswordField && styles.inputWithEndIcon,
          isPasswordField && styles.inputPassword,
          error && styles.inputError,
          className,
        )}
        disabled={disabled}
        aria-invalid={error || undefined}
        {...props}
      />
      {iconStart ? (
        <span className={styles.iconStart} aria-hidden='true'>
          {iconStart}
        </span>
      ) : null}
      {iconEnd && !isPasswordField ? (
        <span className={styles.iconEnd} aria-hidden='true'>
          {iconEnd}
        </span>
      ) : null}
      {isPasswordField ? (
        <button
          type='button'
          className={styles.iconButton}
          onClick={() => setShowPassword((current) => !current)}
          aria-label={t(showPassword ? 'hidePassword' : 'showPassword')}
        >
          {showPassword ? <EyeOff /> : <Eye />}
        </button>
      ) : null}
    </div>
  )
}
