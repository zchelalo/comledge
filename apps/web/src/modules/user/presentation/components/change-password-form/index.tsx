import { zodResolver } from '@hookform/resolvers/zod'
import type { FieldErrors } from 'react-hook-form'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import styles from '@/modules/user/presentation/components/change-password-form/change-password-form.module.css'
import { passwordLengthError } from '@/modules/user/presentation/utils/password-rules'

const schema = z
  .object({
    currentPassword: z.string().min(1, { error: 'required' }),
    newPassword: z.string().superRefine((value, context) => {
      const error = passwordLengthError(value)
      if (error) context.addIssue({ code: 'custom', message: error })
    }),
    confirmPassword: z.string(),
  })
  .refine((values) => values.newPassword === values.confirmPassword, {
    error: 'mismatch',
    path: ['confirmPassword'],
  })

type Values = z.infer<typeof schema>

export function ChangePasswordForm({
  onSubmit,
  pending,
}: {
  onSubmit: (values: {
    currentPassword: string
    newPassword: string
  }) => Promise<void>
  pending: boolean
}) {
  const { t } = useTranslation(Namespace.User)
  const form = useForm<Values>({
    defaultValues: {
      confirmPassword: '',
      currentPassword: '',
      newPassword: '',
    },
    resolver: zodResolver(schema),
  })

  const submit = form.handleSubmit((values) =>
    onSubmit({
      currentPassword: values.currentPassword,
      newPassword: values.newPassword,
    }),
  )

  const validationMessage = (errors: FieldErrors<Values>) => {
    const keys = [
      errors.currentPassword?.message,
      errors.newPassword?.message,
      errors.confirmPassword?.message,
    ].filter(Boolean)
    if (keys.length === 0) return null
    return t(`profilePage.validation.${keys[0]}`)
  }
  const error = validationMessage(form.formState.errors)

  return (
    <form className={styles.root} onSubmit={submit}>
      <div className={styles.field}>
        <Label htmlFor='current-password' typographyWeight='medium'>
          {t('profilePage.currentPassword')}
        </Label>
        <InputText
          id='current-password'
          autoComplete='current-password'
          isPasswordField
          error={Boolean(form.formState.errors.currentPassword)}
          aria-invalid={Boolean(form.formState.errors.currentPassword)}
          {...form.register('currentPassword')}
        />
      </div>
      <div className={styles.field}>
        <Label htmlFor='new-password' typographyWeight='medium'>
          {t('profilePage.newPassword')}
        </Label>
        <InputText
          id='new-password'
          autoComplete='new-password'
          isPasswordField
          error={Boolean(form.formState.errors.newPassword)}
          aria-invalid={Boolean(form.formState.errors.newPassword)}
          {...form.register('newPassword')}
        />
        <Text className={styles.hint} typographySize='small'>
          {t('profilePage.passwordHint')}
        </Text>
      </div>
      <div className={styles.field}>
        <Label htmlFor='confirm-password' typographyWeight='medium'>
          {t('profilePage.confirmPassword')}
        </Label>
        <InputText
          id='confirm-password'
          autoComplete='new-password'
          isPasswordField
          error={Boolean(form.formState.errors.confirmPassword)}
          aria-invalid={Boolean(form.formState.errors.confirmPassword)}
          {...form.register('confirmPassword')}
        />
      </div>
      {error ? (
        <Text className={styles.error} role='alert' typographySize='small'>
          {error}
        </Text>
      ) : null}
      <div className={styles.actions}>
        <Button
          type='submit'
          variant='default'
          disabled={pending}
          aria-busy={pending}
        >
          {t(pending ? 'profilePage.saving' : 'profilePage.submit')}
        </Button>
      </div>
    </form>
  )
}
