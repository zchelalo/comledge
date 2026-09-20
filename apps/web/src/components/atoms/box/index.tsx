import clsx from 'clsx'
import { forwardRef, type HTMLAttributes } from 'react'
import styles from '@/components/atoms/box/box.module.css'
import {
  type ControlSurface,
  controlSurfaceClassName,
} from '@/components/atoms/control-surface/control-surface'

export interface BoxProps extends HTMLAttributes<HTMLDivElement> {
  controlSurface?: ControlSurface
  variant?:
    | 'div'
    | 'section'
    | 'article'
    | 'header'
    | 'footer'
    | 'main'
    | 'aside'
    | 'nav'
}

export const Box = forwardRef<HTMLDivElement, BoxProps>(
  ({ variant: Tag = 'div', className, controlSurface, ...props }, ref) => (
    <Tag
      ref={ref}
      className={clsx(
        styles.root,
        controlSurfaceClassName(controlSurface),
        className,
      )}
      {...props}
    />
  ),
)
