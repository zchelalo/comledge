import CodeBlockLowlight from '@tiptap/extension-code-block-lowlight'
import Highlight from '@tiptap/extension-highlight'
import { Table } from '@tiptap/extension-table'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import TableRow from '@tiptap/extension-table-row'
import TaskItem from '@tiptap/extension-task-item'
import TaskList from '@tiptap/extension-task-list'
import { Markdown } from '@tiptap/markdown'
import {
  EditorContent,
  type JSONContent,
  ReactNodeViewRenderer,
  useEditor,
  useEditorState,
} from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import bash from 'highlight.js/lib/languages/bash'
import csharp from 'highlight.js/lib/languages/csharp'
import css from 'highlight.js/lib/languages/css'
import go from 'highlight.js/lib/languages/go'
import javascript from 'highlight.js/lib/languages/javascript'
import json from 'highlight.js/lib/languages/json'
import plaintext from 'highlight.js/lib/languages/plaintext'
import python from 'highlight.js/lib/languages/python'
import sql from 'highlight.js/lib/languages/sql'
import typescript from 'highlight.js/lib/languages/typescript'
import xml from 'highlight.js/lib/languages/xml'
import { createLowlight } from 'lowlight'
import {
  Bold,
  Code2,
  Highlighter,
  ImagePlus,
  Italic,
  Link2,
  List,
  ListChecks,
  ListOrdered,
  Minus,
  Quote,
  Redo2,
  SquareCode,
  Strikethrough,
  Table2,
  Trash2,
  Underline as UnderlineIcon,
  Undo2,
} from 'lucide-react'
import {
  type ChangeEvent,
  forwardRef,
  type ReactNode,
  useEffect,
  useImperativeHandle,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import { Button } from '@/components/atoms/button'
import { InputText } from '@/components/atoms/input-text'
import { Text } from '@/components/atoms/text'
import { Dialog } from '@/components/molecules/dialog'
import {
  ArticleImage,
  type ArticleImageAdapter,
  ArticleImageContext,
  type ArticleImageInsert,
} from '@/components/organisms/rich-text-editor/article-image'
import { CodeBlockView } from '@/components/organisms/rich-text-editor/code-block-view'
import { normalizeImportedDocument } from '@/components/organisms/rich-text-editor/markdown-normalize'
import { getTableSelectionState } from '@/components/organisms/rich-text-editor/table-selection'
import { Namespace } from '@/i18n/namespace'
import styles from './rich-text-editor.module.css'

const emptyDocument: JSONContent = { type: 'doc', content: [] }

type ToolbarAction = {
  active?: boolean
  content: ReactNode
  disabled?: boolean
  label: string
  run: () => void
}

export type MarkdownParseResult =
  | { status: 'ok'; document: JSONContent }
  | { status: 'images' }
  | { status: 'failed' }

export type RichTextEditorHandle = {
  parseMarkdown: (markdown: string) => MarkdownParseResult
  appendDocument: (content: JSONContent) => { json: JSONContent; text: string }
  getDocument: () => { json: JSONContent; text: string }
}

// Only the grammars the language selector offers, to keep the bundle small.
const lowlight = createLowlight({
  bash,
  csharp,
  css,
  go,
  javascript,
  json,
  plaintext,
  python,
  sql,
  typescript,
  xml,
})
// Empty or unknown languages must not trigger lowlight's automatic detection.
lowlight.highlightAuto = (value) => lowlight.highlight('plaintext', value)

const CodeBlock = CodeBlockLowlight.extend({
  addNodeView() {
    return ReactNodeViewRenderer(CodeBlockView)
  },
}).configure({ lowlight })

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

function isEmptyDocument(json: JSONContent): boolean {
  const content = Array.isArray(json.content) ? json.content : []
  return content.every(
    (block) =>
      block.type === 'paragraph' &&
      (!block.content || block.content.length === 0),
  )
}

function containsUnsupportedImage(value: unknown): boolean {
  if (Array.isArray(value)) return value.some(containsUnsupportedImage)
  if (!value || typeof value !== 'object') return false
  const token = value as Record<string, unknown>
  if (token.type === 'image') return true
  if (token.type === 'html') {
    const raw = typeof token.raw === 'string' ? token.raw : ''
    const text = typeof token.text === 'string' ? token.text : ''
    if (/<img[\s>/]/i.test(`${raw}${text}`)) return true
  }
  return Object.values(token).some(containsUnsupportedImage)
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
  const imageInput = useRef<HTMLInputElement>(null)
  const imagePosition = useRef<number | null>(null)
  const [imageFile, setImageFile] = useState<File | null>(null)
  const [imageAlt, setImageAlt] = useState('')
  const [imageDecorative, setImageDecorative] = useState(false)
  const [imageAltError, setImageAltError] = useState(false)
  const editor = useEditor({
    content,
    editable,
    extensions: [
      StarterKit.configure({
        codeBlock: false,
        heading: { levels: [1, 2, 3] },
      }),
      CodeBlock,
      ArticleImage,
      Highlight,
      TaskList,
      TaskItem.configure({ nested: false }),
      Table.configure({ resizable: true }),
      TableRow,
      TableHeader,
      TableCell,
      Markdown.configure({ markedOptions: { gfm: true } }),
    ],
    immediatelyRender: false,
    onCreate: ({ editor: value }) => onMarkdownChange?.(value.getMarkdown()),
    onUpdate: ({ editor: value }) => {
      if (!hydrated.current) return
      onChange?.({ json: value.getJSON(), text: value.getText() })
      onMarkdownChange?.(value.getMarkdown())
    },
  })

  useImperativeHandle(
    ref,
    () => ({
      parseMarkdown: (markdown) => {
        const manager = editor?.markdown
        if (!manager) return { status: 'failed' }
        try {
          const lexer = new manager.instance.Lexer(manager.instance.defaults)
          if (containsUnsupportedImage(lexer.lex(markdown))) {
            return { status: 'images' }
          }
          return {
            status: 'ok',
            document: normalizeImportedDocument(manager.parse(markdown)),
          }
        } catch {
          return { status: 'failed' }
        }
      },
      appendDocument: (next) => {
        if (!editor) return { json: next, text: '' }
        const incoming = Array.isArray(next.content) ? next.content : []
        const current = editor.getJSON()
        const blocks = Array.isArray(current.content) ? current.content : []
        if (incoming.length === 0) {
          return { json: current, text: editor.getText() }
        }
        let combined: JSONContent[]
        if (isEmptyDocument(current)) {
          combined = incoming
        } else {
          const last = blocks[blocks.length - 1]
          const hasSeparator =
            last?.type === 'paragraph' && (last.content?.length ?? 0) === 0
          combined = hasSeparator
            ? [...blocks, ...incoming]
            : [...blocks, { type: 'paragraph' }, ...incoming]
        }
        editor.commands.setContent(
          { ...current, content: combined },
          { emitUpdate: false },
        )
        onMarkdownChange?.(editor.getMarkdown())
        return { json: editor.getJSON(), text: editor.getText() }
      },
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

  const toolbar = useEditorState({
    editor,
    selector: ({ editor: instance }) => {
      if (!instance) return null
      const can = instance.can()
      const tableSelection = getTableSelectionState(instance.state)
      return {
        blockquote: instance.isActive('blockquote'),
        bold: instance.isActive('bold'),
        bulletList: instance.isActive('bulletList'),
        canDeleteTable: can.chain().focus().deleteTable().run(),
        canRedo: can.chain().focus().redo().run(),
        canRemoveColumn:
          tableSelection.canRemoveColumn &&
          can.chain().focus().deleteColumn().run(),
        canRemoveRow:
          tableSelection.canRemoveRow && can.chain().focus().deleteRow().run(),
        canUndo: can.chain().focus().undo().run(),
        code: instance.isActive('code'),
        codeBlock: instance.isActive('codeBlock'),
        heading1: instance.isActive('heading', { level: 1 }),
        heading2: instance.isActive('heading', { level: 2 }),
        heading3: instance.isActive('heading', { level: 3 }),
        highlight: instance.isActive('highlight'),
        italic: instance.isActive('italic'),
        link: instance.isActive('link'),
        orderedList: instance.isActive('orderedList'),
        paragraph: instance.isActive('paragraph'),
        strike: instance.isActive('strike'),
        table: tableSelection.inTable,
        taskList: instance.isActive('taskList'),
        underline: instance.isActive('underline'),
      }
    },
  })

  if (!editor || !toolbar) return null
  const headingActive = {
    1: toolbar.heading1,
    2: toolbar.heading2,
    3: toolbar.heading3,
  }
  const actions: ToolbarAction[] = [
    {
      content: 'P',
      label: t('editorParagraph'),
      active: toolbar.paragraph,
      run: () => editor.chain().focus().setParagraph().run(),
    },
    ...([1, 2, 3] as const).map((level) => ({
      content: `H${level}`,
      label: t(`editorHeading${level}`),
      active: headingActive[level],
      run: () => editor.chain().focus().toggleHeading({ level }).run(),
    })),
    {
      content: <List />,
      label: t('editorBulletList'),
      active: toolbar.bulletList,
      run: () => editor.chain().focus().toggleBulletList().run(),
    },
    {
      content: <ListOrdered />,
      label: t('editorOrderedList'),
      active: toolbar.orderedList,
      run: () => editor.chain().focus().toggleOrderedList().run(),
    },
    {
      content: <ListChecks />,
      label: t('editorTaskList'),
      active: toolbar.taskList,
      run: () => editor.chain().focus().toggleTaskList().run(),
    },
    {
      content: <Quote />,
      label: t('editorQuote'),
      active: toolbar.blockquote,
      run: () => editor.chain().focus().toggleBlockquote().run(),
    },
    {
      content: <SquareCode />,
      label: t('editorCodeBlock'),
      active: toolbar.codeBlock,
      run: () => editor.chain().focus().toggleCodeBlock().run(),
    },
    {
      content: <Code2 />,
      label: t('editorInlineCode'),
      active: toolbar.code,
      run: () => editor.chain().focus().toggleCode().run(),
    },
    {
      content: <Minus />,
      label: t('editorDivider'),
      run: () => editor.chain().focus().setHorizontalRule().run(),
    },
    {
      content: <Bold />,
      label: t('editorBold'),
      active: toolbar.bold,
      run: () => editor.chain().focus().toggleBold().run(),
    },
    {
      content: <Italic />,
      label: t('editorItalic'),
      active: toolbar.italic,
      run: () => editor.chain().focus().toggleItalic().run(),
    },
    {
      content: <UnderlineIcon />,
      label: t('editorUnderline'),
      active: toolbar.underline,
      run: () => editor.chain().focus().toggleUnderline().run(),
    },
    {
      content: <Strikethrough />,
      label: t('editorStrike'),
      active: toolbar.strike,
      run: () => editor.chain().focus().toggleStrike().run(),
    },
    {
      content: <Highlighter />,
      label: t('editorHighlight'),
      active: toolbar.highlight,
      run: () => editor.chain().focus().toggleHighlight().run(),
    },
    {
      content: <ImagePlus />,
      label: t('editorImage'),
      disabled: !onImageFile,
      run: () => {
        imagePosition.current = editor.state.selection.from
        imageInput.current?.click()
      },
    },
    {
      content: <Link2 />,
      label: t('editorLink'),
      active: toolbar.link || linkOpen,
      run: () => {
        setLinkHref(editor.getAttributes('link').href ?? '')
        setLinkOpen((value) => !value)
      },
    },
    {
      content: <Table2 />,
      label: t('editorTable'),
      active: toolbar.table,
      run: () =>
        editor
          .chain()
          .focus()
          .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
          .run(),
    },
    {
      content: <Trash2 />,
      label: t('editorTableDelete'),
      disabled: !toolbar.canDeleteTable,
      run: () => editor.chain().focus().deleteTable().run(),
    },
    {
      content: <Undo2 />,
      label: t('editorUndo'),
      disabled: !toolbar.canUndo,
      run: () => editor.chain().focus().undo().run(),
    },
    {
      content: <Redo2 />,
      label: t('editorRedo'),
      disabled: !toolbar.canRedo,
      run: () => editor.chain().focus().redo().run(),
    },
  ]
  const tableActions: ToolbarAction[] = [
    {
      content: t('editorTableRowBefore'),
      label: t('editorTableRowBefore'),
      run: () => editor.chain().focus().addRowBefore().run(),
    },
    {
      content: t('editorTableRowAfter'),
      label: t('editorTableRowAfter'),
      run: () => editor.chain().focus().addRowAfter().run(),
    },
    {
      content: t('editorTableRowDelete'),
      label: t('editorTableRowDelete'),
      disabled: !toolbar.canRemoveRow,
      run: () => editor.chain().focus().deleteRow().run(),
    },
    {
      content: t('editorTableColumnBefore'),
      label: t('editorTableColumnBefore'),
      run: () => editor.chain().focus().addColumnBefore().run(),
    },
    {
      content: t('editorTableColumnAfter'),
      label: t('editorTableColumnAfter'),
      run: () => editor.chain().focus().addColumnAfter().run(),
    },
    {
      content: t('editorTableColumnDelete'),
      label: t('editorTableColumnDelete'),
      disabled: !toolbar.canRemoveColumn,
      run: () => editor.chain().focus().deleteColumn().run(),
    },
  ]
  const applyLink = () => {
    const href = linkHref.trim()
    if (href)
      editor.chain().focus().extendMarkRange('link').setLink({ href }).run()
    else editor.chain().focus().unsetLink().run()
    setLinkOpen(false)
  }
  const selectImage = (event: ChangeEvent<HTMLInputElement>) => {
    const file = event.target.files?.[0]
    event.target.value = ''
    if (!file) return
    setImageAlt('')
    setImageDecorative(false)
    setImageAltError(false)
    setImageFile(file)
  }
  const cancelImage = () => {
    setImageFile(null)
    setImageAltError(false)
  }
  const confirmImage = async () => {
    if (!imageFile || !onImageFile) return
    const alt = imageAlt.trim()
    if (!imageDecorative && alt === '') {
      setImageAltError(true)
      return
    }
    const file = imageFile
    const meta = {
      alt: imageDecorative ? '' : alt,
      decorative: imageDecorative,
    }
    setImageFile(null)
    setImageAltError(false)
    try {
      const inserted = await onImageFile(file, meta)
      if (!inserted) return
      const node = {
        type: 'image',
        attrs: {
          alt: meta.alt,
          decorative: meta.decorative,
          file_id: inserted.fileId ?? null,
          temp_id: inserted.tempId ?? null,
        },
      }
      const position = imagePosition.current
      if (position === null) editor.chain().focus().insertContent(node).run()
      else editor.chain().focus().insertContentAt(position, node).run()
    } finally {
      imagePosition.current = null
    }
  }
  return (
    <section
      className={`${styles.root} ${variant === 'reader' ? styles.reader : ''} ${footer ? styles.withFooter : ''}`}
      aria-label={label}
    >
      <div className={styles.body}>
        {editable ? (
          <>
            <div className={styles.header}>
              <div className={styles.toolbar} role='toolbar' aria-label={label}>
                {actions.map((action) => (
                  <Button
                    key={action.label}
                    className={
                      action.active ? styles.toolbarButtonActive : undefined
                    }
                    appearance='outlined'
                    aria-label={action.label}
                    aria-pressed={action.active}
                    disabled={action.disabled}
                    onClick={action.run}
                    type='button'
                  >
                    {action.content}
                  </Button>
                ))}
              </div>
              {toolbar.table ? (
                <fieldset
                  className={styles.tableControls}
                  aria-label={t('editorTableControls')}
                >
                  {tableActions.map((action) => (
                    <Button
                      key={action.label}
                      appearance='outlined'
                      aria-label={action.label}
                      disabled={action.disabled}
                      onClick={action.run}
                      type='button'
                    >
                      {action.content}
                    </Button>
                  ))}
                </fieldset>
              ) : null}
              {linkOpen ? (
                <div className={styles.linkPanel}>
                  <InputText
                    aria-label={t('editorLinkUrl')}
                    value={linkHref}
                    onChange={(event) => setLinkHref(event.target.value)}
                    placeholder='https://'
                  />
                  <Button onClick={applyLink}>{t('editorApplyLink')}</Button>
                </div>
              ) : null}
            </div>
            <input
              ref={imageInput}
              hidden
              type='file'
              accept='image/png,image/jpeg,image/gif,image/webp'
              onChange={selectImage}
            />
            <Dialog
              open={imageFile !== null}
              onClose={cancelImage}
              title={t('editorImage')}
              description={t('editorImageAlt')}
            >
              <div className={styles.imageDialog}>
                <InputText
                  aria-label={t('editorImageAlt')}
                  disabled={imageDecorative}
                  error={imageAltError}
                  placeholder={t('editorImageAlt')}
                  value={imageAlt}
                  onChange={(event) => {
                    setImageAlt(event.target.value)
                    setImageAltError(false)
                  }}
                />
                <label className={styles.imageDecorative}>
                  <input
                    type='checkbox'
                    checked={imageDecorative}
                    onChange={(event) => {
                      setImageDecorative(event.target.checked)
                      setImageAltError(false)
                    }}
                  />
                  {t('editorImageDecorative')}
                </label>
                {imageAltError ? (
                  <Text role='alert'>{t('editorImageAltRequired')}</Text>
                ) : null}
              </div>
              <div className={styles.imageDialogActions}>
                <Button
                  appearance='outlined'
                  type='button'
                  onClick={cancelImage}
                >
                  {t('close')}
                </Button>
                <Button type='button' onClick={() => void confirmImage()}>
                  {t('editorImageInsert')}
                </Button>
              </div>
            </Dialog>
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
