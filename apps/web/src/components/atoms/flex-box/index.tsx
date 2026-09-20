import clsx from 'clsx'
import { forwardRef } from 'react'
import { Box, type BoxProps } from '@/components/atoms/box'
import styles from '@/components/atoms/flex-box/flex-box.module.css'

type Space = 0 | 1 | 2 | 3 | 4 | 6 | 8 | 10 | 12 | 16
interface FlexBoxProps extends BoxProps {
  direction?: 'row' | 'column'
  alignItems?: 'start' | 'center' | 'end' | 'stretch' | 'baseline'
  justifyContent?:
    | 'start'
    | 'center'
    | 'end'
    | 'spaceBetween'
    | 'spaceAround'
    | 'spaceEvenly'
  gap?: Space
  padding?: Space
  margin?: Space
}

export const FlexBox = forwardRef<HTMLDivElement, FlexBoxProps>(
  (
    {
      direction = 'row',
      alignItems = 'start',
      justifyContent = 'start',
      gap,
      padding,
      margin,
      className,
      style,
      ...props
    },
    ref,
  ) => (
    <Box
      ref={ref}
      className={clsx(
        styles.root,
        styles[`direction${capitalize(direction)}`],
        styles[`align${capitalize(alignItems)}`],
        styles[`justify${capitalize(justifyContent)}`],
        className,
      )}
      style={{
        ...style,
        gap: gap === undefined ? undefined : `var(--spacing-${gap})`,
        padding:
          padding === undefined ? undefined : `var(--spacing-${padding})`,
        margin: margin === undefined ? undefined : `var(--spacing-${margin})`,
      }}
      {...props}
    />
  ),
)

function capitalize(value: string) {
  return `${value.charAt(0).toUpperCase()}${value.slice(1)}`
}
