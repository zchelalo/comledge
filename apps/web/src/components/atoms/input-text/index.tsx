import clsx from 'clsx'
import { Eye, EyeOff } from 'lucide-react'
import { type InputHTMLAttributes, useState } from 'react'
import { useTranslation } from 'react-i18next'
import styles from '@/components/atoms/input-text/input-text.module.css'
import { Namespace } from '@/i18n/namespace'

interface InputTextProps extends InputHTMLAttributes<HTMLInputElement> {
  error?: boolean
  isPasswordField?: boolean
}

export function InputText({
  error,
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
          isPasswordField && styles.inputPassword,
          error && styles.inputError,
          className,
        )}
        disabled={disabled}
        {...props}
      />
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
