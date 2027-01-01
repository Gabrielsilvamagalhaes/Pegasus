import type { CallFailure } from '../../services/callFailure'
import type { ConnectionId, DatabaseServer } from './connection'
import type { QueryResult, QueryTabId } from './query'
import type { SavedQueryId } from './queryBook'
import type {
  CellValue,
  ColumnValue,
  RowSelection,
  TableRef,
  TableShape,
  TableSummary,
} from './table'

/** Tells one row of a table from the others: the values of its primary key. */
export type RowKey = string

/** A row of the table that the user changed or marked for deletion. */
export interface EditedRow {
  key: ColumnValue[]
  /** The row as the user saw it, in the order of the columns. */
  seen: CellValue[]
  /** What they typed, by column. */
  cells: Record<string, CellValue>
  isDeleted: boolean
}

/** A row that the user adds. */
export interface AddedRow {
  key: RowKey
  /** What they typed, by column. The rest takes its default. */
  cells: Record<string, CellValue>
}

/** What waits to be applied to a table. */
export interface TableEdits {
  rows: Record<RowKey, EditedRow>
  added: AddedRow[]
}

/** A cell of a grid. */
export interface CellPlace {
  row: RowKey
  /** The place of its column. */
  column: number
}

/** An open table. */
export interface TableDocument {
  kind: 'table'
  id: string
  ref: TableRef
  isView: boolean
  part: 'rows' | 'structure'
  shape: TableShape | null
  selection: RowSelection
  /** How many rows are before those on screen. */
  offset: number
  rows: CellValue[][]
  hasMore: boolean
  /** Null while they are being counted, -1 where that takes too long. */
  total: number | null
  edits: TableEdits
  picked: CellPlace | null
  failure: CallFailure | null
  isLoading: boolean
  /** Counts what was asked for, so that a late answer is told from the last one. */
  asked: number
}

/** An open query. Its ID is that of its tab in the backend. */
export interface QueryDocument {
  kind: 'query'
  id: QueryTabId
  /** In the title: Query 1. */
  number: number
  /** The saved query it is of, or null. That one may be deleted while this is open. */
  savedId: SavedQueryId | null
  /** Where its first query runs. */
  database: string
  text: string
  /** What ran last, which is what the result is of. */
  ran: string
  result: QueryResult | null
  failure: CallFailure | null
  isRunning: boolean
  /** Waits for the user, as it reaches every row of a table. */
  question: EveryRowQuestion | null
}

/** A query that reaches every row. Table and rows are empty where they are not known. */
export interface EveryRowQuestion {
  text: string
  verb: 'delete' | 'change'
  table: string
  rows: string
}

/** What is open of a database. */
export type DatabaseDocument = TableDocument | QueryDocument

/** The tables of one database in the sidebar. */
export interface TableList {
  tables: TableSummary[]
  failure: CallFailure | null
  isLoading: boolean
}

/** How a connection is doing. A lost one keeps what is on screen. */
export type LinkState = 'connecting' | 'open' | 'failed' | 'lost'

/** A connection in use, with what is open of it. */
export interface DatabaseLink {
  id: ConnectionId
  state: LinkState
  failure: CallFailure | null
  /** The password was typed for this attempt, so it is not that of the keyring. */
  wasTyped: boolean
  server: DatabaseServer | null
  databases: string[]
  /** The databases whose tables show in the sidebar. */
  expanded: string[]
  /** By name of the database. */
  lists: Record<string, TableList>
  documents: DatabaseDocument[]
  /** The document in front, empty for none. */
  shownId: string
  /** What was done last, such as "2 changes applied." */
  notice: string
  /** Counts the attempts to connect and the documents. */
  attempts: number
  created: number
}
