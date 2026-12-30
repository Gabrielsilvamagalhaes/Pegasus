import type { CellValue, ValueKind } from './table'

/** Identifies a query tab, which has a connection of its own in the backend. */
export type QueryTabId = string

/** What a query tab runs. */
export interface DatabaseQuery {
  text: string
  /** Where names without a database are, when the tab runs its first query. */
  database: string
  /** How many rows to read, 0 for the usual. */
  limit: number
  /** Runs the last statement alone, to read more of its rows. */
  onlyLast: boolean
  /** The user agreed to reach every row of a table. */
  isConfirmed: boolean
}

/** One column of a result. */
export interface ResultColumn {
  name: string
  kind: ValueKind
}

/** What the last statement of a query gave. */
export interface QueryResult {
  /** None for a statement that gives no rows. */
  columns: ResultColumn[]
  rows: CellValue[][]
  hasMore: boolean
  /** The statement only reads, so it can run again. */
  canRepeat: boolean
  /** How many rows a statement without rows reached. */
  changed: number
  statements: number
  milliseconds: number
}
