import { zodResolver } from '@hookform/resolvers/zod'
import { useNavigate } from '@tanstack/react-router'
import type { FieldErrors } from 'react-hook-form'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { z } from 'zod'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Namespace } from '@/i18n/namespace'
import { useSignInMutation } from '@/modules/auth/application/session'
import {
  AuthField,
  AuthFieldLabel,
  AuthFormShell,
} from '@/modules/auth/presentation/components/auth-form'
import styles from '@/modules/auth/presentation/components/sign-in-form/sign-in-form.module.css'
import {
  getAuthenticationErrorMessages,
  getFormErrorMessages,
  showAuthErrors,
} from '@/modules/auth/presentation/utils/form-errors'

const schema = z.object({
  email: z.email({ error: 'emailInvalid' }),
  password: z.string().min(1, { error: 'passwordRequired' }),
})
type Values = z.infer<typeof schema>

export function safeRedirect(value: unknown) {
  return typeof value === 'string' &&
    value.startsWith('/') &&
    !value.startsWith('//')
    ? value
    : '/'
}

export function SignInForm({ redirect }: { redirect?: string }) {
  const { t } = useTranslation(Namespace.Auth)
  const navigate = useNavigate()
  const signIn = useSignInMutation()
  const form = useForm<Values>({
    defaultValues: { email: '', password: '' },
    resolver: zodResolver(schema),
  })

  const invalid = (errors: FieldErrors<Values>) =>
    showAuthErrors(getFormErrorMessages(errors).map((message) => t(message)))
  const submit = form.handleSubmit(async (values) => {
    try {
      await signIn.mutateAsync(values)
      await navigate({ to: safeRedirect(redirect) })
    } catch (error) {
      showAuthErrors(getAuthenticationErrorMessages(error, t('requestFailed')))
    }
  }, invalid)

  return (
    <AuthFormShell className={styles.root} onSubmit={submit}>
      <header className={styles.header}>
        <Title
          variant='h2'
          typographySize='extraLarge3'
          typographyWeight='bold'
        >
          {t('formTitle')}
        </Title>
        <Text className={styles.description} typographySize='medium'>
          {t('formDescription')}
        </Text>
      </header>
      <AuthField>
        <AuthFieldLabel htmlFor='email'>{t('emailLabel')}</AuthFieldLabel>
        <InputText
          id='email'
          autoComplete='email'
          placeholder={t('emailPlaceholder')}
          error={Boolean(form.formState.errors.email)}
          aria-invalid={Boolean(form.formState.errors.email)}
          {...form.register('email')}
        />
      </AuthField>
      <AuthField>
        <AuthFieldLabel htmlFor='password'>{t('passwordLabel')}</AuthFieldLabel>
        <InputText
          id='password'
          autoComplete='current-password'
          placeholder={t('passwordPlaceholder')}
          isPasswordField
          error={Boolean(form.formState.errors.password)}
          aria-invalid={Boolean(form.formState.errors.password)}
          {...form.register('password')}
        />
      </AuthField>
      <Button
        fullWidth
        type='submit'
        variant='default'
        disabled={signIn.isPending}
        aria-busy={signIn.isPending}
      >
        {t(signIn.isPending ? 'signingIn' : 'signIn')}
      </Button>
      <Text className={styles.securityNote} typographySize='small'>
        <span aria-hidden='true' className={styles.securityDot} />
        {t('securityNote')}
      </Text>
    </AuthFormShell>
  )
}
