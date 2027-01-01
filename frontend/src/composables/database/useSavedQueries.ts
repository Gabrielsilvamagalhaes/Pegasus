import { useI18n } from 'vue-i18n'
import { readCallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'
import type { QueryBookService } from '../../services/database/queryBookService'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { ConnectionId } from '../../types/database/connection'
import type { DatabaseLink, QueryDocument } from '../../types/database/document'
import type { SavedQuery, SavedQueryDetails, SavedQueryId } from '../../types/database/queryBook'
import { useDatabaseDocuments } from './useDatabaseDocuments'

/** What the user does with saved queries. What writes rejects when it fails. */
export interface SavedQueryActions {
  load(id: ConnectionId): Promise<void>
  /** Shows the tab of a saved query, and makes one if there is none. */
  open(link: DatabaseLink, saved: SavedQuery): void
  /** Creates one when `id` is null. */
  save(
    link: DatabaseLink,
    id: SavedQueryId | null,
    details: SavedQueryDetails,
  ): Promise<SavedQueryId>
  /** Saves the text of a tab in the saved query it is of. */
  saveChanges(link: DatabaseLink, query: QueryDocument): Promise<void>
  remove(link: DatabaseLink, saved: SavedQuery): Promise<void>
}

/** Keeps the last list when it cannot be read again. */
function savedLoader(book: QueryBookService): SavedQueryActions['load'] {
  const store = useQueryBookStore()
  return async (id) => {
    const keep = (list: Partial<(typeof store.saved)[ConnectionId]>) => {
      const items = store.saved[id]?.items ?? []
      store.saved = { ...store.saved, [id]: { items, failure: null, ...list } }
    }
    try {
      keep({ items: await book.saved(id) })
    } catch (error) {
      keep({ failure: readCallFailure(error) })
    }
  }
}

/**
 * Opens, saves and deletes the queries of the sidebar. Each connection in use reads its
 * list again after a change, as a query may be in all of them.
 *
 * @example const saved = useSavedQueries(book, service); saved.open(link, query)
 */
export function useSavedQueries(
  book: QueryBookService,
  service: DatabaseService,
): SavedQueryActions {
  const { t } = useI18n()
  const store = useQueryBookStore()
  const documents = useDatabaseDocuments(service)
  const load = savedLoader(book)
  const loadAll = (id: ConnectionId) =>
    Promise.all([...new Set([id, ...Object.keys(store.saved)])].map(load))
  const save: SavedQueryActions['save'] = async (link, id, details) => {
    const saved = await book.save(link.id, id, details)
    await loadAll(link.id)
    link.notice = t('querybook.saved', { name: saved.name })
    return saved.id
  }
  return {
    load,
    save,
    open: (link, { id, text, database }) => {
      const known = link.documents.find((open) => open.kind === 'query' && open.savedId === id)
      if (known) link.shownId = known.id
      else documents.openQuery(link, { text, database, savedId: id })
    },
    saveChanges: async (link, query) => {
      const saved = store.savedOf(link.id, query)
      if (!saved) return
      const { id, ...details } = saved
      await save(link, id, { ...details, text: query.text })
    },
    remove: async (link, { id, name }) => {
      await book.delete(id)
      await loadAll(link.id)
      link.notice = t('querybook.deleted', { name })
    },
  }
}
