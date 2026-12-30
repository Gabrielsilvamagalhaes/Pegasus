/** Names a table of a server. */
export interface TableRef {
  database: string
  name: string
}

/** A table in the list of its database. */
export interface TableSummary {
  name: string
  isView: boolean
  /** An estimate of the server, and -1 where it has none. */
  rows: number
}

/** How a value shows and how it is written. */
export type ValueKind = 'number' | 'text' | 'time' | 'json' | 'binary'

/** One column of a table. */
export interface TableColumn {
  name: string
  /** The full type, such as "decimal(10,2)". */
  type: string
  /** The type alone, such as "decimal". */
  family: string
  kind: ValueKind
  isNullable: boolean
  hasDefault: boolean
  default: string
  /** AUTO_INCREMENT. */
  countsUp: boolean
  /** Computed by the server, so nobody can write it. */
  isGenerated: boolean
  isPrimary: boolean
  comment: string
  /** The other end of a foreign key of this column alone. */
  pointsTo: { table: TableRef; column: string } | null
}

/** One index of a table. */
export interface TableIndex {
  name: string
  columns: string[]
  isUnique: boolean
}

/** What a table is made of. */
export interface TableShape {
  columns: TableColumn[]
  indexes: TableIndex[]
  /** The columns of the primary key, none for a table without one. */
  key: string[]
  /** False where changes cannot be taken back. */
  hasTransactions: boolean
}

/** One value as the server writes it. */
export interface CellValue {
  text: string
  isNull: boolean
  /** The value is longer than `text`. */
  isCut: boolean
}

/** Part of the rows of a table, with the cells in the order of its columns. */
export interface TablePage {
  rows: CellValue[][]
  hasMore: boolean
}

/** How a filter compares a column. */
export type Comparison = 'is' | 'is_not' | 'contains' | 'more_than' | 'less_than' | 'is_null'

/** Which rows of a table to show, and in what order. */
export interface RowSelection {
  /** Empty for all rows. */
  column: string
  comparison: Comparison
  value: string
  /** Empty for the order of the primary key. */
  sortBy: string
  descending: boolean
}

/** How saved rows are written: a line for each row, or a list with an object for each. */
export type FileFormat = 'csv' | 'json'

/** A value with the name of its column. */
export interface ColumnValue extends CellValue {
  column: string
}

/** What the user did to one row. */
export interface TableChange {
  kind: 'update' | 'delete' | 'insert'
  /** Finds the row. Empty for a new one. */
  key: ColumnValue[]
  /** What the user saw in the columns that change. */
  before: ColumnValue[]
  after: ColumnValue[]
}
