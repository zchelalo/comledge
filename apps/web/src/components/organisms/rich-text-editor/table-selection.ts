import type { EditorState } from '@tiptap/pm/state'
import { isInTable, selectedRect } from '@tiptap/pm/tables'

export type TableSelectionState = {
  canRemoveColumn: boolean
  canRemoveRow: boolean
  inTable: boolean
}

/**
 * Whether the current selection lets the contextual table controls remove a row
 * or a column. It reuses `selectedRect`, the same geometry the TipTap commands
 * consult internally, so merged cells and multi-cell selections are handled
 * exactly like the commands themselves.
 */
export function getTableSelectionState(
  state: EditorState,
): TableSelectionState {
  if (!isInTable(state)) {
    return { canRemoveColumn: false, canRemoveRow: false, inTable: false }
  }
  const rect = selectedRect(state)
  const { map } = rect
  return {
    canRemoveColumn:
      map.width > 1 && !(rect.left === 0 && rect.right === map.width),
    canRemoveRow:
      map.height > 1 && !(rect.top === 0 && rect.bottom === map.height),
    inTable: true,
  }
}
