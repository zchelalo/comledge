import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Label } from '@/components/atoms/label'
import { Text } from '@/components/atoms/text'
import { Namespace } from '@/i18n/namespace'
import type { UserProfileInput } from '@/modules/user/domain/types'
import styles from '@/modules/user/presentation/components/user-profile-form/user-profile-form.module.css'

const profileSchema = z.object({
  email: z.email(),
  firstName: z.string().trim().min(1).max(100),
  secondName: z.string().trim().max(100),
  firstLastName: z.string().trim().min(1).max(100),
  secondLastName: z.string().trim().max(100),
})

const emptyProfile: UserProfileInput = {
  email: '',
  firstLastName: '',
  firstName: '',
  secondLastName: '',
  secondName: '',
}

export function UserProfileForm({
  defaultValues = emptyProfile,
  formId,
  hideSubmit = false,
  onSubmit,
  pending,
  submitLabel,
}: {
  defaultValues?: UserProfileInput
  formId?: string
  hideSubmit?: boolean
  onSubmit: (values: UserProfileInput) => Promise<void>
  pending: boolean
  submitLabel: string
}) {
  const { t } = useTranslation(Namespace.User)
  const form = useForm<UserProfileInput>({
    defaultValues,
    resolver: zodResolver(profileSchema),
  })

  useEffect(() => form.reset(defaultValues), [defaultValues, form])

  return (
    <form
      id={formId}
      className={styles.root}
      noValidate
      onSubmit={form.handleSubmit(onSubmit)}
    >
      <div className={styles.fieldWide}>
        <Label htmlFor={`${formId ?? 'user'}-email`} typographyWeight='medium'>
          {t('form.email')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId ?? 'user'}-email`}
          type='email'
          autoComplete='email'
          error={Boolean(form.formState.errors.email)}
          {...form.register('email')}
        />
      </div>
      <div className={styles.field}>
        <Label
          htmlFor={`${formId ?? 'user'}-first-name`}
          typographyWeight='medium'
        >
          {t('form.firstName')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId ?? 'user'}-first-name`}
          autoComplete='given-name'
          error={Boolean(form.formState.errors.firstName)}
          {...form.register('firstName')}
        />
      </div>
      <div className={styles.field}>
        <Label
          htmlFor={`${formId ?? 'user'}-second-name`}
          typographyWeight='medium'
        >
          {t('form.secondName')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId ?? 'user'}-second-name`}
          error={Boolean(form.formState.errors.secondName)}
          {...form.register('secondName')}
        />
      </div>
      <div className={styles.field}>
        <Label
          htmlFor={`${formId ?? 'user'}-first-last-name`}
          typographyWeight='medium'
        >
          {t('form.firstLastName')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId ?? 'user'}-first-last-name`}
          autoComplete='family-name'
          error={Boolean(form.formState.errors.firstLastName)}
          {...form.register('firstLastName')}
        />
      </div>
      <div className={styles.field}>
        <Label
          htmlFor={`${formId ?? 'user'}-second-last-name`}
          typographyWeight='medium'
        >
          {t('form.secondLastName')}
        </Label>
        <InputText
          disabled={pending}
          id={`${formId ?? 'user'}-second-last-name`}
          error={Boolean(form.formState.errors.secondLastName)}
          {...form.register('secondLastName')}
        />
      </div>
      {Object.keys(form.formState.errors).length > 0 ? (
        <Text className={styles.error} role='alert' typographySize='small'>
          {t('form.validation')}
        </Text>
      ) : null}
      {!hideSubmit ? (
        <div className={styles.actions}>
          <Button type='submit' variant='default' disabled={pending}>
            {submitLabel}
          </Button>
        </div>
      ) : null}
    </form>
  )
}
