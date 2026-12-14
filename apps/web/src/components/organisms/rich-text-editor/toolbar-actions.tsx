import { type Editor, useEditorState } from '@tiptap/react'
import type { TFunction } from 'i18next'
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
import type { ReactNode } from 'react'
import { getTableSelectionState } from '@/components/organisms/rich-text-editor/table-selection'

export type ToolbarAction = {
  active?: boolean
  content: ReactNode
  disabled?: boolean
  label: string
  run: () => void
}

// The subscription stays with the editor instead of the toolbar view so a
// remount (for example while a save disables editing) keeps the active marks.
export function useEditorToolbar({
  editor,
  imageEnabled,
  linkOpen,
  onImagePick,
  onToggleLink,
  t,
}: {
  editor: Editor | null
  imageEnabled: boolean
  linkOpen: boolean
  onImagePick: () => void
  onToggleLink: () => void
  t: TFunction
}): {
  actions: ToolbarAction[]
  table: boolean
  tableActions: ToolbarAction[]
} | null {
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
      disabled: !imageEnabled,
      run: onImagePick,
    },
    {
      content: <Link2 />,
      label: t('editorLink'),
      active: toolbar.link || linkOpen,
      run: onToggleLink,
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

  return { actions, table: toolbar.table, tableActions }
}
