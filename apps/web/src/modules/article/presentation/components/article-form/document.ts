import type { JSONContent } from '@tiptap/react'
import type { ArticleInput } from '@/modules/article/domain/types'

export type PendingArticleImage = {
  file: File
  tempId: string
}

export type ArticleSubmissionSnapshot = {
  document: { json: JSONContent; text: string }
  outgoing: { json: JSONContent; text: string }
  images: PendingArticleImage[]
}

export type ArticleFormHandle = {
  openImport: () => void
  prepareSubmission: () => ArticleSubmissionSnapshot | null
  clearPendingImages: () => void
  // Restores a previously submitted draft into the form without local files,
  // used to let the person correct a rejected attempt after a reload.
  hydrate: (input: ArticleInput) => void
}

export function resolveArticleSubmission(
  snapshot: ArticleSubmissionSnapshot,
  fileIdByTempId: Record<string, string>,
): { json: JSONContent; text: string } | null {
  const json = replaceTempImages(snapshot.document.json, fileIdByTempId)
  if (!json) return null
  return { json, text: snapshot.document.text }
}

export function collectArticleTempIds(node: JSONContent): Set<string> {
  return collectTempIds(node, new Set<string>())
}

export function collectArticleFileIds(node: JSONContent): Set<string> {
  const ids = new Set<string>()
  const visit = (current: JSONContent) => {
    if (current.type === 'image' && current.attrs?.file_id) {
      ids.add(current.attrs.file_id as string)
    }
    for (const child of current.content ?? []) visit(child)
  }
  visit(node)
  return ids
}

export function replaceArticleTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent | null {
  return replaceTempImages(node, fileIdByTempId)
}

// Replaces only the temporary image nodes that already have a confirmed file,
// leaving any newer, still-local image untouched. Used to merge the saved
// result into an editor that kept changing while the request was in flight.
export function replaceKnownArticleTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent {
  if (node.type === 'image' && node.attrs?.temp_id) {
    const fileId = fileIdByTempId[node.attrs.temp_id as string]
    if (!fileId) return node
    return {
      ...node,
      attrs: { ...node.attrs, file_id: fileId, temp_id: null },
    }
  }
  if (!node.content) return node
  return {
    ...node,
    content: node.content.map((child) =>
      replaceKnownArticleTempImages(child, fileIdByTempId),
    ),
  }
}

export function collectTempIds(
  node: JSONContent,
  ids: Set<string>,
): Set<string> {
  if (node.type === 'image' && node.attrs?.temp_id) {
    ids.add(node.attrs.temp_id as string)
  }
  for (const child of node.content ?? []) collectTempIds(child, ids)
  return ids
}

export function stripTempImages(node: JSONContent): JSONContent | null {
  if (node.type === 'image' && node.attrs?.temp_id) return null
  if (!node.content) return node
  return {
    ...node,
    content: node.content
      .map(stripTempImages)
      .filter((child): child is JSONContent => child !== null),
  }
}

function replaceTempImages(
  node: JSONContent,
  fileIdByTempId: Record<string, string>,
): JSONContent | null {
  if (node.type === 'image' && node.attrs?.temp_id) {
    const fileId = fileIdByTempId[node.attrs.temp_id as string]
    if (!fileId) return null
    return {
      ...node,
      attrs: { ...node.attrs, file_id: fileId, temp_id: null },
    }
  }
  if (!node.content) return node
  const content: JSONContent[] = []
  for (const child of node.content) {
    const resolved = replaceTempImages(child, fileIdByTempId)
    if (!resolved) return null
    content.push(resolved)
  }
  return { ...node, content }
}
