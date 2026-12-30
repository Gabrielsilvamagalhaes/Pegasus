import type {
  DatabaseConnection,
  DatabaseDetails,
  DatabaseServer,
} from '../../types/database/connection'
import type { DatabaseQuery, QueryResult } from '../../types/database/query'
import type {
  CellValue,
  FileFormat,
  RowSelection,
  TableChange,
  TablePage,
  TableRef,
  TableShape,
  TableSummary,
} from '../../types/database/table'
import type { Bound } from '../bound'
import type { CallFailure } from '../callFailure'
import type {
  DatabaseConnections,
  DatabaseQueries,
  DatabaseReader,
  DatabaseService,
} from './databaseService'

/** An opened connection as the backend sends it: DatabaseOpened in internal/app. */
export interface SentOpening {
  server: DatabaseServer
  databases: string[] | null
  passwordProblem: {
    code: string
    detail: string
    params?: { [name: string]: string | undefined } | null
  } | null
}

/** The functions of DatabaseService in internal/app. */
export interface DatabaseBindings {
  ListDatabaseConnections(): PromiseLike<Bound<DatabaseConnection[]>>
  SaveDatabaseConnection(
    id: string,
    details: Bound<DatabaseDetails>,
    keepsPassword: boolean,
  ): PromiseLike<Bound<DatabaseConnection>>
  DeleteDatabaseConnection(id: string): PromiseLike<void>
  SetDatabaseReadOnly(id: string, isReadOnly: boolean): PromiseLike<void>
  ConnectDatabase(id: string, password: string | null, remembers: boolean): PromiseLike<SentOpening>
  TestDatabaseConnection(
    id: string,
    details: Bound<DatabaseDetails>,
    password: string | null,
  ): PromiseLike<DatabaseServer>
  DisconnectDatabase(id: string): PromiseLike<void>
  ChooseDatabaseCertificate(): PromiseLike<string>
  DatabaseTables(id: string, database: string): PromiseLike<Bound<TableSummary[]>>
  DatabaseTable(id: string, table: TableRef): PromiseLike<Bound<TableShape>>
  TableCreateStatement(id: string, table: TableRef): PromiseLike<string>
  TableRows(
    id: string,
    table: TableRef,
    selection: Bound<RowSelection>,
    offset: number,
  ): PromiseLike<Bound<TablePage>>
  CountTableRows(id: string, table: TableRef, selection: Bound<RowSelection>): PromiseLike<number>
  PreviewTableChanges(
    id: string,
    table: TableRef,
    changes: Bound<TableChange[]>,
  ): PromiseLike<string[] | null>
  ApplyTableChanges(id: string, table: TableRef, changes: Bound<TableChange[]>): PromiseLike<void>
  SaveTableRows(
    id: string,
    table: TableRef,
    selection: Bound<RowSelection>,
    format: Bound<FileFormat>,
  ): PromiseLike<string>
  RunDatabaseQuery(id: string, tab: string, query: DatabaseQuery): PromiseLike<Bound<QueryResult>>
  StopDatabaseQuery(id: string, tab: string): PromiseLike<void>
  CloseDatabaseQuery(id: string, tab: string): PromiseLike<void>
  SaveQueryRows(
    id: string,
    tab: string,
    query: DatabaseQuery,
    format: Bound<FileFormat>,
  ): PromiseLike<string>
}

/** The part of the Wails event API this service uses. */
export interface DatabaseEventSource {
  On(
    name: 'database:ended',
    listener: (event: { data: { connectionId: string } }) => void,
  ): () => void
}

function rowsOf(sent: Bound<CellValue[][]>): CellValue[][] {
  return (sent ?? []).map((cells) => cells ?? [])
}

function shapeOf(sent: Bound<TableShape>): TableShape {
  return {
    ...sent,
    columns: (sent.columns ?? []) as TableShape['columns'],
    indexes: (sent.indexes ?? []).map((index) => ({ ...index, columns: index.columns ?? [] })),
    key: sent.key ?? [],
  }
}

function problemOf(sent: SentOpening['passwordProblem']): CallFailure | null {
  return sent && { ...sent, params: (sent.params ?? {}) as CallFailure['params'] }
}

function connectionsOver(
  bindings: DatabaseBindings,
  events: DatabaseEventSource,
): DatabaseConnections {
  return {
    list: async () => ((await bindings.ListDatabaseConnections()) ?? []) as DatabaseConnection[],
    save: async (id, details, keepsPassword) =>
      (await bindings.SaveDatabaseConnection(
        id ?? '',
        details,
        keepsPassword,
      )) as DatabaseConnection,
    delete: async (id) => bindings.DeleteDatabaseConnection(id),
    setReadOnly: async (id, isReadOnly) => bindings.SetDatabaseReadOnly(id, isReadOnly),
    connect: async (id, password, remembers) => {
      const sent = await bindings.ConnectDatabase(id, password, remembers)
      const passwordProblem = problemOf(sent.passwordProblem)
      return { server: sent.server, databases: sent.databases ?? [], passwordProblem }
    },
    test: async (id, details, password) =>
      bindings.TestDatabaseConnection(id ?? '', details, password),
    disconnect: async (id) => bindings.DisconnectDatabase(id),
    chooseCertificate: async () => bindings.ChooseDatabaseCertificate(),
    onEnded: (listener) => events.On('database:ended', ({ data }) => listener(data.connectionId)),
  }
}

function readerOver(bindings: DatabaseBindings): DatabaseReader {
  return {
    tables: async (id, database) => (await bindings.DatabaseTables(id, database)) ?? [],
    shape: async (id, table) => shapeOf(await bindings.DatabaseTable(id, table)),
    createStatement: async (id, table) => bindings.TableCreateStatement(id, table),
    rows: async (id, table, selection, offset) => {
      const page = await bindings.TableRows(id, table, selection, offset)
      return { rows: rowsOf(page.rows), hasMore: page.hasMore }
    },
    countRows: async (id, table, selection) => bindings.CountTableRows(id, table, selection),
    preview: async (id, table, changes) =>
      (await bindings.PreviewTableChanges(id, table, changes)) ?? [],
    apply: async (id, table, changes) => bindings.ApplyTableChanges(id, table, changes),
    saveRows: async (id, table, selection, format) =>
      bindings.SaveTableRows(id, table, selection, format),
  }
}

function queriesOver(bindings: DatabaseBindings): DatabaseQueries {
  return {
    run: async (id, tab, query) => {
      const sent = await bindings.RunDatabaseQuery(id, tab, query)
      const columns = (sent.columns ?? []) as QueryResult['columns']
      return { ...sent, columns, rows: rowsOf(sent.rows) }
    },
    stop: async (id, tab) => bindings.StopDatabaseQuery(id, tab),
    closeTab: async (id, tab) => bindings.CloseDatabaseQuery(id, tab),
    saveResult: async (id, tab, query, format) => bindings.SaveQueryRows(id, tab, query, format),
  }
}

/**
 * Creates the DatabaseService that talks to the Go backend.
 *
 * @example createWailsDatabaseService(databaseBindings, Events)
 */
export function createWailsDatabaseService(
  bindings: DatabaseBindings,
  events: DatabaseEventSource,
): DatabaseService {
  return { ...connectionsOver(bindings, events), ...readerOver(bindings), ...queriesOver(bindings) }
}
