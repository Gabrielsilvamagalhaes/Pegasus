import type { CallFailure } from '../../services/callFailure'
import type { DatabaseService } from '../../services/database/databaseService'
import type { DatabaseLink, EveryRowQuestion, QueryDocument } from '../../types/database/document'
import type { DatabaseQuery } from '../../types/database/query'
import { readLinkFailure } from './linkFailure'
import type { DatabaseLinks } from './useDatabaseLinks'

/** How many rows a result has at first, and with every "more": ResultRows in internal/mysql. */
export const resultRows = 1000

/** What a query tab can do. */
export interface QueryRuns {
  /** Runs a text. One that reaches every row of a table waits in `question` first. */
  run(link: DatabaseLink, query: QueryDocument, text: string): Promise<void>
  /** Runs what waits in `question`. */
  confirm(link: DatabaseLink, query: QueryDocument): Promise<void>
  /** Reads more rows of the result on screen. */
  loadMore(link: DatabaseLink, query: QueryDocument): Promise<void>
  stop(link: DatabaseLink, query: QueryDocument): Promise<void>
}

/**
 * A query as the backend takes it.
 *
 * @example await service.saveResult(link.id, query.id, queryOf(query, query.ran, { onlyLast: true }), 'csv')
 */
export function queryOf(
  { database }: QueryDocument,
  text: string,
  over: Partial<DatabaseQuery> = {},
): DatabaseQuery {
  return { text, database, limit: 0, onlyLast: false, isConfirmed: false, ...over }
}

function questionOf(text: string, { params }: CallFailure): EveryRowQuestion {
  const { verb, table = '', rows = '' } = params
  return { text, verb: verb === 'DELETE' ? 'delete' : 'change', table, rows }
}

type Send = (
  link: DatabaseLink,
  query: QueryDocument,
  text: string,
  over?: Partial<DatabaseQuery>,
) => Promise<void>

function sender(service: DatabaseService, refreshTables: (link: DatabaseLink) => void): Send {
  return async (link, query, text, over = {}) => {
    Object.assign(query, { isRunning: true, failure: null, question: null })
    try {
      const result = await service.run(link.id, query.id, queryOf(query, text, over))
      Object.assign(query, { result, ran: text })
      if (!result.canRepeat) refreshTables(link)
    } catch (error) {
      const failure = readLinkFailure(link, error)
      if (failure.code === 'database.every_row') query.question = questionOf(text, failure)
      else Object.assign(query, { failure, result: null })
    } finally {
      query.isRunning = false
    }
  }
}

/**
 * Runs the queries of the user, and stops them.
 *
 * @example const runs = useQueryRuns(service, links); await runs.run(link, query, 'SELECT 1')
 */
export function useQueryRuns(
  service: DatabaseService,
  { loadTables }: Pick<DatabaseLinks, 'loadTables'>,
): QueryRuns {
  // It may have made or dropped a table.
  const send = sender(service, (link) => {
    for (const name of link.expanded) void loadTables(link, name)
  })
  return {
    run: async (link, query, text) => {
      if (text.trim() && !query.isRunning) await send(link, query, text)
    },
    confirm: async (link, query) => {
      if (query.question) await send(link, query, query.question.text, { isConfirmed: true })
    },
    loadMore: async (link, query) => {
      const limit = (query.result?.rows.length ?? 0) + resultRows
      await send(link, query, query.ran, { limit, onlyLast: true })
    },
    stop: async (link, query) => {
      try {
        await service.stop(link.id, query.id)
      } catch (error) {
        query.failure = readLinkFailure(link, error)
      }
    },
  }
}
