import clsx from 'clsx'
import { forwardRef, type ReactNode } from 'react'
import { Checkbox, type CheckboxProps } from '@/components/atoms/checkbox'
import { Text } from '@/components/atoms/text'
import styles from './checkbox-field.module.css'

interface CheckboxFieldProps extends CheckboxProps {
  className?: string
  description?: ReactNode
  label: ReactNode
}

export const CheckboxField = forwardRef<HTMLInputElement, CheckboxFieldProps>(
  ({ className, description, label, id, ...props }, ref) => (
    <label className={clsx(styles.root, className)} htmlFor={id}>
      <Checkbox ref={ref} id={id} {...props} />
      <span className={styles.copy}>
        <Text variant='span' typographyWeight='medium'>
          {label}
        </Text>
        {description ? (
          <Text
            variant='span'
            typographySize='small'
            className={styles.description}
          >
            {description}
          </Text>
        ) : null}
      </span>
    </label>
  ),
)
