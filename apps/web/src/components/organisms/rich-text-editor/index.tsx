import { EditorContent, type JSONContent, useEditor } from '@tiptap/react'
import {
  forwardRef,
  type ReactNode,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import {
  type ArticleImageAdapter,
  ArticleImageContext,
  type ArticleImageInsert,
} from '@/components/organisms/rich-text-editor/article-image'
import {
  appendDocumentToEditor,
  emptyDocument,
  type MarkdownParseResult,
  parseMarkdownDocument,
} from '@/components/organisms/rich-text-editor/editor-document'
import { createEditorExtensions } from '@/components/organisms/rich-text-editor/editor-extensions'
import { EditorToolbar } from '@/components/organisms/rich-text-editor/editor-toolbar'
import {
  ImageInsertControls,
  useImageInsert,
} from '@/components/organisms/rich-text-editor/image-insert-controls'
import { useEditorToolbar } from '@/components/organisms/rich-text-editor/toolbar-actions'
import { Namespace } from '@/i18n/namespace'
import styles from './rich-text-editor.module.css'

export type { MarkdownParseResult }

export type RichTextEditorHandle = {
  parseMarkdown: (markdown: string) => MarkdownParseResult
  appendDocument: (content: JSONContent) => { json: JSONContent; text: string }
  getDocument: () => { json: JSONContent; text: string }
}

type RichTextEditorProps = {
  content?: JSONContent
  editable?: boolean
  footer?: ReactNode
  imageAdapter?: ArticleImageAdapter
  label: string
  onChange?: (value: { json: JSONContent; text: string }) => void
  onImageFile?: (
    file: File,
    meta: { alt: string; decorative: boolean },
  ) => Promise<ArticleImageInsert | null>
  onMarkdownChange?: (markdown: string) => void
  variant?: 'editor' | 'reader'
}

export const RichTextEditor = forwardRef<
  RichTextEditorHandle,
  RichTextEditorProps
>(function RichTextEditor(
  {
    content = emptyDocument,
    editable = true,
    footer,
    imageAdapter,
    label,
    onChange,
    onImageFile,
    onMarkdownChange,
    variant = 'editor',
  },
  ref,
) {
  const { t } = useTranslation(Namespace.Common)
  const [linkOpen, setLinkOpen] = useState(false)
  const [linkHref, setLinkHref] = useState('')
  const hydrated = useRef(false)
  const editor = useEditor({
    content,
    editable,
    extensions: createEditorExtensions(),
    immediatelyRender: false,
    onCreate: ({ editor: value }) => onMarkdownChange?.(value.getMarkdown()),
    onUpdate: ({ editor: value }) => {
      if (!hydrated.current) return
      onChange?.({ json: value.getJSON(), text: value.getText() })
      onMarkdownChange?.(value.getMarkdown())
    },
  })
  const imageInsert = useImageInsert({ editor, onImageFile })

  useImperativeHandle(
    ref,
    () => ({
      parseMarkdown: (markdown) => parseMarkdownDocument(editor, markdown),
      appendDocument: (next) =>
        appendDocumentToEditor(editor, next, onMarkdownChange),
      getDocument: () =>
        editor
          ? { json: editor.getJSON(), text: editor.getText() }
          : { json: emptyDocument, text: '' },
    }),
    [editor, onMarkdownChange],
  )

  useEffect(() => editor?.setEditable(editable), [editable, editor])
  useEffect(() => {
    if (!editor) return
    const current = JSON.stringify(editor.getJSON())
    const next = JSON.stringify(content)
    if (current !== next) {
      editor.commands.setContent(content, { emitUpdate: false })
      onMarkdownChange?.(editor.getMarkdown())
    }
    hydrated.current = true
  }, [content, editor, onMarkdownChange])

  const toolbar = useEditorToolbar({
    editor,
    imageEnabled: Boolean(onImageFile),
    linkOpen,
    onImagePick: imageInsert.openPicker,
    onToggleLink: () => {
      setLinkHref(editor?.getAttributes('link').href ?? '')
      setLinkOpen((value) => !value)
    },
    t,
  })

  if (!editor || !toolbar) return null
  const applyLink = () => {
    const href = linkHref.trim()
    if (href)
      editor.chain().focus().extendMarkRange('link').setLink({ href }).run()
    else editor.chain().focus().unsetLink().run()
    setLinkOpen(false)
  }
  return (
    <section
      className={`${styles.root} ${variant === 'reader' ? styles.reader : ''} ${footer ? styles.withFooter : ''}`}
      aria-label={label}
    >
      <div className={styles.body}>
        {editable ? (
          <>
            <EditorToolbar
              actions={toolbar.actions}
              label={label}
              linkHref={linkHref}
              linkOpen={linkOpen}
              onApplyLink={applyLink}
              onLinkHrefChange={setLinkHref}
              showTableControls={toolbar.table}
              tableActions={toolbar.tableActions}
            />
            <ImageInsertControls controller={imageInsert} />
          </>
        ) : null}
        <ArticleImageContext.Provider value={imageAdapter ?? null}>
          <EditorContent editor={editor} className={styles.content} />
        </ArticleImageContext.Provider>
      </div>
      {footer ? <footer className={styles.footer}>{footer}</footer> : null}
    </section>
  )
})
