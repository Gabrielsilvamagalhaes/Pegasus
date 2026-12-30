import type { InjectionKey } from 'vue'
import type {
  ConnectionId,
  DatabaseConnection,
  DatabaseDetails,
  DatabaseServer,
} from '../../types/database/connection'
import type { DatabaseQuery, QueryResult, QueryTabId } from '../../types/database/query'
import type {
  FileFormat,
  RowSelection,
  TableChange,
  TablePage,
  TableRef,
  TableShape,
  TableSummary,
} from '../../types/database/table'
import type { CallFailure } from '../callFailure'
import type { Unsubscribe } from '../terminal/terminalService'

/** What the backend says of a connection it opened. */
export interface OpenedDatabase {
  server: DatabaseServer
  databases: string[]
  /** Why the keyring did not take the password. The connection works. */
  passwordProblem: CallFailure | null
}

/** The connections that are saved, and what opens and ends them. */
export interface DatabaseConnections {
  list(): Promise<DatabaseConnection[]>
  /** Creates when `id` is null. Changing one ends it. */
  save(
    id: ConnectionId | null,
    details: DatabaseDetails,
    keepsPassword: boolean,
  ): Promise<DatabaseConnection>
  /** Removes it with its password. */
  delete(id: ConnectionId): Promise<void>
  setReadOnly(id: ConnectionId, isReadOnly: boolean): Promise<void>
  /** With null for the password that is saved. */
  connect(id: ConnectionId, password: string | null, remembers: boolean): Promise<OpenedDatabase>
  /** Logs in as a form says, and leaves. */
  test(
    id: ConnectionId | null,
    details: DatabaseDetails,
    password: string | null,
  ): Promise<DatabaseServer>
  /** Ends it, also while it is being opened. */
  disconnect(id: ConnectionId): Promise<void>
  /** Returns the path of a file, or nothing. */
  chooseCertificate(): Promise<string>
  /** Told of a connection that ended on its own. */
  onEnded(listener: (id: ConnectionId) => void): Unsubscribe
}

/** What an open connection reads and changes. */
export interface DatabaseReader {
  tables(id: ConnectionId, database: string): Promise<TableSummary[]>
  shape(id: ConnectionId, table: TableRef): Promise<TableShape>
  createStatement(id: ConnectionId, table: TableRef): Promise<string>
  rows(
    id: ConnectionId,
    table: TableRef,
    selection: RowSelection,
    offset: number,
  ): Promise<TablePage>
  /** Returns -1 where counting takes too long. */
  countRows(id: ConnectionId, table: TableRef, selection: RowSelection): Promise<number>
  /** The SQL that `apply` would run. */
  preview(id: ConnectionId, table: TableRef, changes: TableChange[]): Promise<string[]>
  /** Runs the changes in one transaction. */
  apply(id: ConnectionId, table: TableRef, changes: TableChange[]): Promise<void>
  /** Saves every row. Returns the name of the file, or nothing when the user chose no place. */
  saveRows(
    id: ConnectionId,
    table: TableRef,
    selection: RowSelection,
    format: FileFormat,
  ): Promise<string>
}

/** What a query tab does. */
export interface DatabaseQueries {
  run(id: ConnectionId, tab: QueryTabId, query: DatabaseQuery): Promise<QueryResult>
  stop(id: ConnectionId, tab: QueryTabId): Promise<void>
  /** Ends the connection of a tab that was closed. */
  closeTab(id: ConnectionId, tab: QueryTabId): Promise<void>
  /** As `saveRows`, for every row of the last statement, which runs again. */
  saveResult(
    id: ConnectionId,
    tab: QueryTabId,
    query: DatabaseQuery,
    format: FileFormat,
  ): Promise<string>
}

/**
 * The databases of the user. Every call rejects with an error that `readCallFailure`
 * understands.
 */
export type DatabaseService = DatabaseConnections & DatabaseReader & DatabaseQueries

/**
 * Injects the database service.
 *
 * @example const service = inject(databaseServiceKey, null)
 */
export const databaseServiceKey: InjectionKey<DatabaseService> = Symbol('DatabaseService')
