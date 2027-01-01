import { readCallFailure } from '../../services/callFailure'
import type { QueryBookService } from '../../services/database/queryBookService'
import { useQueryBookStore } from '../../stores/database/useQueryBookStore'
import type { ConnectionId } from '../../types/database/connection'
import type { RememberedRun } from '../../types/database/queryBook'

/** What the user does with the history of a connection. */
export interface QueryHistoryActions {
  load(id: ConnectionId): Promise<void>
  remove(id: ConnectionId, run: RememberedRun): Promise<void>
  /** Empties it. Rejects when it fails. */
  forget(id: ConnectionId): Promise<void>
}

/**
 * Reads the queries that ran, and forgets them. That it fails shows with the list.
 *
 * @example const history = useQueryHistory(book); await history.load(link.id)
 */
export function useQueryHistory(book: QueryBookService): QueryHistoryActions {
  const store = useQueryBookStore()
  const keep = (id: ConnectionId, list: Partial<(typeof store.history)[ConnectionId]>) => {
    const items = store.history[id]?.items ?? []
    store.history = { ...store.history, [id]: { items, failure: null, ...list } }
  }
  const load = async (id: ConnectionId) => {
    try {
      keep(id, { items: await book.history(id) })
    } catch (error) {
      keep(id, { failure: readCallFailure(error) })
    }
  }
  return {
    load,
    remove: async (id, run) => {
      try {
        await book.removeRun(id, run.id)
      } catch (error) {
        return keep(id, { failure: readCallFailure(error) })
      }
      await load(id)
    },
    forget: async (id) => {
      await book.forgetHistory(id)
      await load(id)
    },
  }
}
