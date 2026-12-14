import { useNavigate } from '@tanstack/react-router'
import { type RefObject, useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Namespace } from '@/i18n/namespace'
import { useCreateArticleMutation } from '@/modules/article/application/articles'
import {
  deleteArticleFile,
  uploadArticleImage,
} from '@/modules/article/application/files'
import type { ArticleInput } from '@/modules/article/domain/types'
import { resolveArticleSubmission } from '@/modules/article/presentation/components/article-form/document'
import type { ArticleFormHandle } from '@/modules/article/presentation/components/article-form/types'
import {
  contentMatches,
  reuploadExpiredImages,
  saveCreatedDocument,
  verifySavedContent,
} from '@/modules/article/presentation/pages/article-create-page/create-attempt-content'
import {
  type CreateAttemptSession,
  canStartNewAttempt,
  clearStoredAttempt,
  isUnresolvedRejection,
  persistAttempt,
  readStoredAttempt,
} from '@/modules/article/presentation/pages/article-create-page/create-attempt-session'
import { articleErrorMessageKey } from '@/modules/article/presentation/utils/article-errors'
import { ApiError } from '@/shared/http/api-error'
import { toast } from '@/shared/utils/toast'

// The attempt survives reloads and retries, so the key, the exact request body,
// and the confirmed article stay together: a retry can never start a new one.
export function useCreateArticleAttempt({
  actorId,
  formRef,
}: {
  actorId?: string
  formRef: RefObject<ArticleFormHandle | null>
}) {
  const { t } = useTranslation(Namespace.Article)
  const navigate = useNavigate()
  const create = useCreateArticleMutation()
  const sessionRef = useRef<CreateAttemptSession>({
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
  // Covers the whole attempt, not just the POST: uploads, the document patch,
  // verification, and partial cleanup keep the form and its notices blocked.
  const [inFlight, setInFlight] = useState(false)

  const persist = (session: CreateAttemptSession, postInput: ArticleInput) =>
    persistAttempt({
      actorId,
      postInput,
      session,
      storage: window.sessionStorage,
    })

  const clearAttempt = () => {
    clearStoredAttempt({ actorId, storage: window.sessionStorage })
  }

  useEffect(() => {
    if (restoredRef.current || !actorId) return
    restoredRef.current = true
    const stored = readStoredAttempt({
      actorId,
      storage: window.sessionStorage,
    })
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

  const finish = (slug: string) => {
    formRef.current?.clearPendingImages()
    clearAttempt()
    toast.success(t('articles.feedback.created'))
    void navigate({
      to: '/articles/$articleSlug',
      params: { articleSlug: slug },
    })
  }

  const runSave = async () => {
    const session = sessionRef.current
    const input = session.input
    if (!input) return
    if (session.inFlight) return
    session.inFlight = true
    setInFlight(true)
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
        json: input.contentJson,
        text: input.contentText,
      }
      const postInput: ArticleInput = {
        ...input,
        contentJson: outgoing.json,
        contentText: outgoing.text,
      }
      let created = session.created
      if (!created) {
        if (!session.idempotencyKey) {
          session.idempotencyKey = crypto.randomUUID()
        }
        if (!persist(session, postInput)) {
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
        persist(session, postInput)
      }
      const images = snapshot?.images ?? []
      for (const image of images) {
        if (session.uploaded[image.tempId]) continue
        const uploaded = await uploadArticleImage(created.id, image.file)
        session.uploaded[image.tempId] = uploaded.fileId
        persist(session, postInput)
      }
      if (snapshot && images.length > 0 && !session.contentSaved) {
        let result = await saveCreatedDocument({
          created,
          snapshot,
          title: input.title,
          uploaded: session.uploaded,
        })
        if (!result) {
          const recoveredImages = await reuploadExpiredImages({
            articleId: created.id,
            persist: () => persist(session, postInput),
            session,
            snapshot,
          })
          if (!recoveredImages) {
            throw new Error('article images are no longer available')
          }
          result = await saveCreatedDocument({
            created,
            snapshot,
            title: input.title,
            uploaded: session.uploaded,
          })
          if (!result) {
            throw new Error('article images could not be re-attached')
          }
        }
        const final = resolveArticleSubmission(snapshot, session.uploaded)
        if (!final || !contentMatches(result.version, final)) {
          throw new Error('the saved document does not match the submission')
        }
        session.contentSaved = true
        persist(session, postInput)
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
      if (await verifySavedContent({ session })) {
        finish(session.created.slug)
        return
      }
      setPartial({ id: session.created.id, slug: session.created.slug })
    } finally {
      session.inFlight = false
      setInFlight(false)
    }
  }

  const save = async (input: ArticleInput) => {
    // Never swap the input of an attempt that is still running.
    if (sessionRef.current.inFlight) return
    sessionRef.current.input = input
    await runSave()
  }

  const leavePartial = async () => {
    const session = sessionRef.current
    if (!partial || session.inFlight) return
    session.inFlight = true
    setInFlight(true)
    try {
      if (await verifySavedContent({ session })) {
        finish(partial.slug)
        return
      }
      let failed = false
      for (const fileId of Object.values(session.uploaded)) {
        try {
          await deleteArticleFile(partial.id, fileId)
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
      setInFlight(false)
    }
  }

  return {
    cleanupWarning,
    inFlight,
    leavePartial,
    manualCheck,
    partial,
    pending: create.isPending,
    recovered,
    resultUnavailable,
    runSave,
    save,
    uncertain,
  }
}
