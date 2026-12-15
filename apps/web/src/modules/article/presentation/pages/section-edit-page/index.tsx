import { useNavigate, useParams } from '@tanstack/react-router'
import { ArrowLeft, Trash2 } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Title } from '@/components/atoms/title'
import { Dialog } from '@/components/molecules/dialog'
import { PageHeader } from '@/components/molecules/page-header'
import { Namespace } from '@/i18n/namespace'
import {
  useDeleteSectionMutation,
  useSectionDetailQuery,
  useUpdateSectionMutation,
} from '@/modules/article/application/sections'
import type { SectionInput } from '@/modules/article/domain/types'
import { SectionForm } from '@/modules/article/presentation/components/section-form'
import { sectionErrorMessageKey } from '@/modules/article/presentation/utils/section-errors'
import { toast } from '@/shared/utils/toast'
import styles from './section-edit-page.module.css'

export function SectionEditPage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const { sectionSlug = '' } = useParams({ strict: false }) as {
    sectionSlug?: string
  }
  const section = useSectionDetailQuery(sectionSlug)
  const sectionId = section.data?.id ?? ''
  const update = useUpdateSectionMutation(sectionId)
  const remove = useDeleteSectionMutation()
  const [confirm, setConfirm] = useState(false)
  const [confirmationName, setConfirmationName] = useState('')
  const values = useMemo<SectionInput | undefined>(
    () =>
      section.data
        ? {
            parentId: section.data.parentId ?? null,
            name: section.data.name,
            slug: section.data.slug,
            description: section.data.description,
            sortOrder: section.data.sortOrder,
          }
        : undefined,
    [section.data],
  )
  const back = () =>
    void navigate({
      to: '/sections',
      search: { cursor: undefined, limit: 20, q: undefined },
    })
  const save = async (input: SectionInput) => {
    try {
      await update.mutateAsync(input)
      toast.success(t('sections.feedback.updated'))
      if (input.slug !== sectionSlug) {
        void navigate({
          params: { sectionSlug: input.slug },
          replace: true,
          to: '/sections/$sectionSlug',
        })
      }
    } catch (error) {
      toast.error(t(sectionErrorMessageKey(error)))
    }
  }
  const deleteSection = async () => {
    try {
      await remove.mutateAsync(sectionId)
      toast.success(t('sections.feedback.deleted'))
      back()
    } catch (error) {
      toast.error(t(sectionErrorMessageKey(error)))
    }
  }

  if (section.isError) {
    return (
      <main className={styles.root}>
        <Text role='alert'>{t('sections.feedback.loadFailed')}</Text>
        <Button onClick={back}>{t('sections.actions.back')}</Button>
      </main>
    )
  }
  if (section.isLoading || !section.data || !values) {
    return (
      <main className={styles.root}>
        <Text>{t('sections.edit.loading')}</Text>
      </main>
    )
  }

  return (
    <main className={styles.root}>
      <button
        type='button'
        className={styles.back}
        disabled={update.isPending || remove.isPending}
        onClick={back}
      >
        <ArrowLeft /> {t('sections.actions.back')}
      </button>
      <PageHeader
        title={section.data.name}
        description={t('sections.edit.description', {
          slug: section.data.slug,
        })}
      />
      <div className={styles.sections}>
        <section className={styles.section}>
          <div className={styles.heading}>
            <Title variant='h2' typographySize='extraLarge'>
              {t('sections.form.title')}
            </Title>
            <Text>{t('sections.form.descriptionHelp')}</Text>
          </div>
          <SectionForm
            defaultValues={values}
            excludeSectionId={section.data.id}
            formId='edit-section'
            onSubmit={save}
            pending={update.isPending}
            submitLabel={t('sections.actions.save')}
          />
        </section>
        <section className={styles.danger}>
          <div className={styles.dangerContent}>
            <div className={styles.heading}>
              <Title variant='h2' typographySize='large'>
                {t('sections.security.title')}
              </Title>
              <Text>{t('sections.security.description')}</Text>
            </div>
            <div className={styles.securityActions}>
              <Button
                appearance='outlined'
                variant='danger'
                onClick={() => setConfirm(true)}
              >
                <Trash2 /> {t('sections.actions.delete')}
              </Button>
            </div>
          </div>
        </section>
      </div>
      <Dialog
        dismissible={!remove.isPending}
        open={confirm}
        onClose={() => {
          setConfirm(false)
          setConfirmationName('')
        }}
        title={t('sections.confirm.delete.title')}
        description={t('sections.confirm.delete.description', {
          name: section.data.name,
        })}
      >
        <div className={styles.confirmName}>
          <Text>{t('sections.confirm.delete.namePrompt')}</Text>
          <InputText
            disabled={remove.isPending}
            value={confirmationName}
            onChange={(event) => setConfirmationName(event.target.value)}
            placeholder={section.data.name}
            aria-label={t('sections.confirm.delete.nameLabel')}
          />
        </div>
        <div className={styles.dialogActions}>
          <Button
            appearance='outlined'
            disabled={remove.isPending}
            onClick={() => {
              setConfirm(false)
              setConfirmationName('')
            }}
          >
            {t('sections.actions.cancel')}
          </Button>
          <Button
            variant='danger'
            disabled={
              remove.isPending || confirmationName !== section.data.name
            }
            onClick={() => void deleteSection()}
          >
            {t('sections.actions.delete')}
          </Button>
        </div>
      </Dialog>
    </main>
  )
}
