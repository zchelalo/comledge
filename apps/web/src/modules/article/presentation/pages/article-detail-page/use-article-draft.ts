import type { JSONContent } from '@tiptap/react'
import { useCallback, useEffect, useRef, useState } from 'react'
import type {
  ArticleDetail,
  ArticleMutationResult,
} from '@/modules/article/domain/types'

function versionSignature(version: {
  id: string
  revision: number
  title: string
  contentText: string
  contentJson: unknown
}) {
  return `${version.id}:${version.revision}:${version.title}:${version.contentText}:${JSON.stringify(version.contentJson)}`
}

export type ArticleDraft = ReturnType<typeof useArticleDraft>

// The local draft owns what the editor shows and the base it was loaded from.
// A refetch only hydrates while the draft is clean, so a late response can never
// overwrite edits that are still unsaved.
export function useArticleDraft({
  applyKnownImages,
  data,
  readEditorDocument,
}: {
  applyKnownImages: (json: JSONContent) => JSONContent
  data?: ArticleDetail
  readEditorDocument: () => { json: JSONContent; text: string } | null
}) {
  const [title, setTitle] = useState('')
  const [content, setContent] = useState<{ json: JSONContent; text: string }>({
    json: { type: 'doc', content: [] },
    text: '',
  })
  const [dirty, setDirty] = useState(false)
  const appliedVersion = useRef('')
  const base = useRef<{ revision: number; versionId: string } | null>(null)
  const revision = useRef(0)

  useEffect(() => {
    if (!data || dirty) return
    const version = data.version
    const signature = versionSignature(version)
    if (appliedVersion.current === signature) return
    appliedVersion.current = signature
    base.current = { revision: version.revision, versionId: version.id }
    setTitle(version.title)
    setContent({
      json: version.contentJson as JSONContent,
      text: version.contentText,
    })
  }, [data, dirty])

  const markDirty = useCallback(() => {
    revision.current += 1
    setDirty(true)
  }, [])

  const applyTitle = useCallback((value: string) => {
    revision.current += 1
    setTitle(value)
    setDirty(true)
  }, [])

  // Any local document change advances the revision, so an in-flight save knows
  // the person kept editing and must not clear the dirty flag.
  const applyDocument = useCallback(
    (next: { json: JSONContent; text: string }) => {
      revision.current += 1
      setContent({ json: applyKnownImages(next.json), text: next.text })
      setDirty(true)
    },
    [applyKnownImages],
  )

  const applyIdentity = useCallback((result: ArticleMutationResult) => {
    setTitle(result.version.title)
    setDirty(false)
    base.current = {
      revision: result.version.revision,
      versionId: result.version.id,
    }
  }, [])

  // Applies the saved result and returns the document that is actually visible,
  // so callers release previews against what remains on screen.
  const applySavedVersion = useCallback(
    (
      version: {
        id: string
        revision: number
        title: string
        contentText: string
        contentJson: unknown
      },
      atRevision: number,
    ): { json: JSONContent; text: string } | null => {
      const verified = {
        json: version.contentJson as JSONContent,
        text: version.contentText,
      }
      if (revision.current === atRevision) {
        appliedVersion.current = versionSignature(version)
        setContent(verified)
        setDirty(false)
        return verified
      }
      const current = readEditorDocument()
      if (!current) return null
      const merged = {
        json: applyKnownImages(current.json),
        text: current.text,
      }
      setContent(merged)
      return merged
    },
    [applyKnownImages, readEditorDocument],
  )

  return {
    applyDocument,
    applyIdentity,
    applySavedVersion,
    applyTitle,
    base,
    content,
    dirty,
    markDirty,
    revision,
    title,
  }
}
