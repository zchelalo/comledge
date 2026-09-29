export type ContentSnapshot = {
  title: string
  content_json: unknown
  content_text: string
}

export type VerifiableVersion = {
  id: string
  status: string
  title: string
  content_json: unknown
  content_text: string
}

export type VerifiableArticleState = {
  published_version_id?: string | null
  draft_version_id?: string | null
}

export type VerifiableDetail = {
  article: VerifiableArticleState
  version: VerifiableVersion
}

type VerifiableResult = VerifiableDetail

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function jsonEquals(left: unknown, right: unknown): boolean {
  if (left === right) return true
  if (Array.isArray(left) || Array.isArray(right)) {
    if (!Array.isArray(left) || !Array.isArray(right)) return false
    if (left.length !== right.length) return false
    return left.every((value, index) => jsonEquals(value, right[index]))
  }
  if (isRecord(left) && isRecord(right)) {
    const leftKeys = Object.keys(left)
    const rightKeys = Object.keys(right)
    if (leftKeys.length !== rightKeys.length) return false
    return leftKeys.every(
      (key) => Object.hasOwn(right, key) && jsonEquals(left[key], right[key]),
    )
  }
  return false
}

export function matchesContent(
  version: VerifiableVersion,
  snapshot: ContentSnapshot,
) {
  return (
    version.title === snapshot.title.trim() &&
    version.content_text === snapshot.content_text &&
    jsonEquals(version.content_json, snapshot.content_json)
  )
}

export function isDraftConfirmed(
  result: VerifiableResult,
  snapshot: ContentSnapshot,
) {
  return (
    result.version.status === 'draft' &&
    matchesContent(result.version, snapshot)
  )
}

export function isPublishConfirmed(
  result: VerifiableResult,
  snapshot?: ContentSnapshot,
) {
  const published =
    result.version.status === 'published' &&
    result.article.published_version_id === result.version.id
  if (!published) return false
  return snapshot ? matchesContent(result.version, snapshot) : true
}

export function isDraftReadBack(
  detail: VerifiableDetail,
  snapshot: ContentSnapshot,
) {
  return (
    detail.article.draft_version_id === detail.version.id &&
    detail.version.status === 'draft' &&
    matchesContent(detail.version, snapshot)
  )
}

export function isPublishReadBack(
  detail: VerifiableDetail,
  snapshot?: ContentSnapshot,
) {
  const published =
    detail.article.published_version_id === detail.version.id &&
    detail.version.status === 'published'
  if (!published) return false
  return snapshot ? matchesContent(detail.version, snapshot) : true
}
