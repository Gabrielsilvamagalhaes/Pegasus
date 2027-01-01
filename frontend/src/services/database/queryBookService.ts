import type { InjectionKey } from 'vue'
import type { ConnectionId } from '../../types/database/connection'
import type {
  RememberedRun,
  SavedQuery,
  SavedQueryDetails,
  SavedQueryId,
} from '../../types/database/queryBook'

/**
 * The queries that the user saved, and those that ran. Both stay on this computer. Every
 * call rejects with an error that `readCallFailure` understands.
 */
export interface QueryBookService {
  /** Those of a connection and those of all connections, by name. */
  saved(connection: ConnectionId): Promise<SavedQuery[]>
  /** Creates when `id` is null. */
  save(
    connection: ConnectionId,
    id: SavedQueryId | null,
    details: SavedQueryDetails,
  ): Promise<SavedQuery>
  delete(id: SavedQueryId): Promise<void>
  /** What ran in a connection, the latest first. */
  history(connection: ConnectionId): Promise<RememberedRun[]>
  removeRun(connection: ConnectionId, run: RememberedRun['id']): Promise<void>
  /** Empties the history of a connection. */
  forgetHistory(connection: ConnectionId): Promise<void>
}

/**
 * Injects the service of saved queries and the history.
 *
 * @example const book = injectRequired(queryBookServiceKey)
 */
export const queryBookServiceKey: InjectionKey<QueryBookService> = Symbol('QueryBookService')
