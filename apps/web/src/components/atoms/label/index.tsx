import clsx from 'clsx'
import { forwardRef, type LabelHTMLAttributes } from 'react'
import '@/app/typography.css'
import styles from '@/components/atoms/label/label.module.css'
import { TYPOGRAPHY_CLASSNAMES, TypographyTypes } from '@/constants/typography'
import type { TypographyProps } from '@/types/typography'

interface LabelProps
  extends LabelHTMLAttributes<HTMLLabelElement>,
    TypographyProps {
  htmlFor: string
}

export const Label = forwardRef<HTMLLabelElement, LabelProps>(
  (
    {
      typographyTextStyle = 'normal',
      typographyWeight = 'normal',
      typographySize = 'normal',
      className,
      ...props
    },
    ref,
  ) => (
    // biome-ignore lint/a11y/noLabelWithoutControl: LabelProps requires htmlFor and forwards it to this element.
    <label
      ref={ref}
      className={clsx(
        styles.root,
        TYPOGRAPHY_CLASSNAMES[TypographyTypes.Weight][typographyWeight],
        TYPOGRAPHY_CLASSNAMES[TypographyTypes.Size][typographySize],
        TYPOGRAPHY_CLASSNAMES[TypographyTypes.TextStyle][typographyTextStyle],
        className,
      )}
      {...props}
    />
  ),
)
