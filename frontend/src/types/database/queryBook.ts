/** Identifies a saved query. */
export type SavedQueryId = string

/** What the user says about a query they save. */
export interface SavedQueryDetails {
  name: string
  text: string
  /** Where it runs. Empty for a query of all connections, and for the database in use. */
  database: string
  /** Shows it in every connection, and not only in the one it was saved from. */
  inAll: boolean
}

/** A query with a name, in the sidebar. */
export interface SavedQuery extends SavedQueryDetails {
  id: SavedQueryId
}

/** How a query ended: with rows, with rows it changed, with an error, or by the user. */
export type QueryOutcome = 'read' | 'changed' | 'failed' | 'stopped'

/** A query of the history, as it was the last time it ran. */
export interface RememberedRun {
  id: number
  database: string
  text: string
  outcome: QueryOutcome
  /** How many rows it gave or changed. */
  amount: number
  /** There are more rows than `amount`. */
  hasMore: boolean
  milliseconds: number
  /** What MySQL said of one that failed. */
  message: string
  /** In milliseconds since 1970. */
  ranAt: number
  /** How often it ran. */
  times: number
}
