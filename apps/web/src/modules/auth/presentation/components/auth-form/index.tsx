import clsx from 'clsx'
import type { FormEventHandler, ReactNode } from 'react'
import { Box } from '@/components/atoms/box'
import { Label } from '@/components/atoms/label'
import styles from '@/modules/auth/presentation/components/auth-form/auth-form.module.css'

export function AuthFormShell({
  children,
  className,
  onSubmit,
}: {
  children: ReactNode
  className?: string
  onSubmit?: FormEventHandler<HTMLFormElement>
}) {
  return (
    <form
      className={clsx(styles.root, className)}
      noValidate
      onSubmit={onSubmit}
    >
      {children}
    </form>
  )
}

export function AuthField({ children }: { children: ReactNode }) {
  return <Box className={styles.field}>{children}</Box>
}

export function AuthFieldLabel({
  children,
  htmlFor,
}: {
  children: ReactNode
  htmlFor: string
}) {
  return (
    <Label htmlFor={htmlFor} typographySize='normal' typographyWeight='medium'>
      {children}
    </Label>
  )
}
