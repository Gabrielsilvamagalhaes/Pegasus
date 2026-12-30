import type { RowKey } from './document'

/** One value on screen. */
export interface GridCell {
  text: string
  /** Shown in place of a text: NULL, or what the server fills in for a new row. */
  note: '' | 'null' | 'new' | 'default'
  /** The user typed it, and it is not applied yet. */
  isEdited: boolean
  /** The value is longer than `text`. */
  isCut: boolean
}

/** One row on screen. */
export interface GridRow {
  key: RowKey
  state: 'plain' | 'added' | 'deleted'
  cells: GridCell[]
}

/** The heading of a column. */
export interface GridColumn {
  name: string
  /** Empty where it is not known. */
  type: string
  /** Numbers stand to the right. */
  isNumber: boolean
  order: 'none' | 'ascending' | 'descending'
  /** Its values lead to a row of another table. */
  isLink: boolean
}
