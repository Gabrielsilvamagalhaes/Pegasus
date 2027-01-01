import { shallowReactive } from 'vue'
import type { DatabaseService } from '../../services/database/databaseService'
import { noEdits } from '../../services/database/tableEdits'
import { useDatabaseStore } from '../../stores/database/useDatabaseStore'
import type {
  DatabaseDocument,
  DatabaseLink,
  QueryDocument,
  TableDocument,
} from '../../types/database/document'
import type { RowSelection, TableRef } from '../../types/database/table'
import { everyRow, useTableRows } from './useTableRows'

/** What a query tab starts with. */
export type GivenQuery = Pick<QueryDocument, 'text' | 'database' | 'savedId'>

/** What opens and closes tables and queries. */
export interface DatabaseDocuments {
  /** Shows a table, and only some of its rows if `choice` says so. */
  showTable(link: DatabaseLink, ref: TableRef, choice?: Partial<RowSelection>): void
  addQuery(link: DatabaseLink): void
  /** Opens a text in a tab of its own, in place of a blank one in front. Nothing runs. */
  openQuery(link: DatabaseLink, given: GivenQuery): void
  /** Shows the tab that has this text, or opens it as `openQuery` does. Nothing runs. */
  showQuery(link: DatabaseLink, given: GivenQuery): void
  /** Closes it with what waits to be applied. */
  close(link: DatabaseLink, document: DatabaseDocument): void
}

function newTable(link: DatabaseLink, ref: TableRef): TableDocument {
  const summary = link.lists[ref.database]?.tables.find(({ name }) => name === ref.name)
  return shallowReactive<TableDocument>({
    kind: 'table',
    id: `table-${++link.created}`,
    ref,
    isView: summary?.isView ?? false,
    part: 'rows',
    shape: null,
    selection: everyRow(),
    offset: 0,
    rows: [],
    hasMore: false,
    total: null,
    edits: noEdits(),
    picked: null,
    failure: null,
    isLoading: false,
    asked: 0,
  })
}

/** Where a new query runs: beside what is in front, or in the database that shows. */
function databaseInUse(link: DatabaseLink, chosen: string): string {
  const shown = link.documents.find(({ id }) => id === link.shownId)
  if (shown?.kind === 'table') return shown.ref.database
  return shown?.database || chosen || link.expanded.at(-1) || ''
}

function newQuery(link: DatabaseLink, given: GivenQuery): QueryDocument {
  const numbers = link.documents.map((open) => (open.kind === 'query' ? open.number : 0))
  return shallowReactive<QueryDocument>({
    kind: 'query',
    id: `query-${++link.created}`,
    number: Math.max(0, ...numbers) + 1,
    ...given,
    ran: '',
    result: null,
    failure: null,
    isRunning: false,
    question: null,
  })
}

function add(link: DatabaseLink, document: DatabaseDocument): void {
  link.documents = [...link.documents, document]
  link.shownId = document.id
}

/** The document beside the closed one takes its place. */
function remove(link: DatabaseLink, { id }: DatabaseDocument): void {
  const index = link.documents.findIndex((open) => open.id === id)
  link.documents = link.documents.filter((open) => open.id !== id)
  if (link.shownId !== id) return
  link.shownId = (link.documents[index] ?? link.documents[index - 1])?.id ?? ''
}

const isQuery =
  ({ text, database }: GivenQuery) =>
  (open: DatabaseDocument) =>
    open.kind === 'query' && open.text === text && open.database === database

const isTable = (ref: TableRef) => (open: DatabaseDocument) =>
  open.kind === 'table' && open.ref.database === ref.database && open.ref.name === ref.name

/**
 * Whether a query can run there. A database that was dropped since then is no place for it. A
 * connection that is still opening has not told its databases yet.
 */
const isPlace = ({ databases }: DatabaseLink, database: string) =>
  !!database && (!databases.length || databases.includes(database))

/** The query in front, while nothing is written in it. */
function blankQuery({ documents, shownId }: DatabaseLink): QueryDocument | null {
  const shown = documents.find(({ id }) => id === shownId)
  // One that is saved had its text deleted, which is a change to it.
  if (shown?.kind !== 'query' || shown.savedId || shown.isRunning) return null
  return shown.text.trim() ? null : shown
}

/**
 * Opens and closes the tables and queries of a connection. A table is open once.
 *
 * @example useDatabaseDocuments(service).showTable(link, { database: 'shop', name: 'orders' })
 */
export function useDatabaseDocuments(service: DatabaseService): DatabaseDocuments {
  const store = useDatabaseStore()
  const rows = useTableRows(service)
  const inUse = (link: DatabaseLink) => databaseInUse(link, store.find(link.id)?.database ?? '')
  const close = (link: DatabaseLink, document: DatabaseDocument) => {
    remove(link, document)
    // It fails only when the connection is gone, and its tabs with it.
    if (document.kind === 'query') service.closeTab(link.id, document.id).catch(() => {})
  }
  const openQuery = (link: DatabaseLink, given: GivenQuery) => {
    const database = isPlace(link, given.database) ? given.database : inUse(link)
    const blank = blankQuery(link)
    if (blank) close(link, blank)
    add(link, newQuery(link, { ...given, database }))
  }
  return {
    showTable: (link, ref, choice) => {
      const known = link.documents.find(isTable(ref)) as TableDocument | undefined
      const table = known ?? newTable(link, ref)
      if (known) link.shownId = known.id
      else add(link, table)
      if (choice) table.part = 'rows'
      if (choice) void rows.select(link, table, { ...everyRow(), ...choice })
      else if (!known) void rows.read(link, table)
    },
    addQuery: (link) =>
      add(link, newQuery(link, { text: '', database: inUse(link), savedId: null })),
    openQuery,
    showQuery: (link, given) => {
      const known = link.documents.find(isQuery(given))
      if (known) link.shownId = known.id
      else openQuery(link, given)
    },
    close,
  }
}
