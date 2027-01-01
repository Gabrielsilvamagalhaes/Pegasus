import { defineStore } from 'pinia'
import { type Reactive, type Ref, reactive, ref, type ShallowRef, shallowRef } from 'vue'
import type { CallFailure } from '../../services/callFailure'
import type { ConnectionId } from '../../types/database/connection'
import type { DatabaseDocument, DatabaseLink, QueryDocument } from '../../types/database/document'
import type {
  RememberedRun,
  SavedQuery,
  SavedQueryDetails,
  SavedQueryId,
} from '../../types/database/queryBook'

/** How many queries of the history show at first, and with every "more". */
export const shownRuns = 100

/** What was read of a connection, and why it could not be read again. */
export interface QueryList<Item> {
  items: Item[]
  failure: CallFailure | null
}

/** What waits for an answer of the user in a dialog. */
export type QueryBookQuestion =
  | {
      kind: 'save'
      link: DatabaseLink
      /** The one to change, or null for a new one. */
      id: SavedQueryId | null
      details: SavedQueryDetails
      /** The tab that becomes the saved query, if it is of one. */
      query: QueryDocument | null
    }
  | { kind: 'delete'; link: DatabaseLink; saved: SavedQuery }
  | { kind: 'forget'; link: DatabaseLink }
  | { kind: 'leave'; link: DatabaseLink; query: QueryDocument }

/** Where the user is in the history, which another tab keeps. */
export interface HistorySight {
  search: string
  /** How many show. */
  limit: number
  /** How far the list is scrolled. */
  top: number
}

/** The saved queries and the history of the connections in use. */
export interface QueryBookStore {
  saved: ShallowRef<Record<ConnectionId, QueryList<SavedQuery>>>
  history: ShallowRef<Record<ConnectionId, QueryList<RememberedRun>>>
  /** The history shows beside every query. */
  isHistoryShown: Ref<boolean>
  sight: Reactive<HistorySight>
  question: ShallowRef<QueryBookQuestion | null>
  /** The saved query that a tab is of. Null for a table too, and once it is deleted. */
  savedOf(id: ConnectionId, document: DatabaseDocument): SavedQuery | null
  /** Whether a tab has changes that its saved query has not. */
  isEdited(id: ConnectionId, document: DatabaseDocument): boolean
  editedCount(link: DatabaseLink): number
  /** Shows the history from its start, or hides it. */
  toggleHistory(): void
}

/**
 * The queries that the user saved, and those that ran.
 *
 * @example const book = useQueryBookStore(); book.savedOf(link.id, query)?.name
 */
export const useQueryBookStore = defineStore('queryBook', (): QueryBookStore => {
  const saved = shallowRef<Record<ConnectionId, QueryList<SavedQuery>>>({})
  const isHistoryShown = ref(false)
  const sight = reactive<HistorySight>({ search: '', limit: shownRuns, top: 0 })
  const savedOf: QueryBookStore['savedOf'] = (id, document) => {
    if (document.kind !== 'query' || !document.savedId) return null
    return saved.value[id]?.items.find((query) => query.id === document.savedId) ?? null
  }
  const isEdited: QueryBookStore['isEdited'] = (id, document) => {
    const query = savedOf(id, document)
    return !!query && document.kind === 'query' && query.text !== document.text
  }
  return {
    saved,
    history: shallowRef({}),
    isHistoryShown,
    sight,
    question: shallowRef(null),
    savedOf,
    isEdited,
    editedCount: ({ id, documents }) => documents.filter((open) => isEdited(id, open)).length,
    toggleHistory: () => {
      isHistoryShown.value = !isHistoryShown.value
      Object.assign(sight, { search: '', limit: shownRuns, top: 0 })
    },
  }
})
