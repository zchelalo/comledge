import type { JSONContent } from '@tiptap/react'
import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import {
  getArticleFile,
  resolveArticleFileUrl,
  uploadArticleImage,
} from '@/modules/article/application/files'
import { ArticleLocalError } from '@/modules/article/domain/errors'
import {
  collectArticleFileIds,
  collectArticleTempIds,
  replaceArticleTempImages,
  replaceKnownArticleTempImages,
} from '@/modules/article/presentation/components/article-form/document'
import { ApiError } from '@/shared/http/api-error'

export type ArticleInlineImages = ReturnType<typeof useArticleInlineImages>

// This hook owns the temporary and confirmed image maps, so callers never
// mutate them directly and a late editor update cannot drop a confirmation.
export function useArticleInlineImages({ articleId }: { articleId: string }) {
  const pendingImagesRef = useRef(
    new Map<string, { file: File; url: string }>(),
  )
  const uploadedRef = useRef<Record<string, string>>({})
  const [previews, setPreviews] = useState<Record<string, string>>({})
  const [filePreviews, setFilePreviews] = useState<Record<string, string>>({})
  const filePreviewsRef = useRef<Record<string, string>>({})
  useEffect(() => {
    filePreviewsRef.current = filePreviews
  }, [filePreviews])
  const handleFilePreviewLoaded = useCallback((fileId: string) => {
    const url = filePreviewsRef.current[fileId]
    if (!url) return
    delete filePreviewsRef.current[fileId]
    URL.revokeObjectURL(url)
    setFilePreviews((current) => {
      if (!(fileId in current)) return current
      const next = { ...current }
      delete next[fileId]
      return next
    })
  }, [])
  const resolveImage = useCallback(
    (fileId: string) => resolveArticleFileUrl(articleId, fileId),
    [articleId],
  )
  const imageAdapter = useMemo(
    () =>
      articleId
        ? {
            previews,
            resolve: resolveImage,
            filePreviews,
            onFilePreviewLoaded: handleFilePreviewLoaded,
          }
        : undefined,
    [filePreviews, handleFilePreviewLoaded, articleId, previews, resolveImage],
  )
  const captureImage = useCallback(
    async (file: File, meta: { alt: string; decorative: boolean }) => {
      const tempId = crypto.randomUUID()
      const url = URL.createObjectURL(file)
      pendingImagesRef.current.set(tempId, { file, url })
      setPreviews((current) => ({ ...current, [tempId]: url }))
      return {
        alt: meta.alt,
        decorative: meta.decorative,
        previewUrl: url,
        tempId,
      }
    },
    [],
  )

  useEffect(
    () => () => {
      for (const value of pendingImagesRef.current.values()) {
        URL.revokeObjectURL(value.url)
      }
      pendingImagesRef.current.clear()
      for (const url of Object.values(filePreviewsRef.current)) {
        URL.revokeObjectURL(url)
      }
    },
    [],
  )
  const resolveContent = useCallback(
    async (source: { json: JSONContent; text: string }) => {
      const present = collectArticleTempIds(source.json)
      if (present.size === 0) return source
      const images = Array.from(
        pendingImagesRef.current,
        ([tempId, value]) => ({ file: value.file, tempId }),
      ).filter((image) => present.has(image.tempId))
      for (const image of images) {
        if (uploadedRef.current[image.tempId]) continue
        const uploaded = await uploadArticleImage(articleId, image.file)
        uploadedRef.current[image.tempId] = uploaded.fileId
      }
      const json = replaceArticleTempImages(source.json, uploadedRef.current)
      if (!json) {
        throw new ArticleLocalError(
          'unresolved_images',
          'an image could not be attached',
        )
      }
      return { json, text: source.text }
    },
    [articleId],
  )
  // Cleanup may remove a confirmed inline image while the editor is open. When
  // the write reports an unavailable file, re-upload it only if its local file
  // is still present and the endpoint confirms it is gone.
  const recoverExpiredInlineImages = useCallback(
    async (source: { json: JSONContent; text: string }) => {
      const present = collectArticleTempIds(source.json)
      let recovered = false
      for (const tempId of present) {
        const fileId = uploadedRef.current[tempId]
        if (!fileId) continue
        let missing = false
        try {
          await getArticleFile(articleId, fileId)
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
        const local = pendingImagesRef.current.get(tempId)
        if (!local) return false
        const uploaded = await uploadArticleImage(articleId, local.file)
        uploadedRef.current[tempId] = uploaded.fileId
        recovered = true
      }
      return recovered
    },
    [articleId],
  )
  // Keeps the local preview alive under the confirmed file id until the
  // authenticated URL loads. Only files still present in the visible document
  // keep a preview; an image removed while saving is revoked right away.
  const releaseImages = useCallback(
    (savedJson: JSONContent, visibleJson: JSONContent) => {
      const saved = collectArticleTempIds(savedJson)
      const visibleFileIds = collectArticleFileIds(visibleJson)
      const moved: Record<string, string> = {}
      for (const tempId of saved) {
        const fileId = uploadedRef.current[tempId]
        const value = pendingImagesRef.current.get(tempId)
        if (value) pendingImagesRef.current.delete(tempId)
        // Keep the temporary-id -> confirmed-file mapping so an editor update
        // that still carries the temporary node (or a later publish) can resolve
        // it to the same confirmed file instead of failing.
        if (!value) continue
        if (fileId && visibleFileIds.has(fileId)) {
          moved[fileId] = value.url
        } else {
          URL.revokeObjectURL(value.url)
        }
      }
      if (Object.keys(moved).length > 0) {
        setFilePreviews((current) => ({ ...current, ...moved }))
      }
      setPreviews((current) => {
        const next = { ...current }
        for (const tempId of saved) delete next[tempId]
        return next
      })
    },
    [],
  )
  const applyKnownImages = useCallback(
    (json: JSONContent) =>
      replaceKnownArticleTempImages(json, uploadedRef.current),
    [],
  )

  return {
    applyKnownImages,
    captureImage,
    imageAdapter,
    recoverExpiredInlineImages,
    releaseImages,
    resolveContent,
  }
}
