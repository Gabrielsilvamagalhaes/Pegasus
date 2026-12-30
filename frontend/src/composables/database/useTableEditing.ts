import { type ComputedRef, computed } from 'vue'
import {
  rowKeyOf,
  withAddedCell,
  withAddedRow,
  withCell,
  withDeletion,
  withoutAddedRow,
} from '../../services/database/tableEdits'
import type { CellPlace, TableDocument } from '../../types/database/document'
import type { CellValue, TableColumn } from '../../types/database/table'

/** What the user can do with the rows of a table. Nothing reaches the server yet. */
export interface TableEditing {
  /** The table has a key to find a row by, and the connection takes changes. */
  canEdit: ComputedRef<boolean>
  /** The state of the picked row, null without one. */
  pickedRow: ComputedRef<'plain' | 'added' | 'deleted' | null>
  /** The picked cell can be NULL and is not. */
  canSetNull: ComputedRef<boolean>
  canType(place: CellPlace): boolean
  write(place: CellPlace, text: string): void
  setNull(): void
  addRow(): void
  /** Marks the picked row for deletion, or keeps it. An added one goes at once. */
  toggleDeletion(): void
}

/** Reads the cells of a document by their place. */
function cellReader(table: TableDocument) {
  const cellsOf = (row: string) =>
    table.rows.find((cells) => table.shape && rowKeyOf(table.shape, cells) === row)
  const addedOf = (row: string) => table.edits.added.find(({ key }) => key === row)
  const columnAt = ({ column }: CellPlace): TableColumn | undefined => table.shape?.columns[column]
  function cellAt(place: CellPlace): CellValue | undefined {
    const name = columnAt(place)?.name ?? ''
    const added = addedOf(place.row)
    if (added) return added.cells[name]
    return table.edits.rows[place.row]?.cells[name] ?? cellsOf(place.row)?.[place.column]
  }
  return { cellsOf, addedOf, columnAt, cellAt }
}

type CellReader = ReturnType<typeof cellReader>

function cellWriter(table: TableDocument, { cellsOf, addedOf, columnAt }: CellReader) {
  return (place: CellPlace, value: CellValue) => {
    const column = columnAt(place)
    const cells = cellsOf(place.row)
    if (!column || !table.shape) return
    if (addedOf(place.row)) {
      table.edits = withAddedCell(table.edits, place.row, column.name, value)
    } else if (cells) table.edits = withCell(table.edits, table.shape, cells, column.name, value)
  }
}

function rowActions(
  table: TableDocument,
  { cellsOf, addedOf }: CellReader,
): Pick<TableEditing, 'addRow' | 'toggleDeletion'> {
  let added = 0
  return {
    addRow: () => {
      const key = `new-${++added}`
      table.edits = withAddedRow(table.edits, key)
      const first = table.shape?.columns.findIndex((one) => !one.countsUp && !one.isGenerated) ?? 0
      table.picked = { row: key, column: Math.max(0, first) }
    },
    toggleDeletion: () => {
      const { picked, shape } = table
      if (!picked || !shape) return
      const cells = cellsOf(picked.row)
      if (addedOf(picked.row)) {
        table.edits = withoutAddedRow(table.edits, picked.row)
        table.picked = null
      } else if (cells) {
        const isDeleted = table.edits.rows[picked.row]?.isDeleted ?? false
        table.edits = withDeletion(table.edits, shape, cells, !isDeleted)
      }
    },
  }
}

/**
 * Changes the rows of an open table, for as long as they wait to be applied. `readOnly`
 * says whether the connection takes no changes.
 *
 * @example const editing = useTableEditing(table, () => connection.readOnly)
 */
export function useTableEditing(table: TableDocument, readOnly: () => boolean): TableEditing {
  const reader = cellReader(table)
  const write = cellWriter(table, reader)
  const canEdit = computed(() => !readOnly() && !table.isView && !!table.shape?.key.length)
  const pickedRow = computed(() => {
    if (!table.picked) return null
    if (reader.addedOf(table.picked.row)) return 'added'
    return table.edits.rows[table.picked.row]?.isDeleted ? 'deleted' : 'plain'
  })
  const canType = (place: CellPlace) => {
    const isDeleted = table.edits.rows[place.row]?.isDeleted ?? false
    const isWritable = reader.columnAt(place)?.isGenerated === false
    return canEdit.value && isWritable && !isDeleted && !reader.cellAt(place)?.isCut
  }
  return {
    canEdit,
    pickedRow,
    canSetNull: computed(() => {
      const { picked } = table
      if (!picked || !canType(picked) || !reader.columnAt(picked)?.isNullable) return false
      return !reader.cellAt(picked)?.isNull
    }),
    canType,
    write: (place, text) => write(place, { text, isNull: false, isCut: false }),
    setNull: () => table.picked && write(table.picked, { text: '', isNull: true, isCut: false }),
    ...rowActions(table, reader),
  }
}
