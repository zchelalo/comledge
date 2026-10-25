export const ARTICLE_ATTACHMENT_MAX_BYTES = 25 * 1024 * 1024

const allowedMimeTypes = new Set([
  'application/pdf',
  'application/msword',
  'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  'application/vnd.ms-excel',
  'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  'application/vnd.ms-powerpoint',
  'application/vnd.openxmlformats-officedocument.presentationml.presentation',
  'application/vnd.oasis.opendocument.text',
  'application/vnd.oasis.opendocument.spreadsheet',
  'application/vnd.oasis.opendocument.presentation',
  'text/plain',
  'text/csv',
  'text/markdown',
  'image/png',
  'image/jpeg',
  'image/gif',
  'image/webp',
])

const allowedExtensions = new Set([
  'pdf',
  'doc',
  'docx',
  'xls',
  'xlsx',
  'ppt',
  'pptx',
  'odt',
  'ods',
  'odp',
  'txt',
  'csv',
  'md',
  'markdown',
  'png',
  'jpg',
  'jpeg',
  'gif',
  'webp',
])

export const ARTICLE_ATTACHMENT_ACCEPT = [
  ...allowedMimeTypes,
  ...[...allowedExtensions].map((extension) => `.${extension}`),
].join(',')

export type AttachmentFailure = 'empty' | 'tooLarge' | 'type'

export function validateAttachment(
  file: File,
  maxBytes = ARTICLE_ATTACHMENT_MAX_BYTES,
): AttachmentFailure | null {
  if (file.size <= 0) return 'empty'
  if (file.size > maxBytes) return 'tooLarge'
  const extension = file.name.split('.').pop()?.toLowerCase() ?? ''
  const type = file.type.trim().toLowerCase()
  if (type && type !== 'application/octet-stream') {
    if (!allowedMimeTypes.has(type)) return 'type'
    return null
  }
  if (!allowedExtensions.has(extension)) return 'type'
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

const extensionMimeTypes: Record<string, string> = {
  csv: 'text/csv',
  doc: 'application/msword',
  docx: 'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
  gif: 'image/gif',
  jpeg: 'image/jpeg',
  jpg: 'image/jpeg',
  md: 'text/markdown',
  markdown: 'text/markdown',
  odp: 'application/vnd.oasis.opendocument.presentation',
  ods: 'application/vnd.oasis.opendocument.spreadsheet',
  odt: 'application/vnd.oasis.opendocument.text',
  pdf: 'application/pdf',
  png: 'image/png',
  ppt: 'application/vnd.ms-powerpoint',
  pptx: 'application/vnd.openxmlformats-officedocument.presentationml.presentation',
  txt: 'text/plain',
  webp: 'image/webp',
  xls: 'application/vnd.ms-excel',
  xlsx: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
}

// Some browsers leave File.type empty for office documents. The server still
// needs an allowed mime type, so derive it from the validated extension.
export function attachmentMimeType(file: File) {
  const type = file.type.trim().toLowerCase()
  if (type && type !== 'application/octet-stream') return type
  const extension = file.name.split('.').pop()?.toLowerCase() ?? ''
  return extensionMimeTypes[extension] ?? type
}
