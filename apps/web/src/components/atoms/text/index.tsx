import clsx from 'clsx'
import { forwardRef, type HTMLAttributes } from 'react'
import '@/app/typography.css'
import styles from '@/components/atoms/text/text.module.css'
import { TYPOGRAPHY_CLASSNAMES, TypographyTypes } from '@/constants/typography'
import type { TypographyProps } from '@/types/typography'

interface TextProps
  extends HTMLAttributes<HTMLParagraphElement>,
    TypographyProps {
  variant?: 'p' | 'span'
}

export const Text = forwardRef<HTMLParagraphElement, TextProps>(
  (
    {
      variant: Tag = 'p',
      typographyTextStyle = 'normal',
      typographyWeight = 'normal',
      typographySize = 'normal',
      className,
      ...props
    },
    ref,
  ) => (
    <Tag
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
