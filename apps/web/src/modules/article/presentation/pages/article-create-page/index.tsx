import { useNavigate } from '@tanstack/react-router'
import { FileUp } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { Text } from '@/components/atoms/text'
import { PageHeader } from '@/components/molecules/page-header'
import { RowActionsMenu } from '@/components/molecules/row-actions-menu'
import { Namespace } from '@/i18n/namespace'
import { articleApi } from '@/modules/article/adapters/http'
import {
  uploadArticleImage,
  useCreatableArticleTypeSelectOptions,
  useCreateArticleMutation,
} from '@/modules/article/application/articles'
import type { ArticleInput } from '@/modules/article/domain/types'
import {
  ArticleForm,
  type ArticleFormHandle,
  type ArticleSubmissionSnapshot,
  resolveArticleSubmission,
} from '@/modules/article/presentation/components/article-form'
import { SectionsButton } from '@/modules/article/presentation/components/sections-button'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { emptyArticleSearch } from '@/modules/article/presentation/utils/article-search'
import {
  clearCreateAttempt,
  readCreateAttempt,
  writeCreateAttempt,
} from '@/modules/article/presentation/utils/create-attempt-storage'
import { jsonEquals } from '@/modules/article/presentation/utils/publish-verification'
import { useCurrentUserQuery } from '@/modules/user/application/current-user'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'
import styles from './article-create-page.module.css'

// These rejections are safe to recover from: the create transaction rolls back
// the reservation, so no article was committed and a new key cannot duplicate
// one. `article_type_not_found`, `article_not_found`, and `forbidden` are
// deliberately excluded because a replay can also produce them.
const resettableCreateErrors = new Set([
  'invalid_slug',
  'invalid_title',
  'invalid_idempotency_key',
  'section_not_found',
  'article_level_not_found',
])

function canStartNewAttempt(error: unknown) {
  return error instanceof ApiError && resettableCreateErrors.has(error.code)
}

// A final rejection that leaves the outcome unresolved: permissions, visibility,
// or an unexpected conflict. Keep the attempt and offer a manual check.
function isUnresolvedRejection(error: unknown) {
  return error instanceof ApiError && error.status >= 400 && error.status < 500
}

type SaveSession = {
  contentSaved: boolean
  created?: { id: string; revision: number; slug: string; versionId: string }
  idempotencyKey?: string
  inFlight: boolean
  input?: ArticleInput
  snapshot?: ArticleSubmissionSnapshot | null
  uploaded: Record<string, string>
}

function contentMatches(
  version: { content_json: unknown; content_text: string },
  content: { json: unknown; text: string },
) {
  return (
    version.content_text === content.text &&
    jsonEquals(version.content_json, content.json)
  )
}

export function ArticleCreatePage() {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleMutation()
  const types = useCreatableArticleTypeSelectOptions()
  const currentUser = useCurrentUserQuery()
  const actorId = currentUser.data?.id
  const formRef = useRef<ArticleFormHandle>(null)
  const sessionRef = useRef<SaveSession>({
    contentSaved: false,
    inFlight: false,
    uploaded: {},
  })
  const restoredRef = useRef(false)
  const [partial, setPartial] = useState<{ id: string; slug: string } | null>(
    null,
  )
  const [cleanupWarning, setCleanupWarning] = useState(false)
  const [uncertain, setUncertain] = useState(false)
  const [resultUnavailable, setResultUnavailable] = useState(false)
  const [manualCheck, setManualCheck] = useState(false)
  const [recovered, setRecovered] = useState(false)
  const [hasOpenedForm, setHasOpenedForm] = useState(false)

  const available =
    !types.isLoading && !types.isError && types.options.length > 0
  const unavailable =
    !types.isLoading && !types.isError && types.options.length === 0

  useEffect(() => {
    if (available) setHasOpenedForm(true)
  }, [available])

  useEffect(() => {
    // Only deny entry before the form is open. Once editing started, a failed
    // or empty refresh keeps the draft mounted instead of redirecting.
    if (!hasOpenedForm && unavailable) {
      void navigate({
        to: '/articles',
        search: emptyArticleSearch(),
        replace: true,
      })
    }
  }, [hasOpenedForm, navigate, unavailable])

  const persistAttempt = (
    session: SaveSession,
    postInput: ArticleInput,
  ): boolean => {
    if (!actorId || !session.idempotencyKey) return false
    try {
      writeCreateAttempt(window.sessionStorage, {
        version: 1,
        actorId,
        idempotencyKey: session.idempotencyKey,
        input: postInput,
        created: session.created,
        uploaded: session.uploaded,
        contentSaved: session.contentSaved,
      })
      return true
    } catch {
      return false
    }
  }

  const clearAttempt = () => {
    if (!actorId) return
    try {
      clearCreateAttempt(window.sessionStorage, actorId)
    } catch {
      // A storage failure must not block finishing a verified creation.
    }
  }

  useEffect(() => {
    if (restoredRef.current || !actorId) return
    restoredRef.current = true
    let stored: ReturnType<typeof readCreateAttempt> = null
    try {
      stored = readCreateAttempt(window.sessionStorage, actorId)
    } catch {
      stored = null
    }
    if (!stored) return
    const session = sessionRef.current
    session.idempotencyKey = stored.idempotencyKey
    session.input = stored.input
    session.created = stored.created
    session.uploaded = stored.uploaded
    session.contentSaved = stored.contentSaved
    // No local files survive a reload, so a recovered session replays the stored
    // POST only and never tries to upload or patch the missing images.
    session.snapshot = null
    setRecovered(true)
  }, [actorId])

  const verifySaved = async (session: SaveSession): Promise<boolean> => {
    const created = session.created
    const snapshot = session.snapshot
    if (!created || !snapshot) return false
    const final = resolveArticleSubmission(snapshot, session.uploaded)
    if (!final) return false
    try {
      const detail = await articleApi.getArticle(created.id)
      if (contentMatches(detail.version, final)) {
        session.contentSaved = true
        return true
      }
    } catch {
      // Verification is not possible; keep the operation uncertain.
    }
    return false
  }

  const finish = (slug: string) => {
    formRef.current?.clearPendingImages()
    clearAttempt()
    toast.success(t('articles.feedback.created'))
    void navigate({
      to: '/articles/$articleSlug',
      params: { articleSlug: slug },
    })
  }

  const saveDocument = async (
    created: NonNullable<SaveSession['created']>,
    snapshot: ArticleSubmissionSnapshot,
    title: string,
    uploaded: Record<string, string>,
  ) => {
    const final = resolveArticleSubmission(snapshot, uploaded)
    if (!final) throw new Error('unresolved article images')
    try {
      return await articleApi.updateArticle(
        created.id,
        {
          content_json: final.json,
          content_text: final.text,
          title,
        },
        { revision: created.revision, versionId: created.versionId },
      )
    } catch (error) {
      if (
        error instanceof ApiError &&
        error.code === 'article_file_not_ready'
      ) {
        return null
      }
      throw error
    }
  }

  // Cleanup may have removed a confirmed inline image while the editor was open.
  // Re-upload it only when the local file is still available and the endpoint
  // confirms it is gone; any uncertain answer leaves the attempt untouched.
  const reuploadExpiredImages = async (
    session: SaveSession,
    snapshot: ArticleSubmissionSnapshot,
    articleId: string,
    postInput: ArticleInput,
  ) => {
    let recovered = false
    for (const image of snapshot.images) {
      const fileId = session.uploaded[image.tempId]
      if (!fileId) continue
      let missing = false
      try {
        await articleApi.getArticleFile(articleId, fileId)
      } catch (error) {
        if (
          error instanceof ApiError &&
          error.code === 'article_file_not_found'
        ) {
          missing = true
        } else {
          return false
        }
      }
      if (!missing) continue
      const uploaded = await uploadArticleImage(articleId, image.file)
      session.uploaded[image.tempId] = uploaded.fileId
      persistAttempt(session, postInput)
      recovered = true
    }
    return recovered
  }

  const save = async (input: ArticleInput) => {
    sessionRef.current.input = input
    await runSave()
  }

  const runSave = async () => {
    const session = sessionRef.current
    const input = session.input
    if (!input) return
    if (session.inFlight) return
    session.inFlight = true
    setCleanupWarning(false)
    try {
      if (session.contentSaved && session.created) {
        finish(session.created.slug)
        return
      }
      if (session.snapshot === undefined) {
        session.snapshot = formRef.current?.prepareSubmission() ?? null
      }
      const snapshot = session.snapshot
      const outgoing = snapshot?.outgoing ?? {
        json: input.content_json,
        text: input.content_text,
      }
      const postInput: ArticleInput = {
        ...input,
        content_json: outgoing.json,
        content_text: outgoing.text,
      }
      let created = session.created
      if (!created) {
        if (!session.idempotencyKey) {
          session.idempotencyKey = crypto.randomUUID()
        }
        if (!persistAttempt(session, postInput)) {
          // Without durable recovery a lost response could duplicate the
          // article, so the request must not start.
          setUncertain(true)
          return
        }
        const result = await create.mutateAsync({
          idempotencyKey: session.idempotencyKey,
          input: postInput,
        })
        created = {
          id: result.article.id,
          revision: result.version.revision,
          slug: result.article.slug,
          versionId: result.version.id,
        }
        session.created = created
        persistAttempt(session, postInput)
      }
      const images = snapshot?.images ?? []
      for (const image of images) {
        if (session.uploaded[image.tempId]) continue
        const uploaded = await uploadArticleImage(created.id, image.file)
        session.uploaded[image.tempId] = uploaded.fileId
        persistAttempt(session, postInput)
      }
      if (snapshot && images.length > 0 && !session.contentSaved) {
        let result = await saveDocument(
          created,
          snapshot,
          input.title,
          session.uploaded,
        )
        if (!result) {
          const recoveredImages = await reuploadExpiredImages(
            session,
            snapshot,
            created.id,
            postInput,
          )
          if (!recoveredImages) {
            throw new Error('article images are no longer available')
          }
          result = await saveDocument(
            created,
            snapshot,
            input.title,
            session.uploaded,
          )
          if (!result) {
            throw new Error('article images could not be re-attached')
          }
        }
        const final = resolveArticleSubmission(snapshot, session.uploaded)
        if (!final || !contentMatches(result.version, final)) {
          throw new Error('the saved document does not match the submission')
        }
        session.contentSaved = true
        persistAttempt(session, postInput)
      }
      finish(created.slug)
    } catch (error) {
      if (!session.created) {
        if (
          error instanceof ApiError &&
          error.code === 'idempotency_conflict'
        ) {
          // Never invent another key automatically; keep the form frozen and
          // the stored attempt available for a manual check.
          setUncertain(true)
          return
        }
        if (
          error instanceof ApiError &&
          error.code === 'idempotency_result_unavailable'
        ) {
          // The original response cannot be reproduced and retrying will not
          // change that, so offer a manual check without clearing the attempt.
          setResultUnavailable(true)
          return
        }
        if (canStartNewAttempt(error)) {
          // The API rejected the request without committing anything: let the
          // user fix the form and start a new attempt. After a reload the form
          // is empty, so restore the stored draft text (never local files).
          // Every blocking notice from an earlier attempt must be cleared, or
          // the form would stay frozen after an uncertain or manual check.
          const restore = recovered ? session.input : undefined
          session.snapshot = undefined
          session.contentSaved = false
          session.idempotencyKey = undefined
          clearAttempt()
          setUncertain(false)
          setManualCheck(false)
          setResultUnavailable(false)
          setRecovered(false)
          if (restore) formRef.current?.hydrate(restore)
          toast.error(t(articleErrorMessageKey(error)))
          return
        }
        if (isUnresolvedRejection(error)) {
          // Permissions, visibility, or an unexpected conflict: keep the attempt
          // and let the person check the article list manually.
          setManualCheck(true)
          return
        }
        // Transport failure, timeout, or server error: the outcome is unknown,
        // so retry the exact same request and keep the form frozen.
        setUncertain(true)
        return
      }
      if (await verifySaved(session)) {
        finish(session.created.slug)
        return
      }
      setPartial({ id: session.created.id, slug: session.created.slug })
    } finally {
      session.inFlight = false
    }
  }

  const leavePartial = async () => {
    const session = sessionRef.current
    if (!partial || session.inFlight) return
    session.inFlight = true
    try {
      if (await verifySaved(session)) {
        finish(partial.slug)
        return
      }
      let failed = false
      for (const fileId of Object.values(session.uploaded)) {
        try {
          await articleApi.deleteArticleFile(partial.id, fileId)
        } catch {
          failed = true
        }
      }
      if (failed) {
        setCleanupWarning(true)
        return
      }
      finish(partial.slug)
    } finally {
      session.inFlight = false
    }
  }

  if (!hasOpenedForm && types.isLoading) {
    return (
      <main className={styles.root}>
        <PageHeader
          title={t('articles.create.title')}
          description={t('articles.create.description')}
          actions={
            <div className={styles.headerActions}>
              <SectionsButton />
            </div>
          }
        />
        <section className={styles.content}>
          <Text>{t('articles.select.loading')}</Text>
        </section>
      </main>
    )
  }
  if (!hasOpenedForm && types.isError) {
    return (
      <main className={styles.root}>
        <PageHeader
          title={t('articles.create.title')}
          description={t('articles.create.description')}
          actions={
            <div className={styles.headerActions}>
              <SectionsButton />
            </div>
          }
        />
        <section className={styles.content}>
          <Text>{t('articles.select.error')}</Text>
          <Button appearance='outlined' onClick={() => void types.refetch()}>
            {t('articles.select.retry')}
          </Button>
        </section>
      </main>
    )
  }
  if (!hasOpenedForm && unavailable) {
    return null
  }
  return (
    <main className={styles.root}>
      <PageHeader
        title={t('articles.create.title')}
        description={t('articles.create.description')}
        actions={
          <div className={styles.headerActions}>
            <SectionsButton />
            <RowActionsMenu label={t('articles.actions.more')}>
              <button
                type='button'
                disabled={
                  partial !== null ||
                  uncertain ||
                  resultUnavailable ||
                  manualCheck ||
                  recovered
                }
                onClick={() => formRef.current?.openImport()}
              >
                <FileUp /> {t('articles.import.action')}
              </button>
            </RowActionsMenu>
          </div>
        }
      />
      <section className={styles.content}>
        {partial ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.partial')}</Text>
            <Button appearance='outlined' onClick={() => void leavePartial()}>
              {t('articles.create.continueWithoutImages')}
            </Button>
          </div>
        ) : null}
        {uncertain ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.uncertain')}</Text>
          </div>
        ) : null}
        {resultUnavailable ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.resultUnavailable')}</Text>
            <Button
              appearance='outlined'
              onClick={() =>
                void navigate({
                  to: '/articles',
                  search: emptyArticleSearch(),
                })
              }
            >
              {t('articles.create.resultUnavailableAction')}
            </Button>
          </div>
        ) : null}
        {manualCheck ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.manualCheck')}</Text>
            <Button
              appearance='outlined'
              onClick={() =>
                void navigate({
                  to: '/articles',
                  search: emptyArticleSearch(),
                })
              }
            >
              {t('articles.create.manualCheckAction')}
            </Button>
          </div>
        ) : null}
        {recovered ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.recovered')}</Text>
          </div>
        ) : null}
        {cleanupWarning ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.cleanupFailed')}</Text>
          </div>
        ) : null}
        {types.isError ? (
          <div className={styles.notice} role='alert'>
            <Text>{t('articles.create.availabilityError')}</Text>
            <Button appearance='outlined' onClick={() => void types.refetch()}>
              {t('articles.select.retry')}
            </Button>
          </div>
        ) : null}
        {unavailable ? (
          <div className={styles.notice} role='status'>
            <Text>{t('articles.create.availabilityEmpty')}</Text>
          </div>
        ) : null}
        <ArticleForm
          ref={formRef}
          onSubmit={save}
          onRetry={() => void runSave()}
          pending={create.isPending}
          availabilityConfirmed={available}
          locked={
            partial !== null ||
            uncertain ||
            resultUnavailable ||
            manualCheck ||
            recovered
          }
          retrying={
            partial !== null ||
            uncertain ||
            resultUnavailable ||
            manualCheck ||
            recovered
          }
        />
      </section>
    </main>
  )
}
