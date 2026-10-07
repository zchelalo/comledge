import Highlight from '@tiptap/extension-highlight'
import { Table } from '@tiptap/extension-table'
import TableCell from '@tiptap/extension-table-cell'
import TableHeader from '@tiptap/extension-table-header'
import TableRow from '@tiptap/extension-table-row'
import TaskItem from '@tiptap/extension-task-item'
import TaskList from '@tiptap/extension-task-list'
import { Markdown } from '@tiptap/markdown'
import { EditorContent, type JSONContent, useEditor } from '@tiptap/react'
import StarterKit from '@tiptap/starter-kit'
import {
  Bold,
  Code2,
  Highlighter,
  Italic,
  Link2,
  List,
  ListChecks,
  ListOrdered,
  Minus,
  Quote,
  Redo2,
  Strikethrough,
  Table2,
  Underline as UnderlineIcon,
  Undo2,
} from 'lucide-react'
import {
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
  setDocument: (content: JSONContent) => { json: JSONContent; text: string }
}

type RichTextEditorProps = {
  content?: JSONContent
  editable?: boolean
  footer?: ReactNode
  label: string
  onChange?: (value: { json: JSONContent; text: string }) => void
  onMarkdownChange?: (markdown: string) => void
  variant?: 'editor' | 'reader'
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
    label,
    onChange,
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
    extensions: [
      StarterKit.configure({ heading: { levels: [1, 2, 3] } }),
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
          return { status: 'ok', document: manager.parse(markdown) }
        } catch {
          return { status: 'failed' }
        }
      },
      setDocument: (next) => {
        if (!editor) return { json: next, text: '' }
        editor.commands.setContent(next, { emitUpdate: false })
        onMarkdownChange?.(editor.getMarkdown())
        return { json: editor.getJSON(), text: editor.getText() }
      },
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

  if (!editor) return null
  const actions: ToolbarAction[] = [
    {
      content: 'P',
      label: t('editorParagraph'),
      active: editor.isActive('paragraph'),
      run: () => editor.chain().focus().setParagraph().run(),
    },
    ...([1, 2, 3] as const).map((level) => ({
      content: `H${level}`,
      label: t(`editorHeading${level}`),
      active: editor.isActive('heading', { level }),
      run: () => editor.chain().focus().toggleHeading({ level }).run(),
    })),
    {
      content: <List />,
      label: t('editorBulletList'),
      active: editor.isActive('bulletList'),
      run: () => editor.chain().focus().toggleBulletList().run(),
    },
    {
      content: <ListOrdered />,
      label: t('editorOrderedList'),
      active: editor.isActive('orderedList'),
      run: () => editor.chain().focus().toggleOrderedList().run(),
    },
    {
      content: <ListChecks />,
      label: t('editorTaskList'),
      active: editor.isActive('taskList'),
      run: () => editor.chain().focus().toggleTaskList().run(),
    },
    {
      content: <Quote />,
      label: t('editorQuote'),
      active: editor.isActive('blockquote'),
      run: () => editor.chain().focus().toggleBlockquote().run(),
    },
    {
      content: <Code2 />,
      label: t('editorCodeBlock'),
      active: editor.isActive('codeBlock'),
      run: () => editor.chain().focus().toggleCodeBlock().run(),
    },
    {
      content: <Minus />,
      label: t('editorDivider'),
      run: () => editor.chain().focus().setHorizontalRule().run(),
    },
    {
      content: <Bold />,
      label: t('editorBold'),
      active: editor.isActive('bold'),
      run: () => editor.chain().focus().toggleBold().run(),
    },
    {
      content: <Italic />,
      label: t('editorItalic'),
      active: editor.isActive('italic'),
      run: () => editor.chain().focus().toggleItalic().run(),
    },
    {
      content: <UnderlineIcon />,
      label: t('editorUnderline'),
      active: editor.isActive('underline'),
      run: () => editor.chain().focus().toggleUnderline().run(),
    },
    {
      content: <Strikethrough />,
      label: t('editorStrike'),
      active: editor.isActive('strike'),
      run: () => editor.chain().focus().toggleStrike().run(),
    },
    {
      content: <Highlighter />,
      label: t('editorHighlight'),
      active: editor.isActive('highlight'),
      run: () => editor.chain().focus().toggleHighlight().run(),
    },
    {
      content: '</>',
      label: t('editorInlineCode'),
      active: editor.isActive('code'),
      run: () => editor.chain().focus().toggleCode().run(),
    },
    {
      content: <Link2 />,
      label: t('editorLink'),
      active: editor.isActive('link') || linkOpen,
      run: () => {
        setLinkHref(editor.getAttributes('link').href ?? '')
        setLinkOpen((value) => !value)
      },
    },
    {
      content: <Table2 />,
      label: t('editorTable'),
      active: editor.isActive('table'),
      run: () =>
        editor
          .chain()
          .focus()
          .insertTable({ rows: 3, cols: 3, withHeaderRow: true })
          .run(),
    },
    {
      content: <Undo2 />,
      label: t('editorUndo'),
      disabled: !editor.can().chain().focus().undo().run(),
      run: () => editor.chain().focus().undo().run(),
    },
    {
      content: <Redo2 />,
      label: t('editorRedo'),
      disabled: !editor.can().chain().focus().redo().run(),
      run: () => editor.chain().focus().redo().run(),
    },
  ]
  const applyLink = () => {
    const href = linkHref.trim()
    if (href)
      editor.chain().focus().extendMarkRange('link').setLink({ href }).run()
    else editor.chain().focus().unsetLink().run()
    setLinkOpen(false)
  }
  return (
    <section
      className={`${styles.root} ${variant === 'reader' ? styles.reader : ''}`}
      aria-label={label}
    >
      {editable ? (
        <>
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
        </>
      ) : null}
      <EditorContent editor={editor} className={styles.content} />
      {footer ? <footer className={styles.footer}>{footer}</footer> : null}
    </section>
  )
})
