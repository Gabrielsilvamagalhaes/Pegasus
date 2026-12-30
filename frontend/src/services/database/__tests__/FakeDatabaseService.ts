import type {
  ConnectionId,
  DatabaseConnection,
  DatabaseDetails,
  DatabaseServer,
} from '../../../types/database/connection'
import type { DatabaseQuery, QueryResult, QueryTabId } from '../../../types/database/query'
import type {
  CellValue,
  FileFormat,
  RowSelection,
  TableChange,
  TablePage,
  TableRef,
  TableShape,
  TableSummary,
} from '../../../types/database/table'
import type { DatabaseService, OpenedDatabase } from '../databaseService'
import { orderRows, ordersShape } from './databaseFixtures'

/** The rows of a page, as in internal/mysql. */
const pageRows = 100

/**
 * A MySQL server in memory, with the table `orders` in the database `shop`. An error in
 * `errors` makes the call of that name reject. `hold` keeps a call waiting until its
 * result is called.
 */
export class FakeDatabaseService implements DatabaseService {
  errors: Partial<Record<keyof DatabaseService, Error>> = {}
  readonly calls: [name: keyof DatabaseService, ...given: unknown[]][] = []
  opened: OpenedDatabase = {
    server: { product: 'MySQL', version: '8.4.3' },
    databases: ['shop'],
    passwordProblem: null,
  }
  tablesFound: TableSummary[] = [
    { name: 'customers', isView: false, rows: 2 },
    { name: 'orders', isView: false, rows: 3 },
    { name: 'paid', isView: true, rows: -1 },
  ]
  shapeFound: TableShape = ordersShape()
  rowsFound: CellValue[][] = orderRows()
  result: QueryResult = {
    columns: [{ name: 'n', kind: 'number' }],
    rows: [[{ text: '1', isNull: false, isCut: false }]],
    hasMore: false,
    canRepeat: true,
    changed: 0,
    statements: 1,
    milliseconds: 4,
  }
  certificate = '/home/ana/ca.pem'
  /** Whether the user chose a place for a file. */
  isPlaceChosen = true
  private held: Partial<Record<keyof DatabaseService, Promise<void>>> = {}
  private listeners = new Set<(id: ConnectionId) => void>()

  constructor(public saved: DatabaseConnection[] = []) {}

  /** What the calls of one name were given. */
  given(name: keyof DatabaseService): unknown[][] {
    return this.calls.filter(([called]) => called === name).map(([, ...given]) => given)
  }

  hold(name: keyof DatabaseService): () => void {
    let release = () => {}
    this.held[name] = new Promise((resolve) => {
      release = resolve
    })
    return () => {
      delete this.held[name]
      release()
    }
  }

  /** Plays a connection that ends on its own. */
  end(id: ConnectionId): void {
    for (const listener of this.listeners) listener(id)
  }

  private async answer<T>(
    name: keyof DatabaseService,
    given: unknown[],
    value: () => T,
  ): Promise<T> {
    this.calls.push([name, ...given])
    await this.held[name]
    const error = this.errors[name]
    if (error) throw error
    return value()
  }

  list = () => this.answer('list', [], () => [...this.saved])

  save(
    id: ConnectionId | null,
    details: DatabaseDetails,
    keepsPassword: boolean,
  ): Promise<DatabaseConnection> {
    return this.answer('save', [id, details, keepsPassword], () => {
      const connection = { ...details, id: id ?? `new-${details.name}`, hasPassword: false }
      this.saved = [...this.saved.filter((known) => known.id !== connection.id), connection]
      return connection
    })
  }

  delete = (id: ConnectionId) =>
    this.answer('delete', [id], () => {
      this.saved = this.saved.filter((known) => known.id !== id)
    })

  setReadOnly = (id: ConnectionId, isReadOnly: boolean) =>
    this.answer('setReadOnly', [id, isReadOnly], () => {})

  connect = (id: ConnectionId, password: string | null, remembers: boolean) =>
    this.answer('connect', [id, password, remembers], () => this.opened)

  test = (id: ConnectionId | null, details: DatabaseDetails, password: string | null) =>
    this.answer('test', [id, details, password], (): DatabaseServer => this.opened.server)

  disconnect = (id: ConnectionId) => this.answer('disconnect', [id], () => {})
  chooseCertificate = () => this.answer('chooseCertificate', [], () => this.certificate)

  onEnded(listener: (id: ConnectionId) => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  tables = (id: ConnectionId, database: string) =>
    this.answer('tables', [id, database], () => this.tablesFound)

  shape = (id: ConnectionId, table: TableRef) =>
    this.answer('shape', [id, table], () => this.shapeFound)

  createStatement = (id: ConnectionId, table: TableRef) =>
    this.answer('createStatement', [id, table], () => `CREATE TABLE \`${table.name}\` ()`)

  /** Knows no filter but "is". */
  private matching({ column, comparison, value }: RowSelection): CellValue[][] {
    const place = this.shapeFound.columns.findIndex(({ name }) => name === column)
    if (place < 0 || comparison !== 'is') return this.rowsFound
    return this.rowsFound.filter((cells) => cells[place]?.text === value)
  }

  rows = (id: ConnectionId, table: TableRef, selection: RowSelection, offset: number) =>
    this.answer('rows', [id, table, selection, offset], (): TablePage => {
      const found = this.matching(selection)
      const end = offset + pageRows
      return { rows: found.slice(offset, end), hasMore: found.length > end }
    })

  countRows = (id: ConnectionId, table: TableRef, selection: RowSelection) =>
    this.answer('countRows', [id, table, selection], () => this.matching(selection).length)

  preview = (id: ConnectionId, table: TableRef, changes: TableChange[]) =>
    this.answer('preview', [id, table, changes], () =>
      changes.map(({ kind }) => `${kind.toUpperCase()} ${table.name}`),
    )

  apply = (id: ConnectionId, table: TableRef, changes: TableChange[]) =>
    this.answer('apply', [id, table, changes], () => {})

  saveRows = (id: ConnectionId, table: TableRef, selection: RowSelection, format: FileFormat) =>
    this.answer('saveRows', [id, table, selection, format], () =>
      this.isPlaceChosen ? `${table.name}.${format}` : '',
    )

  run = (id: ConnectionId, tab: QueryTabId, query: DatabaseQuery) =>
    this.answer('run', [id, tab, query], () => this.result)

  stop = (id: ConnectionId, tab: QueryTabId) => this.answer('stop', [id, tab], () => {})
  closeTab = (id: ConnectionId, tab: QueryTabId) => this.answer('closeTab', [id, tab], () => {})

  saveResult = (id: ConnectionId, tab: QueryTabId, query: DatabaseQuery, format: FileFormat) =>
    this.answer('saveResult', [id, tab, query, format], () =>
      this.isPlaceChosen ? `query.${format}` : '',
    )
}
