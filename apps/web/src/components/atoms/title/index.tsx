import clsx from 'clsx'
import { forwardRef, type HTMLAttributes } from 'react'
import '@/app/typography.css'
import styles from '@/components/atoms/title/title.module.css'
import { TYPOGRAPHY_CLASSNAMES, TypographyTypes } from '@/constants/typography'
import type { TypographyProps } from '@/types/typography'

interface TitleProps
  extends HTMLAttributes<HTMLHeadingElement>,
    TypographyProps {
  variant?: 'h1' | 'h2' | 'h3' | 'h4' | 'h5' | 'h6'
}

export const Title = forwardRef<HTMLHeadingElement, TitleProps>(
  (
    {
      variant: Tag = 'h1',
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
