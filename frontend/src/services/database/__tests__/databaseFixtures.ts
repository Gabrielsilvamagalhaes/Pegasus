import type { DatabaseConnection } from '../../../types/database/connection'
import type { CellValue, TableColumn, TableShape } from '../../../types/database/table'

/** A saved connection to a direct server, overridable field by field. */
export function connection(over: Partial<DatabaseConnection> = {}): DatabaseConnection {
  return {
    id: 'c-1',
    name: 'storefront',
    engine: 'mysql',
    reach: 'direct',
    hostId: '',
    address: 'db.example.com',
    port: 3306,
    encryption: 'verified',
    certificate: '',
    user: 'app',
    database: '',
    readOnly: false,
    agentAllowed: false,
    agentReadsFreely: false,
    hasPassword: true,
    ...over,
  }
}

/** A value as the server writes it, and NULL for null. */
export function cell(text: string | null, isCut = false): CellValue {
  return { text: text ?? '', isNull: text === null, isCut }
}

/** A column that takes any text, overridable field by field. */
export function column(name: string, over: Partial<TableColumn> = {}): TableColumn {
  return {
    name,
    type: 'varchar(80)',
    family: 'varchar',
    kind: 'text',
    isNullable: true,
    hasDefault: false,
    default: '',
    countsUp: false,
    isGenerated: false,
    isPrimary: false,
    comment: '',
    pointsTo: null,
    ...over,
  }
}

/** The table `orders`: id, customer_id, status and a note that can be NULL. */
export function ordersShape(over: Partial<TableShape> = {}): TableShape {
  const id = { type: 'int', family: 'int', kind: 'number', isNullable: false } as const
  const customers = { table: { database: 'shop', name: 'customers' }, column: 'id' }
  const states = "enum('pending','paid','shipped')"
  return {
    columns: [
      column('id', { ...id, isPrimary: true, countsUp: true }),
      column('customer_id', { ...id, pointsTo: customers }),
      column('status', { type: states, family: 'enum', isNullable: false }),
      column('note'),
    ],
    indexes: [{ name: 'PRIMARY', columns: ['id'], isUnique: true }],
    key: ['id'],
    hasTransactions: true,
    ...over,
  }
}

/** Three rows of `orders`, or as many as asked for. */
export function orderRows(count = 3): CellValue[][] {
  return Array.from({ length: count }, (_, index) => [
    cell(String(index + 1)),
    cell(String(7 + index)),
    cell(index % 2 ? 'paid' : 'pending'),
    cell(index % 2 ? null : `Note ${index + 1}`),
  ])
}

/** An error of the backend, such as "login_refused". */
export function databaseError(kind: string, params: Record<string, string> = {}): Error {
  return new Error(kind, { cause: { code: `database.${kind}`, detail: kind, params } })
}
