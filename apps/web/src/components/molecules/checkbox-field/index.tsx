import { forwardRef, type ReactNode } from 'react'
import { Checkbox, type CheckboxProps } from '@/components/atoms/checkbox'
import { Text } from '@/components/atoms/text'
import styles from './checkbox-field.module.css'

interface CheckboxFieldProps extends CheckboxProps {
  description?: ReactNode
  label: ReactNode
}

export const CheckboxField = forwardRef<HTMLInputElement, CheckboxFieldProps>(
  ({ description, label, id, ...props }, ref) => (
    <label className={styles.root} htmlFor={id}>
      <Checkbox ref={ref} id={id} {...props} />
      <span className={styles.copy}>
        <Text typographyWeight='medium'>{label}</Text>
        {description ? (
          <Text typographySize='small' className={styles.description}>
            {description}
          </Text>
        ) : null}
      </span>
    </label>
  ),
)
