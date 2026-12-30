import type { AddedRow, EditedRow, TableEdits } from '../../types/database/document'
import type { GridCell, GridColumn, GridRow } from '../../types/database/grid'
import type { ResultColumn } from '../../types/database/query'
import type { CellValue, RowSelection, TableColumn, TableShape } from '../../types/database/table'
import { rowKeyOf } from './tableEdits'

function plainCell({ text, isNull, isCut }: CellValue): GridCell {
  return { text, note: isNull ? 'null' : '', isEdited: false, isCut }
}

/** What a column of an added row takes when the user leaves it alone. */
function untouched(column: TableColumn): GridCell {
  return { text: '', note: column.countsUp ? 'new' : 'default', isEdited: false, isCut: false }
}

function addedRow({ key, cells }: AddedRow, columns: readonly TableColumn[]): GridRow {
  const shown = columns.map((column) => {
    const cell = cells[column.name]
    return cell ? plainCell(cell) : untouched(column)
  })
  return { key, state: 'added', cells: shown }
}

function tableRow(
  cells: readonly CellValue[],
  edited: EditedRow | undefined,
  { columns }: TableShape,
): Omit<GridRow, 'key'> {
  const shown = cells.map((cell, index) => {
    const typed = edited?.cells[columns[index]?.name ?? '']
    return typed ? { ...plainCell(typed), isEdited: true } : plainCell(cell)
  })
  return { state: edited?.isDeleted ? 'deleted' : 'plain', cells: shown }
}

/**
 * The rows of a table with what waits to be applied to them. Added rows are on top.
 *
 * @example gridRowsOf(shape, document.rows, document.edits)
 */
export function gridRowsOf(
  shape: TableShape,
  rows: readonly CellValue[][],
  edits: TableEdits,
): GridRow[] {
  const known = rows.map((cells, index) => {
    const key = rowKeyOf(shape, cells)
    return { key: key || `row-${index}`, ...tableRow(cells, edits.rows[key], shape) }
  })
  return [...edits.added.map((row) => addedRow(row, shape.columns)), ...known]
}

/**
 * The rows of a result, which nobody can change.
 *
 * @example resultRowsOf(result.rows)
 */
export function resultRowsOf(rows: readonly CellValue[][]): GridRow[] {
  return rows.map((cells, index) => ({
    key: `row-${index}`,
    state: 'plain',
    cells: cells.map(plainCell),
  }))
}

/** Longer than this, a type says more than there is room for, as an enum does. */
const longestType = 22

/**
 * The columns of a table as its grid heads them.
 *
 * @example gridColumnsOf(shape, document.selection)
 */
export function gridColumnsOf(
  { columns }: TableShape,
  { sortBy, descending }: RowSelection,
): GridColumn[] {
  return columns.map(({ name, type, family, kind, pointsTo }) => ({
    name,
    type: type.length > longestType ? family : type,
    isNumber: kind === 'number',
    order: name !== sortBy ? 'none' : descending ? 'descending' : 'ascending',
    isLink: pointsTo !== null,
  }))
}

/**
 * The columns of a result. Their names can repeat.
 *
 * @example resultColumnsOf(result.columns)
 */
export function resultColumnsOf(columns: readonly ResultColumn[]): GridColumn[] {
  return columns.map(({ name, kind }) => ({
    name,
    type: '',
    isNumber: kind === 'number',
    order: 'none',
    isLink: false,
  }))
}

const narrowest = 7
const widest = 42
/** Enough rows to tell how wide a column is. */
const lookedAt = 200

/**
 * How many letters wide each column is. All letters of a grid are of the same width, so
 * that the columns stay where they are while the rows scroll.
 *
 * @example gridWidths(columns, rows) // [8, 12, 42]
 */
export function gridWidths(columns: readonly GridColumn[], rows: readonly GridRow[]): number[] {
  const some = rows.slice(0, lookedAt)
  return columns.map(({ name, type }, index) => {
    const heading = name.length + (type ? type.length + 1 : 0) + 2
    const longest = Math.max(0, ...some.map(({ cells }) => shownLength(cells[index])))
    return Math.min(widest, Math.max(narrowest, heading, longest))
  })
}

function shownLength(cell: GridCell | undefined): number {
  if (!cell) return 0
  return cell.note ? cell.note.length + 2 : cell.text.length
}
