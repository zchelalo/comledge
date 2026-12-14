import type {
  useArticleQuery,
  usePublishArticleMutation,
  useUpdateArticleMutation,
} from '@/modules/article/application/articles'
import type {
  ArticleDetail,
  ArticleMutationResult,
} from '@/modules/article/domain/types'
import type { ArticleDraft } from '@/modules/article/presentation/pages/article-detail-page/use-article-draft'
import type { ArticleInlineImages } from '@/modules/article/presentation/pages/article-detail-page/use-article-inline-images'
import {
  isDraftConfirmed,
  isDraftReadBack,
  isPublishConfirmed,
  isPublishReadBack,
  jsonEquals,
} from '@/modules/article/presentation/utils/publish-verification'
import { ApiError } from '@/shared/http/api-error'

// Saving and publishing share the base captured before the first await and the
// same verification: the response must describe the content that was sent, and
// the following read must still return it.
export function useArticleContentMutations({
  detail,
  draft,
  editable,
  images,
  publish,
  query,
  update,
}: {
  detail?: ArticleDetail
  draft: ArticleDraft
  editable: boolean
  images: ArticleInlineImages
  publish: ReturnType<typeof usePublishArticleMutation>
  query: ReturnType<typeof useArticleQuery>
  update: ReturnType<typeof useUpdateArticleMutation>
}) {
  const saveCurrent = async () => {
    if (!detail) return
    const atRevision = draft.revision.current
    const source = { json: draft.content.json, text: draft.content.text }
    const baseAtStart = draft.base.current ?? {
      revision: detail.version.revision,
      versionId: detail.version.id,
    }
    let resolved = await images.resolveContent(source)
    let snapshot = {
      title: draft.title,
      contentJson: resolved.json,
      contentText: resolved.text,
    }
    if (
      !draft.dirty &&
      snapshot.title === detail.version.title &&
      jsonEquals(snapshot.contentJson, detail.version.contentJson) &&
      snapshot.contentText === detail.version.contentText
    )
      return
    let result: ArticleMutationResult
    try {
      result = await update.mutateAsync({
        base: baseAtStart,
        input: snapshot,
      })
    } catch (error) {
      if (
        !(error instanceof ApiError) ||
        error.code !== 'article_file_not_ready'
      ) {
        throw error
      }
      if (!(await images.recoverExpiredInlineImages(source))) throw error
      resolved = await images.resolveContent(source)
      snapshot = {
        title: draft.title,
        contentJson: resolved.json,
        contentText: resolved.text,
      }
      result = await update.mutateAsync({
        base: baseAtStart,
        input: snapshot,
      })
    }
    if (!isDraftConfirmed(result, snapshot)) {
      throw new ApiError({
        code: 'draft_not_confirmed',
        message: 'the saved draft does not match the submitted content',
        status: 409,
      })
    }
    draft.base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
    const { data } = await query.refetch()
    if (!data || !isDraftReadBack(data, snapshot)) {
      throw new ApiError({
        code: 'draft_not_confirmed',
        message: 'the saved draft was not returned by the following read',
        status: 409,
      })
    }
    const visible = draft.applySavedVersion(data.version, atRevision)
    if (visible) images.releaseImages(source.json, visible.json)
  }

  const publishCurrent = async () => {
    if (!detail) return
    const atRevision = draft.revision.current
    const source = { json: draft.content.json, text: draft.content.text }
    const baseAtStart = draft.base.current ?? {
      revision: detail.version.revision,
      versionId: detail.version.id,
    }
    let resolved = await images.resolveContent(source)
    const changed =
      draft.dirty ||
      draft.title !== detail.version.title ||
      resolved.text !== detail.version.contentText ||
      !jsonEquals(resolved.json, detail.version.contentJson)
    let snapshot =
      editable && changed
        ? {
            title: draft.title,
            contentJson: resolved.json,
            contentText: resolved.text,
          }
        : undefined
    let result: ArticleMutationResult
    try {
      result = await publish.mutateAsync(
        snapshot ? { base: baseAtStart, input: snapshot } : undefined,
      )
    } catch (error) {
      if (
        !snapshot ||
        !(error instanceof ApiError) ||
        error.code !== 'article_file_not_ready'
      ) {
        throw error
      }
      if (!(await images.recoverExpiredInlineImages(source))) throw error
      resolved = await images.resolveContent(source)
      snapshot = {
        title: draft.title,
        contentJson: resolved.json,
        contentText: resolved.text,
      }
      result = await publish.mutateAsync({ base: baseAtStart, input: snapshot })
    }
    if (!isPublishConfirmed(result, snapshot)) {
      throw new ApiError({
        code: 'publish_not_confirmed',
        message: 'the published version does not match the submitted content',
        status: 409,
      })
    }
    draft.base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
    const { data } = await query.refetch()
    if (!data || !isPublishReadBack(data, snapshot)) {
      throw new ApiError({
        code: 'publish_not_confirmed',
        message: 'the published version was not returned by the following read',
        status: 409,
      })
    }
    if (snapshot) {
      const visible = draft.applySavedVersion(data.version, atRevision)
      if (visible) images.releaseImages(source.json, visible.json)
    }
  }

  return { publishCurrent, saveCurrent }
}
