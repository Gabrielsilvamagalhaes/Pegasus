import type { DatabaseService } from '../../services/database/databaseService'
import { refreshedEdits, rowKeyOf, withoutEditedRow } from '../../services/database/tableEdits'
import type { DatabaseLink, RowKey, TableDocument } from '../../types/database/document'
import type { RowSelection, TableShape } from '../../types/database/table'
import { readLinkFailure } from './linkFailure'

/** How many rows a page has: PageRows in internal/mysql. */
export const pageRows = 100

/** What reads the rows of a table. */
export interface TableRows {
  /** Reads the page on screen, and what the table is made of if that is not known. */
  read(link: DatabaseLink, table: TableDocument): Promise<void>
  turnTo(link: DatabaseLink, table: TableDocument, offset: number): Promise<void>
  /** Shows other rows, from the first page on. */
  select(link: DatabaseLink, table: TableDocument, choice: Partial<RowSelection>): Promise<void>
  /**
   * Reads everything again, also the rows with changes that are on other pages. Changes
   * of rows that are gone go too. Returns how many.
   */
  readAgain(link: DatabaseLink, table: TableDocument): Promise<number>
}

/**
 * All rows, in the order of the primary key.
 *
 * @example await rows.select(link, table, everyRow())
 */
export function everyRow(): RowSelection {
  return { column: '', comparison: 'is', value: '', sortBy: '', descending: false }
}

/**
 * A selection as the backend takes it. An empty value is no filter yet: the user is about
 * to type one.
 *
 * @example await service.countRows(link.id, table.ref, sentSelection(table.selection))
 */
export function sentSelection(selection: RowSelection): RowSelection {
  return isFiltered(selection) ? selection : { ...selection, column: '' }
}

/**
 * Whether a selection leaves rows out.
 *
 * @example t(isFiltered(table.selection) ? 'database.table.noMatch' : 'database.table.empty')
 */
export function isFiltered({ column, comparison, value }: RowSelection): boolean {
  return column !== '' && (comparison === 'is_null' || value !== '')
}

type Reading = (link: DatabaseLink, table: TableDocument) => Promise<void>

/** `isAnew` reads what the table is made of again. The old rows stay until there are new ones. */
function pageReader(service: DatabaseService) {
  return async (link: DatabaseLink, table: TableDocument, isAnew = false) => {
    const turn = ++table.asked
    Object.assign(table, { isLoading: true, failure: null })
    try {
      const known = isAnew ? null : table.shape
      const shape = known ?? (await service.shape(link.id, table.ref))
      const selection = sentSelection(table.selection)
      const page = await service.rows(link.id, table.ref, selection, table.offset)
      if (turn !== table.asked) return
      const edits = refreshedEdits(table.edits, shape, page.rows)
      Object.assign(table, page, { shape, edits })
    } catch (error) {
      if (turn === table.asked) table.failure = readLinkFailure(link, error)
    } finally {
      if (turn === table.asked) table.isLoading = false
    }
  }
}

function rowCounter(service: DatabaseService): Reading {
  return async (link, table) => {
    const { selection } = table
    table.total = null
    // The page says why something fails. Without a number the rest still works.
    const total = await service
      .countRows(link.id, table.ref, sentSelection(selection))
      .catch(() => -1)
    if (selection === table.selection) table.total = total
  }
}

/** Finds a row by the first column of its key, among those that have the same there. */
async function findRow(
  service: DatabaseService,
  link: DatabaseLink,
  { ref, edits }: TableDocument,
  shape: TableShape,
  key: RowKey,
) {
  const first = edits.rows[key]?.key[0]
  if (!first) return undefined
  const selection = { ...everyRow(), column: first.column, value: first.text }
  const { rows } = await service.rows(link.id, ref, selection, 0)
  return rows.find((cells) => rowKeyOf(shape, cells) === key)
}

/** Reads the changed rows that are not on the page. Returns how many are gone. */
function restReader(service: DatabaseService): TableRows['readAgain'] {
  return async (link, table) => {
    const { shape } = table
    if (!shape) return 0
    const shown = new Set(table.rows.map((cells) => rowKeyOf(shape, cells)))
    let gone = 0
    for (const key of Object.keys(table.edits.rows)) {
      if (shown.has(key)) continue
      const cells = await findRow(service, link, table, shape, key)
      if (cells) table.edits = refreshedEdits(table.edits, shape, [cells])
      else {
        table.edits = withoutEditedRow(table.edits, key)
        gone++
      }
    }
    return gone
  }
}

/**
 * Reads the rows of the open tables. A late answer never takes the place of a newer one.
 *
 * @example const rows = useTableRows(service); await rows.select(link, table, { sortBy: 'id' })
 */
export function useTableRows(service: DatabaseService): TableRows {
  const read = pageReader(service)
  const count = rowCounter(service)
  const readRest = restReader(service)
  const readAll: Reading = async (link, table) => {
    await Promise.all([read(link, table), count(link, table)])
  }
  return {
    read: readAll,
    turnTo: (link, table, offset) => {
      Object.assign(table, { offset: Math.max(0, offset), picked: null })
      return read(link, table)
    },
    select: (link, table, choice) => {
      const selection = { ...table.selection, ...choice }
      Object.assign(table, { selection, offset: 0, picked: null })
      return readAll(link, table)
    },
    readAgain: async (link, table) => {
      await Promise.all([read(link, table, true), count(link, table)])
      if (table.failure) return 0
      try {
        return await readRest(link, table)
      } catch (error) {
        table.failure = readLinkFailure(link, error)
        return 0
      }
    },
  }
}
