import clsx from 'clsx'
import type { HTMLAttributes } from 'react'
import styles from '@/components/atoms/skeleton/skeleton.module.css'

export function Skeleton({
  className,
  ...props
}: HTMLAttributes<HTMLDivElement>) {
  return (
    <div
      aria-hidden='true'
      className={clsx(styles.root, className)}
      {...props}
    />
  )
}
