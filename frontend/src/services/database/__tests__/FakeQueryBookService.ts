import type { ConnectionId } from '../../../types/database/connection'
import type {
  RememberedRun,
  SavedQuery,
  SavedQueryDetails,
  SavedQueryId,
} from '../../../types/database/queryBook'
import type { QueryBookService } from '../queryBookService'

/** A saved query of the connection "c-1" that reads `orders`, overridable field by field. */
export function savedQuery(over: Partial<SavedQuery> = {}): SavedQuery {
  return {
    id: 's-1',
    name: 'Best customers',
    text: 'SELECT 1',
    database: 'shop',
    inAll: false,
    ...over,
  }
}

/** A query that gave one row, overridable field by field. */
export function rememberedRun(over: Partial<RememberedRun> = {}): RememberedRun {
  return {
    id: 1,
    database: 'shop',
    text: 'SELECT 1',
    outcome: 'read',
    amount: 1,
    hasMore: false,
    milliseconds: 4,
    message: '',
    ranAt: 0,
    times: 1,
    ...over,
  }
}

/** An error of the backend, such as "name_taken". */
export function queryBookError(kind: string, detail = kind): Error {
  return new Error(kind, { cause: { code: `querybook.${kind}`, detail, params: {} } })
}

/**
 * Saved queries and a history in memory. What is not `inAll` is of every connection in
 * `owners`, or of "c-1". An error in `errors` makes the call of that name reject.
 */
export class FakeQueryBookService implements QueryBookService {
  errors: Partial<Record<keyof QueryBookService, Error>> = {}
  runs: RememberedRun[] = []
  private owners: Record<SavedQueryId, ConnectionId> = {}

  constructor(public queries: SavedQuery[] = []) {}

  private check(name: keyof QueryBookService): void {
    const error = this.errors[name]
    if (error) throw error
  }

  async saved(connection: ConnectionId): Promise<SavedQuery[]> {
    this.check('saved')
    return this.queries
      .filter(({ id, inAll }) => inAll || (this.owners[id] ?? 'c-1') === connection)
      .sort((one, other) => one.name.localeCompare(other.name))
  }

  async save(
    connection: ConnectionId,
    id: SavedQueryId | null,
    details: SavedQueryDetails,
  ): Promise<SavedQuery> {
    this.check('save')
    const query = { ...details, id: id ?? `new-${details.name}` }
    this.owners[query.id] = connection
    this.queries = [...this.queries.filter((known) => known.id !== query.id), query]
    return query
  }

  async delete(id: SavedQueryId): Promise<void> {
    this.check('delete')
    this.queries = this.queries.filter((known) => known.id !== id)
  }

  async history(): Promise<RememberedRun[]> {
    this.check('history')
    return [...this.runs]
  }

  async removeRun(_: ConnectionId, run: RememberedRun['id']): Promise<void> {
    this.check('removeRun')
    this.runs = this.runs.filter(({ id }) => id !== run)
  }

  async forgetHistory(): Promise<void> {
    this.check('forgetHistory')
    this.runs = []
  }
}
