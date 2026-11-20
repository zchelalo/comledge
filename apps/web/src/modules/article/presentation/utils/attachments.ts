export const ARTICLE_ATTACHMENT_MAX_BYTES = 25 * 1024 * 1024

export type AttachmentFailure = 'empty' | 'tooLarge'

export function validateAttachment(
  file: File,
  maxBytes = ARTICLE_ATTACHMENT_MAX_BYTES,
): AttachmentFailure | null {
  if (file.size <= 0) return 'empty'
  if (file.size > maxBytes) return 'tooLarge'
  return null
}

export function formatFileSize(bytes: number, locale: string) {
  const megabytes = bytes / (1024 * 1024)
  if (megabytes >= 1) {
    return `${megabytes.toLocaleString(locale, {
      maximumFractionDigits: 1,
    })} MB`
  }
  const kilobytes = bytes / 1024
  if (kilobytes >= 1) {
    return `${kilobytes.toLocaleString(locale, {
      maximumFractionDigits: 0,
    })} KB`
  }
  return `${bytes.toLocaleString(locale)} B`
}

export const ARTICLE_ATTACHMENT_MAX_LABEL = '25 MB'

export function attachmentMaxLabel(bytes: number, locale: string) {
  return formatFileSize(bytes, locale)
}

const extensionMimeTypes = new Map<string, string>([
  ['csv', 'text/csv'],
  ['doc', 'application/msword'],
  [
    'docx',
    'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  ],
  ['gif', 'image/gif'],
  ['jpeg', 'image/jpeg'],
  ['jpg', 'image/jpeg'],
  ['md', 'text/markdown'],
  ['markdown', 'text/markdown'],
  ['odp', 'application/vnd.oasis.opendocument.presentation'],
  ['ods', 'application/vnd.oasis.opendocument.spreadsheet'],
  ['odt', 'application/vnd.oasis.opendocument.text'],
  ['pdf', 'application/pdf'],
  ['png', 'image/png'],
  ['ppt', 'application/vnd.ms-powerpoint'],
  [
    'pptx',
    'application/vnd.openxmlformats-officedocument.presentationml.presentation',
  ],
  ['txt', 'text/plain'],
  ['webp', 'image/webp'],
  ['xls', 'application/vnd.ms-excel'],
  ['xlsx', 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet'],
])

// Any file can be attached, including archives, scripts, and files without an
// extension. Browsers leave File.type empty for many of them, so the upload
// still needs one media type that matches the presigned URL and the metadata.
export function attachmentMimeType(file: File) {
  const type = file.type.split(';')[0]?.trim().toLowerCase() ?? ''
  if (type && type !== 'application/octet-stream') return type
  const extension = file.name.split('.').pop()?.toLowerCase() ?? ''
  return extensionMimeTypes.get(extension) ?? 'application/octet-stream'
}
