import type { AddedRow, EditedRow, RowKey, TableEdits } from '../../types/database/document'
import type { CellValue, ColumnValue, TableChange, TableShape } from '../../types/database/table'

/**
 * What waits to be applied to a table. Every function returns new edits and leaves the
 * ones it got as they are.
 */

/**
 * Edits without any change.
 *
 * @example document.edits = noEdits()
 */
export function noEdits(): TableEdits {
  return { rows: {}, added: [] }
}

const isSame = (one: CellValue | undefined, other: CellValue | undefined) =>
  one?.isNull === other?.isNull && one?.text === other?.text && one?.isCut === other?.isCut

function keyOf(shape: TableShape, cells: readonly CellValue[]): ColumnValue[] {
  return shape.key.flatMap((column) => {
    const cell = cells[shape.columns.findIndex(({ name }) => name === column)]
    return cell ? [{ column, ...cell }] : []
  })
}

/**
 * Tells a row from the others by its primary key. Empty for a table without one.
 *
 * @example rowKeyOf(shape, cells) // '["10482"]'
 */
export function rowKeyOf(shape: TableShape, cells: readonly CellValue[]): RowKey {
  return shape.key.length ? JSON.stringify(keyOf(shape, cells).map(({ text }) => text)) : ''
}

function editedRow(edits: TableEdits, shape: TableShape, cells: readonly CellValue[]): EditedRow {
  const known = edits.rows[rowKeyOf(shape, cells)]
  return known ?? { key: keyOf(shape, cells), seen: [...cells], cells: {}, isDeleted: false }
}

/** Drops a row with nothing left to change. */
function withRow(edits: TableEdits, key: RowKey, row: EditedRow): TableEdits {
  const { [key]: _, ...others } = edits.rows
  const isIdle = !row.isDeleted && !Object.keys(row.cells).length
  return { ...edits, rows: isIdle ? others : { ...edits.rows, [key]: row } }
}

/** What differs from the row as it is. */
function changedCells(shape: TableShape, row: EditedRow): EditedRow['cells'] {
  const seen = (column: string) => row.seen[shape.columns.findIndex(({ name }) => name === column)]
  return Object.fromEntries(
    Object.entries(row.cells).filter(([column, cell]) => !isSame(cell, seen(column))),
  )
}

/**
 * Writes a cell of a row of the table. Writing what is there takes the change back.
 *
 * @example withCell(edits, shape, cells, 'status', { text: 'paid', isNull: false, isCut: false })
 */
export function withCell(
  edits: TableEdits,
  shape: TableShape,
  cells: readonly CellValue[],
  column: string,
  value: CellValue,
): TableEdits {
  const row = editedRow(edits, shape, cells)
  const written = { ...row, cells: { ...row.cells, [column]: value } }
  return withRow(edits, rowKeyOf(shape, cells), { ...written, cells: changedCells(shape, written) })
}

/**
 * Marks a row for deletion, or keeps it. What was typed in it stays.
 *
 * @example withDeletion(edits, shape, cells, true)
 */
export function withDeletion(
  edits: TableEdits,
  shape: TableShape,
  cells: readonly CellValue[],
  isDeleted: boolean,
): TableEdits {
  const row = editedRow(edits, shape, cells)
  return withRow(edits, rowKeyOf(shape, cells), { ...row, isDeleted })
}

/**
 * Adds an empty row, over those that were added before.
 *
 * @example withAddedRow(edits, 'new-1')
 */
export function withAddedRow(edits: TableEdits, key: RowKey): TableEdits {
  return { ...edits, added: [{ key, cells: {} }, ...edits.added] }
}

/**
 * Writes a cell of an added row.
 *
 * @example withAddedCell(edits, 'new-1', 'status', { text: 'paid', isNull: false, isCut: false })
 */
export function withAddedCell(
  edits: TableEdits,
  key: RowKey,
  column: string,
  value: CellValue,
): TableEdits {
  const write = (row: AddedRow) =>
    row.key === key ? { ...row, cells: { ...row.cells, [column]: value } } : row
  return { ...edits, added: edits.added.map(write) }
}

/**
 * Forgets an added row.
 *
 * @example withoutAddedRow(edits, 'new-1')
 */
export function withoutAddedRow(edits: TableEdits, key: RowKey): TableEdits {
  return { ...edits, added: edits.added.filter((row) => row.key !== key) }
}

/**
 * Forgets what waits for a row of the table.
 *
 * @example withoutEditedRow(edits, '["10482"]')
 */
export function withoutEditedRow(edits: TableEdits, key: RowKey): TableEdits {
  const { [key]: _, ...rows } = edits.rows
  return { ...edits, rows }
}

/**
 * Compares the edits with rows that were read again: what the user typed stays, over what
 * is there now.
 *
 * @example document.edits = refreshedEdits(document.edits, shape, page.rows)
 */
export function refreshedEdits(
  edits: TableEdits,
  shape: TableShape,
  rows: readonly CellValue[][],
): TableEdits {
  let refreshed = edits
  for (const cells of rows) {
    const key = rowKeyOf(shape, cells)
    const row = edits.rows[key]
    if (!row) continue
    const now = { ...row, seen: cells }
    refreshed = withRow(refreshed, key, { ...now, cells: changedCells(shape, now) })
  }
  return refreshed
}

/**
 * Counts the changes: one for each row.
 *
 * @example changeCount(document.edits) // 2
 */
export function changeCount(edits: TableEdits): number {
  return Object.keys(edits.rows).length + edits.added.length
}

const valuesOf = (cells: Record<string, CellValue>): ColumnValue[] =>
  Object.entries(cells).map(([column, cell]) => ({ column, ...cell }))

function updateOf(shape: TableShape, { key, seen, cells }: EditedRow): TableChange {
  const before = shape.columns.flatMap(({ name }, index) => {
    const cell = seen[index]
    return name in cells && cell ? [{ column: name, ...cell }] : []
  })
  return { kind: 'update', key, before, after: valuesOf(cells) }
}

/**
 * Returns the changes in the order they are applied: what is edited, deleted and added.
 *
 * @example await service.apply(id, ref, changesOf(document.edits, shape))
 */
export function changesOf(edits: TableEdits, shape: TableShape): TableChange[] {
  const rows = Object.values(edits.rows)
  const nothing = { key: [], before: [], after: [] }
  return [
    ...rows.filter((row) => !row.isDeleted).map((row) => updateOf(shape, row)),
    ...rows
      .filter((row) => row.isDeleted)
      .map(({ key }): TableChange => ({ ...nothing, kind: 'delete', key })),
    // The oldest first: the last one that was added is on top.
    ...edits.added
      .toReversed()
      .map(({ cells }): TableChange => ({ ...nothing, kind: 'insert', after: valuesOf(cells) })),
  ]
}
