import Image from '@tiptap/extension-image'
import {
  NodeViewWrapper,
  type ReactNodeViewProps,
  ReactNodeViewRenderer,
} from '@tiptap/react'
import { ImageOff, ImagePlus } from 'lucide-react'
import { createContext, useContext, useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import styles from '@/components/organisms/rich-text-editor/article-image/article-image.module.css'
import { Namespace } from '@/i18n/namespace'

export type ArticleImageInsert = {
  alt: string
  decorative: boolean
  fileId?: string
  previewUrl?: string
  tempId?: string
}

export type ArticleImageAdapter = {
  previews: Record<string, string>
  resolve: (fileId: string) => Promise<string>
}

export const ArticleImageContext = createContext<ArticleImageAdapter | null>(
  null,
)

function ArticleImageView({
  editor,
  node,
  selected,
  updateAttributes,
}: ReactNodeViewProps) {
  const adapter = useContext(ArticleImageContext)
  const { t } = useTranslation(Namespace.Common)
  const fileId = node.attrs.file_id as string | null
  const tempId = node.attrs.temp_id as string | null
  const alt = (node.attrs.alt as string | null) ?? ''
  const decorative = Boolean(node.attrs.decorative)
  const [resolved, setResolved] = useState<string | null>(null)
  const [failed, setFailed] = useState(false)

  useEffect(() => {
    if (!fileId || !adapter) return
    let active = true
    setFailed(false)
    adapter.resolve(fileId).then(
      (value) => {
        if (active) setResolved(value)
      },
      () => {
        if (active) setFailed(true)
      },
    )
    return () => {
      active = false
    }
  }, [adapter, fileId])

  const source = fileId
    ? resolved
    : tempId
      ? (adapter?.previews[tempId] ?? null)
      : null

  return (
    <NodeViewWrapper
      className={`${styles.root} ${selected ? styles.selected : ''}`}
      data-article-image='true'
    >
      {source ? (
        <img src={source} alt={decorative ? '' : alt} />
      ) : (
        <div
          className={styles.placeholder}
          role='img'
          aria-label={failed ? t('editorImageFailed') : t('editorImage')}
        >
          {failed ? (
            <ImageOff aria-hidden='true' />
          ) : (
            <ImagePlus aria-hidden='true' />
          )}
        </div>
      )}
      {editor.isEditable ? (
        <div className={styles.editor} contentEditable={false}>
          <input
            className={styles.altInput}
            value={alt}
            disabled={decorative}
            placeholder={t('editorImageAlt')}
            aria-label={t('editorImageAlt')}
            onChange={(event) => updateAttributes({ alt: event.target.value })}
          />
          <label className={styles.decorative}>
            <input
              type='checkbox'
              checked={decorative}
              onChange={(event) =>
                updateAttributes({
                  alt: event.target.checked ? '' : alt,
                  decorative: event.target.checked,
                })
              }
            />
            {t('editorImageDecorative')}
          </label>
        </div>
      ) : !decorative && alt ? (
        <span className={styles.caption}>{alt}</span>
      ) : null}
    </NodeViewWrapper>
  )
}

export const ArticleImage = Image.extend({
  addAttributes() {
    return {
      ...this.parent?.(),
      file_id: { default: null },
      decorative: { default: false },
      temp_id: { default: null },
    }
  },

  renderMarkdown: (node) => {
    const fileId = node.attrs?.file_id
    const alt = node.attrs?.alt ?? ''
    if (fileId) return `![${alt}](attachment:${fileId})`
    const src = node.attrs?.src ?? ''
    return src ? `![${alt}](${src})` : ''
  },

  addNodeView() {
    return ReactNodeViewRenderer(ArticleImageView)
  },
})
