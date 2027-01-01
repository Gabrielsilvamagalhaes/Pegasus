import type { RememberedRun, SavedQuery, SavedQueryDetails } from '../../types/database/queryBook'
import type { Bound } from '../bound'
import type { QueryBookService } from './queryBookService'

/** The functions of QueryBookService in internal/app. */
export interface QueryBookBindings {
  SavedQueries(connection: string): PromiseLike<Bound<SavedQuery[]>>
  SaveQuery(
    connection: string,
    id: string,
    details: SavedQueryDetails,
  ): PromiseLike<Bound<SavedQuery>>
  DeleteSavedQuery(id: string): PromiseLike<void>
  QueryHistory(connection: string): PromiseLike<Bound<RememberedRun[]>>
  RemoveQueryRun(connection: string, id: number): PromiseLike<void>
  ForgetQueryHistory(connection: string): PromiseLike<void>
}

/**
 * Creates the QueryBookService that talks to the Go backend.
 *
 * @example createWailsQueryBookService(queryBookBindings)
 */
export function createWailsQueryBookService(bindings: QueryBookBindings): QueryBookService {
  return {
    saved: async (connection) => (await bindings.SavedQueries(connection)) ?? [],
    save: async (connection, id, details) => bindings.SaveQuery(connection, id ?? '', details),
    delete: async (id) => bindings.DeleteSavedQuery(id),
    history: async (connection) =>
      ((await bindings.QueryHistory(connection)) ?? []) as RememberedRun[],
    removeRun: async (connection, run) => bindings.RemoveQueryRun(connection, run),
    forgetHistory: async (connection) => bindings.ForgetQueryHistory(connection),
  }
}
